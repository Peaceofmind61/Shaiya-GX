package render

import (
	"cmp"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"slices"
)

// AddNightLight offers one effect's light for the frame; while NightGlow is
// zero nothing is kept.
func (s *Scene3D) AddNightLight(l vulkan.NightLight) {
	if s.NightGlow > 0 {
		s.Lights = append(s.Lights, l)
	}
}

// PickNightLights chooses the frame's lights into out: those the camera can
// see, the largest on screen first, with clustered ones of a colour merged so
// that a row of flames does not burn into a white patch.
func PickNightLights(out, offered []vulkan.NightLight, eye V3, frustum Frustum, strength, reach float32) []vulkan.NightLight {
	type ranked struct {
		light vulkan.NightLight
		score float32
	}
	var seen []ranked
	for _, l := range offered {
		l.Radius *= reach
		if !frustum.SphereVisible(V3(l.Pos), l.Radius) {
			continue
		}
		d := V3(l.Pos).Sub(eye)
		power := max(l.Color[0], l.Color[1], l.Color[2])
		seen = append(seen, ranked{l, power * l.Radius * l.Radius / (d.Dot(d) + l.Radius*l.Radius)})
	}
	slices.SortStableFunc(seen, func(a, b ranked) int { return cmp.Compare(b.score, a.score) })
	out = out[:0]
next:
	for _, c := range seen {
		for _, kept := range out {
			gap, hue := V3(c.light.Pos).Sub(V3(kept.Pos)), float32(0)
			for i := range 3 {
				d := c.light.Color[i]*strength - kept.Color[i]
				hue += d * d
			}
			if near := kept.Radius * .35; gap.Dot(gap) < near*near && hue < .08 {
				continue next
			}
		}
		l := c.light
		for i := range l.Color {
			l.Color[i] *= strength
		}
		if out = append(out, l); len(out) == maxNightLights {
			break
		}
	}
	return out
}
