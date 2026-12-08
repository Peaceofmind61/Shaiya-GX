package app

import (
	"math"
	"math/rand/v2"
	"path"
	"slices"
	"sort"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/audio"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type mapAudioState struct {
	world         *world.WLD
	refresh, step float64
	targets       []audio.LoopTarget
	riskTrack     string
}

// WLD names still carry WAV extensions. The portable catalog contains OGG,
// with ambience in Sound/back; resolve existing files without duplicating assets.
func (a *App) audioPath(name string, music bool) string {
	name = path.Base(strings.ReplaceAll(name, `\`, "/"))
	name = strings.TrimSuffix(name, path.Ext(name)) + ".ogg"
	folders := []string{"Sound/", "Sound/back/", "Sound/Music/"}
	if music {
		folders = []string{"Sound/Music/", "Sound/back/", "Sound/"}
	}
	for _, folder := range folders {
		if _, ok := a.arc.Lookup(folder + name); ok {
			return folder + name
		}
	}
	return folders[0] + name
}

func smoothAudio(distance, radius float64) float64 {
	if radius <= 0 {
		return 0
	}
	t := min(1, max(0, distance/radius))
	return 1 - t*t*(3-2*t)
}

func distanceToAudioBox(pos render.V3, box world.Box) float64 {
	squared := float64(0)
	for i := range 3 {
		lo, hi := min(box.Min[i], box.Max[i]), max(box.Min[i], box.Max[i])
		distance := float64(max(lo-pos[i], max(pos[i]-hi, 0)))
		squared += distance * distance
	}
	return math.Sqrt(squared)
}

// Phoenix map_audio.gd: nearest point on each music box, spherical ambient
// emitters, strongest occurrence per file and at most 24 ambient tracks.
func mapAudioTargets(w *world.WLD, pos render.V3) []audio.LoopTarget {
	return mapAudioMix(w, pos, false)
}

func mapAudioMix(w *world.WLD, pos render.V3, editor bool) []audio.LoopTarget {
	if w == nil {
		return nil
	}
	wanted := map[string]audio.LoopTarget{}
	offer := func(name string, gain float64, music bool) {
		if name == "" || gain <= .001 {
			return
		}
		key := strings.ToLower(name)
		if music {
			key = "music:" + key
		}
		if gain > wanted[key].Gain {
			wanted[key] = audio.LoopTarget{File: name, Gain: gain, Music: music}
		}
	}
	for _, z := range w.MusicZones {
		if z.Asset < 0 || int(z.Asset) >= len(w.MusicAssets) {
			continue
		}
		offer(w.MusicAssets[z.Asset], .72*smoothAudio(distanceToAudioBox(pos, z.Box), max(48, float64(z.Radius))), true)
	}
	for _, zone := range w.SoundZones {
		if distanceToAudioBox(pos, zone.Box) != 0 {
			continue
		}
		for _, asset := range zone.Assets {
			if asset >= 0 && int(asset) < len(w.SoundAssets) {
				offer(w.SoundAssets[asset], .7, false)
			}
		}
	}
	// The map's authored faction field bed is continuous ambience. Point
	// emitters add local detail; they must not gate the entire outdoor soundscape.
	if !editor {
		for _, name := range w.SoundAssets {
			stem := strings.ToLower(path.Base(strings.ReplaceAll(name, `\`, "/")))
			if strings.HasPrefix(stem, "bg_league of light_") || strings.HasPrefix(stem, "bg_union of fury_") {
				offer(name, .86, false)
				break
			}
		}
	}
	for _, e := range w.Sounds {
		if e.Asset < 0 || int(e.Asset) >= len(w.SoundAssets) || e.Radius <= 0 {
			continue
		}
		d := pos.Sub(render.V3(e.Center)).Len()
		radius := float64(e.Radius)
		if !editor {
			radius = max(48, radius*1.6+16)
		}
		offer(w.SoundAssets[e.Asset], .86*smoothAudio(float64(d), radius), false)
	}
	out := make([]audio.LoopTarget, 0, len(wanted))
	for _, t := range wanted {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Music != out[j].Music {
			return out[i].Music
		}
		if out[i].Gain != out[j].Gain {
			return out[i].Gain > out[j].Gain
		}
		return out[i].File < out[j].File
	})
	n := 0
	kept := out[:0]
	for _, t := range out {
		if !t.Music {
			n++
			if n > 24 {
				continue
			}
		}
		kept = append(kept, t)
	}
	return kept
}

var riskMusic = [...]string{"bgm_battle01.ogg", "bgm_battle02.ogg", "bgm_battle03.ogg"}

func (a *App) mixRiskMusic(targets []audio.LoopTarget, active bool) []audio.LoopTarget {
	m := &a.mapAudio
	if !active || !a.clientSettings().RiskSensor {
		m.riskTrack = ""
		return targets
	}
	if m.riskTrack == "" {
		var available []string
		for _, cue := range riskMusic {
			file := a.audioPath(cue, true)
			if _, ok := a.arc.Lookup(file); ok {
				available = append(available, file)
			}
		}
		if len(available) == 0 {
			return targets
		}
		m.riskTrack = available[rand.IntN(len(available))]
	}
	targets = slices.DeleteFunc(targets, func(t audio.LoopTarget) bool { return t.Music })
	return append(targets, audio.LoopTarget{File: m.riskTrack, Gain: .72, Music: true})
}

func (a *App) updateMapAudio() {
	m := &a.mapAudio
	var w *world.WLD
	if !a.loading.active && a.screen == screenWorld && a.wv != nil && a.wv.world != nil {
		w = a.wv.world.WLD
	}
	m.refresh -= a.frameDT
	if m.world != w || m.refresh <= 0 {
		if m.world != w {
			m.step = 0
			m.riskTrack = ""
		}
		m.world, m.refresh = w, .25
		m.targets = nil
		if w != nil {
			listener := a.wv.pos
			if a.editorPreview {
				listener = a.wv.world.LayoutAudioListener(a.wv.cameraEye)
			}
			m.targets = mapAudioMix(w, listener, a.editorPreview)
			for i := range m.targets {
				m.targets[i].File = a.audioPath(m.targets[i].File, m.targets[i].Music)
			}
			if !a.editorPreview {
				m.targets = a.mixRiskMusic(m.targets, a.state != nil && a.state.MapID == a.wv.mapID && a.enemyNearby())
				if track := a.duelMusic(); track != "" {
					if _, ok := a.arc.Lookup(track); ok {
						m.targets = slices.DeleteFunc(m.targets, func(t audio.LoopTarget) bool { return t.Music })
						m.targets = append(m.targets, audio.LoopTarget{File: track, Gain: .72, Music: true})
					}
				}
			}
		}
	}
	targets := m.targets
	if w != nil && a.weatherForView() == proto.WeatherRain {
		targets = append(targets, audio.LoopTarget{File: a.audioPath("Rain.wav", false), Gain: .6})
	}
	a.audioError("map ambience", a.sound.Ambience(targets, a.frameDT))
	if w == nil {
		return
	}
	// Footsteps follow the animation frames of every character; see
	// updateActorSounds (Game.exe 0x41b300 and 0x40f700).
}

func terrainWalkSound(w *world.WLD, x, z float32) string {
	if w == nil || w.Dungeon || x < 0 || z < 0 || x > float32(w.MapSize) || z > float32(w.MapSize) {
		return ""
	}
	side := int(w.MapSize/2) + 1
	ix, iz := min(int(x/2), side-1), min(int(z/2), side-1)
	index := iz*side + ix
	if index < 0 || index >= len(w.TextureMap) {
		return ""
	}
	layer := int(w.TextureMap[index])
	if layer >= len(w.Layers) {
		return ""
	}
	return w.Layers[layer].Sound
}
