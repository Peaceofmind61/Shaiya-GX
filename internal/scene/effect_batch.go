package scene

import (
	"runtime"
	"slices"
	"sync"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type EffectUpdate struct {
	Instance *Effect
	Delta    float32
}

// UpdateEffects advances independent instances. Each job owns its particles;
// shared geometry and emitter definitions are read-only to these workers.
func UpdateEffects(updates []EffectUpdate) {
	parallelEffects(len(updates), func(i int) {
		job := updates[i]
		job.Instance.Update(job.Delta)
	})
}

// DrawEffects prepares independent effects concurrently, then submits their
// commands in the original effect, emitter and particle order.
func DrawEffects(s *render.Scene3D, effects []*Effect) {
	if len(effects) == 0 {
		return
	}
	// Callers reuse the slice, so a held draw keeps its own copy.
	if s.HoldEffect(holdAll(s, effects)) {
		return
	}
	view, occlusion := s.View, s.ActiveOcclusion()
	frustum := render.ViewFrustum(view, s.VisibilityProjection())
	parallelEffects(len(effects), func(i int) { effects[i].prepareDraw(view, occlusion, &frustum) })
	s.BeginEffects()
	for _, effect := range effects {
		effect.layOnGround(effect.ownGround())
		effect.submitDraw(s)
	}
	s.EndEffects()
}

func holdAll(s *render.Scene3D, effects []*Effect) func() {
	held := slices.Clone(effects)
	return func() { DrawEffects(s, held) }
}

func parallelEffects(count int, work func(int)) {
	workers := max(1, min(runtime.GOMAXPROCS(0), count/12))
	if workers == 1 {
		for i := range count {
			work(i)
		}
		return
	}
	run := func(offset int) {
		for i := offset; i < count; i += workers {
			work(i)
		}
	}
	var group sync.WaitGroup
	for i := 1; i < workers; i++ {
		group.Go(func() { run(i) })
	}
	run(0)
	group.Wait()
}
