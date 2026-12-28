package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// Dynamic Shadows: a depth map seen from the sun, sampled by the whole scene.
// The map covers SunShadowRadius units around the player.
const (
	sunShadowSize   = 2048
	SunShadowRadius = 70
)

type SunShadow struct {
	frames [2]*vulkan.Frame
	gl     sunShadowGL
}

// CaptureSun renders the casters drawn by draw from the sun, then hands the
// depth to this frame. light is the direction the sun shines.
func (s *Scene3D) CaptureSun(t *SunShadow, light, center V3, strength float32, draw func()) {
	const halfSize = float32(SunShadowRadius)
	parent := s.vulkanFrame
	slot := min(s.vulkanSlot, 1)
	if !gl.Active() && t.frames[slot] == nil {
		f, err := parent.Device().NewShadowFrame(sunShadowSize)
		if err != nil {
			parent.RecordError(err)
			return
		}
		t.frames[slot] = f
	}
	toSun := light.Scale(-1).Norm()
	view := LookAtLH(toSun, V3{}, V3{0, 1, 0})
	at := func(row int) float32 {
		return center[0]*view[row] + center[1]*view[4+row] + center[2]*view[8+row] + view[12+row]
	}
	// Snap to whole texels so edges do not crawl while walking.
	texel := 2 * halfSize / float32(sunShadowSize)
	depth := halfSize * 1.5
	s.sunBias = .09 / (2 * depth)
	x := float32(int(at(0)/texel)) * texel
	y := float32(int(at(1)/texel)) * texel
	z := at(2)
	proj := OrthoOffCenterLH(x-halfSize, x+halfSize, y-halfSize, y+halfSize, z-depth, z+depth)
	s.SunMatrix = view.Mul(proj)
	if gl.Active() {
		s.Post.sunMatrix, s.Post.toSun, s.Post.sunBias, s.Post.sunStrength = s.SunMatrix, toSun, s.sunBias, strength
		s.captureSunGL(t, view, proj, strength, draw)
		return
	}

	saved := *s
	s.vulkanFrame = t.frames[slot]
	s.View, s.Proj = view, proj
	s.Shadow, s.sunCapture = true, true
	s.ClipPlane, s.CullProjection = [4]float32{0, 1, 0, 1e6}, M4{}
	s.Occlusion, s.FogStart, s.FogEnd = nil, 0, 0
	s.vulkanFrame.Reset()
	s.Begin()
	draw()
	image, err := parent.QueueTexture(s.vulkanFrame, [4]float32{1, 1, 1, 1})
	s.vulkanFrame = parent
	s.View, s.Proj = saved.View, saved.Proj
	s.Shadow, s.sunCapture = saved.Shadow, false
	s.ClipPlane, s.CullProjection = saved.ClipPlane, saved.CullProjection
	s.Occlusion, s.FogStart, s.FogEnd = saved.Occlusion, saved.FogStart, saved.FogEnd
	s.Begin()
	if err != nil {
		parent.RecordError(err)
		return
	}
	s.SunStrength = strength
	parent.SetSunShadow(image)
}

// ClearSun stops sampling the sun depth for the following draws.
func (s *Scene3D) ClearSun() { s.SunStrength, s.SunMatrix = 0, M4{} }

// SunCapturing reports whether the current draws only fill the sun depth.
func (s *Scene3D) SunCapturing() bool { return s.sunCapture }

// Silhouette reports the original black-shape capture, which draws every part
// on its own. The sun depth keeps the normal grouped draws.
func (s *Scene3D) Silhouette() bool { return s.Shadow && !s.sunCapture }
