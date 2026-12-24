package app

import "github.com/Spelunkern/Shaiya-GX/internal/render"

// detailRadius is how far from the own character the others keep everything,
// with Details low and medium. High trims nothing. The own character, its
// gear and companions are never trimmed.
var detailRadius = [2]float32{10, 20}

// beyondDetail reports whether Details drops the extras of something at p:
// cloak, wings, pet, aura, weapon effects, shadow and skill effects. Bodies,
// armour and names stay.
func (a *App) beyondDetail(p render.V3) bool {
	details := a.clientSettings().Details
	if details >= len(detailRadius) || details < 0 || a.wv == nil {
		return false
	}
	dx, dz := p[0]-a.wv.pos[0], p[2]-a.wv.pos[2]
	return dx*dx+dz*dz > detailRadius[details]*detailRadius[details]
}
