package scene

import (
	"cmp"
	"math"
	"runtime"
	"slices"
	"sync"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// PrepareCrowdCloth applies the crowd cape budget in the main and reflected
// views. Shadow captures retain the ordinary cloth path.
func PrepareCrowdCloth(characters []*Character, s *render.Scene3D) {
	prepareCharacterCloth(characters, s)
}

// crowdClothBudget is how many remote capes nearest to the camera keep the
// native solver on every frame in a crowd; the rest use the reduced LOD.
const crowdClothBudget = 16

type clothRank struct {
	cloak *cloakInstance
	score float32
}

var clothRanks []clothRank // main thread only

// rankCrowdCloth leaves the nearest capes at full detail and marks the rest.
// Capes already at full detail get a margin so the set does not flicker at
// its border.
func rankCrowdCloth(characters []*Character, s *render.Scene3D) {
	ranks := clothRanks[:0]
	for _, c := range characters {
		if !c.CloakVisible() {
			continue
		}
		origin := render.V3{c.World[12], c.World[13], c.World[14]}
		score := transformPoint(origin, s.View).Len()
		if !c.cloak.overBudget {
			score *= .85
		}
		ranks = append(ranks, clothRank{c.cloak, score})
	}
	slices.SortFunc(ranks, func(a, b clothRank) int { return cmp.Compare(a.score, b.score) })
	for i, r := range ranks {
		r.cloak.overBudget = i >= crowdClothBudget
	}
	clear(ranks)
	clothRanks = ranks[:0]
}

func prepareCharacterCloth(characters []*Character, s *render.Scene3D) {
	if len(characters) < MinCrowdActors {
		return
	}
	if s != nil && !s.Shadow {
		rankCrowdCloth(characters, s)
	}
	forEachCrowdCharacter(characters, func(_ int, c *Character) {
		if c.CloakVisible() && c.clip != nil && !c.Hidden && c.CorpseFade < 1 {
			c.prepareCrowdCloak(s)
			c.cloak.prepared = true
		}
	})
}

// CullCrowdCharacters clears rejected entries in place. Distinct actors own
// their pose caches, and workers neither touch GL nor change submission order.
func CullCrowdCharacters(characters []*Character, frustum render.Frustum, s *render.Scene3D) {
	batch := len(characters) >= MinCrowdActors && !s.Silhouette()
	forEachCrowdCharacter(characters, func(i int, c *Character) {
		if c.Hidden || c.CorpseFade >= 1 {
			characters[i] = nil
			return
		}
		var visible bool
		if batch && !c.Mounted && !c.Concealed && !c.hasBlendedAttachment() {
			visible = c.crowdVisible(frustum, s.ClipPlane)
		} else {
			visible = c.Visible(frustum, s.ClipPlane)
		}
		if !visible {
			characters[i] = nil
		}
	})
}

func forEachCrowdCharacter(characters []*Character, visit func(int, *Character)) {
	workers := max(1, min(runtime.GOMAXPROCS(0), len(characters)/24))
	prepare := func(offset int) {
		for i := offset; i < len(characters); i += workers {
			if c := characters[i]; c != nil {
				visit(i, c)
			}
		}
	}
	var group sync.WaitGroup
	for offset := 1; offset < workers; offset++ {
		group.Go(func() { prepare(offset) })
	}
	prepare(0)
	group.Wait()
}

func (c *Character) prepareCrowdCloak(s *render.Scene3D) {
	cloak := c.cloak
	if s == nil || s.Shadow || s.ViewportH <= 0 {
		cloak.update(c.World, c.finals())
		return
	}
	origin := render.V3{c.World[12], c.World[13], c.World[14]}
	depth := transformPoint(origin, s.View)[2]
	height := float32(s.ViewportH) * s.Proj[5] * render.V3{c.World[4], c.World[5], c.World[6]}.Len() / max(depth, .01)
	// Outside the full-detail budget a cape always uses the reduced grid:
	// the native solver's substeps follow the elapsed time, so a lower rate
	// alone would not save work.
	reduced := cloak.geometry.grid != nil && (cloak.overBudget || height < 38 || cloak.usingGrid && height < 44)
	if !cloak.overBudget && height >= 72 || !cloak.initialized || origin.Sub(render.V3{cloak.world[12], cloak.world[13], cloak.world[14]}).Len() > .8 {
		cloak.lodInterval, cloak.lod, cloak.lerping = 0, false, false
		cloak.updateGrid(c.World, c.finals(), 50, reduced)
		return
	}
	interval := 1.0 / 30
	budget := 5
	if height < 38 {
		interval = 1.0 / 20
	}
	// Interpolate remote capes between cheaper solver updates. Keep the
	// nearest actors' cadence and the authored full grid for close views.
	if cloak.overBudget && reduced {
		interval, budget = 1.0/15, 4
	}
	if height < 24 {
		interval, budget = 1.0/12, 3
	}
	if cloak.lodInterval != interval {
		// Spread refreshes over successive frames in a dense formation.
		key := math.Float32bits(origin[0])*0x9e3779b1 ^ math.Float32bits(origin[2])*0x85ebca77
		phase := float64(key>>16) / 65536
		cloak.lodInterval = interval
		cloak.lodAt = c.enchantTime + phase*interval
	}
	if cloak.usingGrid && !reduced {
		cloak.lodAt = c.enchantTime
	}
	if c.enchantTime < cloak.lodAt {
		cloak.reused = true
		if cloak.lerping {
			cloak.applyLerp(c.enchantTime)
		}
		return
	}
	cloak.lodAt += interval
	if cloak.lodAt <= c.enchantTime {
		cloak.lodAt = c.enchantTime + interval
	}
	from := cloak.snapshot(cloak.lerpFrom)
	cloak.lod = true
	cloak.updateGrid(c.World, c.finals(), budget, reduced)
	cloak.lod = false
	cloak.beginLerp(from, c.enchantTime, interval)
}

// PrepareCharacterCloth advances visible capes before their draw calls.
// Characters must be distinct and belong to the current camera pass.
// Workers touch actor-owned poses and cloth state. The render thread owns GPU
// uploads and draw submission.
func PrepareCharacterCloth(characters []*Character) {
	prepareCharacterCloth(characters, nil)
}
