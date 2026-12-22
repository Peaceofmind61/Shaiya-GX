package mapgeometry

import (
	"github.com/Spelunkern/Shaiya-GX/internal/collision"
	"math"
)

// LineOfSight tests actor centers through authored solids, dynamic geometry and
// native terrain fans. It is independent of rendering, LOD and navmesh floors.
// Native 00438010 tests the terrain and the camera's collision lists, so the
// movement-only WLD blockers never block a skill.
func (g *Geometry) LineOfSight(start, end Position) bool {
	// Native 00438010 adds 0.5 to the actor origin, 0.9 above GX feet.
	const rayHeight = .9 + .5
	a, b := cv(start), cv(end)
	a[1] += rayHeight
	b[1] += rayHeight
	return g.visible(a, b, g.CameraTriangleCount)
}

// SegmentVisible checks exact world coordinates against map solids and terrain.
func (g *Geometry) SegmentVisible(start, end Position) bool {
	return g.segmentVisible(cv(start), cv(end))
}

func (g *Geometry) segmentVisible(a, b collision.Vec) bool {
	return g.visible(a, b, -1)
}

// visible tests the segment against the first `solids` authored triangles
// (all of them when negative), dynamic geometry and terrain.
func (g *Geometry) visible(a, b collision.Vec, solids int) bool {
	if !a.Finite() || !b.Finite() {
		return false
	}
	direction := b.Sub(a)
	visible := true
	bounds := collision.Box{}
	for i := range a {
		bounds.Min[i] = min(a[i], b[i]) - .001
		bounds.Max[i] = max(a[i], b[i]) + .001
	}
	test := func(t collision.Triangle) {
		if !visible {
			return
		}
		e1, e2 := t[1].Sub(t[0]), t[2].Sub(t[0])
		h := direction.Cross(e2)
		det := e1.Dot(h)
		if math.Abs(det) < 1e-9 {
			return
		}
		inv := 1 / det
		s := a.Sub(t[0])
		u := inv * s.Dot(h)
		if u < 0 || u > 1 {
			return
		}
		q := s.Cross(e1)
		v := inv * direction.Dot(q)
		if v < 0 || u+v > 1 {
			return
		}
		at := inv * e2.Dot(q)
		if at > .00001 && at < .99999 {
			visible = false
		}
	}
	if solids < 0 {
		g.Visit(bounds, test)
	} else {
		g.Index.VisitPrefix(bounds, solids, test)
		g.visitDynamic(bounds, test)
	}
	if visible {
		g.TerrainVisit(bounds, test)
	}
	return visible
}
