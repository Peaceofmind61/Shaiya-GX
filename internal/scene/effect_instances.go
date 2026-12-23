package scene

import (
	"slices"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// DrawEffectInstances draws one simulated effect at several places. The effect
// must be attached at the origin (SetAttachedTransform), so its particles are
// local and each place only translates them. One simulation and one batch per
// emitter serve every instance. With a world, flat quads follow its terrain.
func DrawEffectInstances(s *render.Scene3D, x *Effect, at []render.V3, ground *World) {
	if len(at) == 0 {
		return
	}
	held := slices.Clone(at)
	if s.HoldEffect(func() { DrawEffectInstances(s, x, held, ground) }) {
		return
	}
	x.prepareDraw(s.View, nil, nil)
	x.repeatDraws(at, ground)
	x.layOnGround(ground)
	s.BeginEffects()
	x.submitDraw(s)
	s.EndEffects()
}

// repeatDraws replaces the prepared batches with one copy of each per place.
func (x *Effect) repeatDraws(at []render.V3, ground *World) {
	worlds, colors := x.instanceWorld[:0], x.instanceColor[:0]
	frames, poses := x.instanceFrames[:0], x.instancePoses[:0]
	for i := range x.draws {
		d := &x.draws[i]
		start, first := len(worlds), len(poses)
		for _, p := range at {
			weight := ground.groundWeight(p)
			for _, m := range x.batchWorld[d.start:d.end] {
				m[12] += p[0]
				m[13] += p[1]
				m[14] += p[2]
				// Particles away from the centre rise or sink with the ground there.
				if weight > 0 && !d.flat {
					m[13] += weight * (ground.Height(m[12], m[14]) - ground.Height(p[0], p[2]))
				}
				worlds = append(worlds, m)
			}
			colors = append(colors, x.batchColor[d.start:d.end]...)
			if d.geometry != nil {
				n := d.end - d.start
				frames = append(frames, x.batchFrames[d.poses:d.poses+n]...)
				poses = append(poses, x.batchPoses[d.poses:d.poses+n]...)
			}
		}
		d.start, d.end, d.poses = start, len(worlds), first
	}
	// Keep both sets of buffers, so neither is allocated again.
	x.batchWorld, x.instanceWorld = worlds, x.batchWorld
	x.batchColor, x.instanceColor = colors, x.batchColor
	x.batchFrames, x.instanceFrames = frames, x.batchFrames
	x.batchPoses, x.instancePoses = poses, x.batchPoses
}
