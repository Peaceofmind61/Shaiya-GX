package app

import (
	"cmp"
	"slices"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// grassBend gathers what pushes the grass aside as it walks through.
type grassBend struct {
	trail render.V3 // lags behind the player, so that blades spring back after
	near  []render.V3
}

// pushers returns the player, its wake and the closest walkers around it.
func (g *grassBend) pushers(v *worldView, dt float32) (out [render.GrassPushers][4]float32) {
	own := v.pos
	if d := own.Sub(g.trail); d.Len() > 6 {
		g.trail = own // teleported
	} else {
		g.trail = g.trail.Add(d.Scale(min(max(dt, 0)*3, 1)))
	}
	out[0] = [4]float32{own[0], own[1], own[2], 1}
	out[1] = [4]float32{g.trail[0], g.trail[1], g.trail[2], .6}
	g.near = g.near[:0]
	add := func(p remotePosition) {
		if p.initialized && p.pos.Sub(own).Len() < 40 {
			g.near = append(g.near, p.pos)
		}
	}
	for _, a := range v.actors {
		add(a.position)
	}
	for _, m := range v.mobs {
		add(m.position)
	}
	slices.SortFunc(g.near, func(a, b render.V3) int { return cmp.Compare(a.Sub(own).Len(), b.Sub(own).Len()) })
	for i, p := range g.near[:min(len(g.near), render.GrassPushers-2)] {
		out[i+2] = [4]float32{p[0], p[1], p[2], 1}
	}
	return out
}
