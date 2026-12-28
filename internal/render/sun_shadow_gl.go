package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	shaders "github.com/Spelunkern/Shaiya-GX/internal/render/glshaders"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// sunShadowGL is the OpenGL sun depth map: a depth-only target.
type sunShadowGL struct {
	fbo, depth uint32
}

func (t *SunShadow) deleteGL() {
	if t.gl.fbo != 0 {
		gl.DeleteFramebuffers(1, &t.gl.fbo)
		gl.DeleteTextures(1, &t.gl.depth)
		removeGPUBytes(uint64(sunShadowSize) * sunShadowSize * 4)
		t.gl = sunShadowGL{}
	}
}

func (t *SunShadow) ensureGL() {
	if t.gl.fbo != 0 {
		return
	}
	gl.CreateFramebuffers(1, &t.gl.fbo)
	gl.CreateTextures(gl.TEXTURE_2D, 1, &t.gl.depth)
	gl.TextureStorage2D(t.gl.depth, 1, gl.DEPTH_COMPONENT32F, sunShadowSize, sunShadowSize)
	gl.TextureParameteri(t.gl.depth, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TextureParameteri(t.gl.depth, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	gl.TextureParameteri(t.gl.depth, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TextureParameteri(t.gl.depth, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	gl.NamedFramebufferTexture(t.gl.fbo, gl.DEPTH_ATTACHMENT, t.gl.depth, 0)
	gl.BindFramebuffer(gl.FRAMEBUFFER, t.gl.fbo)
	gl.DrawBuffer(gl.NONE)
	gl.ReadBuffer(gl.NONE)
	addGPUBytes(uint64(sunShadowSize) * sunShadowSize * 4)
}

// captureSunGL draws the casters into the depth map seen from the sun.
func (s *Scene3D) captureSunGL(t *SunShadow, view, proj M4, strength float32, draw func()) {
	var draws, read int32
	var viewport, scissor [4]int32
	var mask [4]bool
	var clear float64
	gl.GetIntegerv(gl.DRAW_FRAMEBUFFER_BINDING, &draws)
	gl.GetIntegerv(gl.READ_FRAMEBUFFER_BINDING, &read)
	gl.GetIntegerv(gl.VIEWPORT, &viewport[0])
	gl.GetIntegerv(gl.SCISSOR_BOX, &scissor[0])
	gl.GetBooleanv(gl.COLOR_WRITEMASK, &mask[0])
	gl.GetDoublev(gl.DEPTH_CLEAR_VALUE, &clear)
	scissored := gl.IsEnabled(gl.SCISSOR_TEST)

	t.ensureGL()
	saved := *s
	gl.BindFramebuffer(gl.FRAMEBUFFER, t.gl.fbo)
	gl.Viewport(0, 0, sunShadowSize, sunShadowSize)
	gl.Disable(gl.SCISSOR_TEST)
	gl.ColorMask(false, false, false, false)
	gl.DepthMask(true)
	gl.ClearDepth(1)
	gl.Clear(gl.DEPTH_BUFFER_BIT)
	s.View, s.Proj = view, proj
	s.ReverseDepth, s.Shadow, s.sunCapture = false, false, true
	s.ClipPlane, s.CullProjection = [4]float32{}, M4{}
	s.Occlusion, s.FogStart, s.FogEnd = nil, 0, 0
	s.Begin()
	draw()

	s.View, s.Proj = saved.View, saved.Proj
	s.ReverseDepth, s.Shadow, s.sunCapture = saved.ReverseDepth, saved.Shadow, false
	s.ClipPlane, s.CullProjection = saved.ClipPlane, saved.CullProjection
	s.Occlusion, s.FogStart, s.FogEnd = saved.Occlusion, saved.FogStart, saved.FogEnd
	gl.BindFramebuffer(gl.DRAW_FRAMEBUFFER, uint32(draws))
	gl.BindFramebuffer(gl.READ_FRAMEBUFFER, uint32(read))
	gl.Viewport(viewport[0], viewport[1], viewport[2], viewport[3])
	gl.Scissor(scissor[0], scissor[1], scissor[2], scissor[3])
	if scissored {
		gl.Enable(gl.SCISSOR_TEST)
	}
	gl.ColorMask(mask[0], mask[1], mask[2], mask[3])
	gl.ClearDepth(clear)
	s.Begin()
	s.SunStrength = strength
	s.Post.sunDepth = t.gl.depth
}

// SetShadowCamera tells the shadow pass where the camera looks; the frame's
// weather camera has the same fields.
func (s *Scene3D) SetShadowCamera(c vulkan.Weather) {
	if gl.Active() {
		s.Post.shadowCamera = c
	}
}

func (e *PostEffects) shadowPass(t *WaterTarget, w, h int32) {
	g := &e.g
	p := g.program("sun shadows", shaders.SunShadowFragment)
	if p == nil {
		g.failed = true
		return
	}
	g.copyScene(t)
	c := e.shadowCamera
	gl.UseProgram(p.id)
	gl.UniformMatrix4fv(p.loc("s_matrix"), 1, false, &e.sunMatrix[0])
	p.vec4("s_right", [4]float32{c.Right[0], c.Right[1], c.Right[2], c.TanHalf})
	p.vec4("s_up", [4]float32{c.Up[0], c.Up[1], c.Up[2], c.Near})
	p.vec4("s_forward", [4]float32{c.Forward[0], c.Forward[1], c.Forward[2], 0})
	p.vec4("s_eye", [4]float32{c.Eye[0], c.Eye[1], c.Eye[2], c.Far})
	p.vec4("s_light", [4]float32{e.toSun[0], e.toSun[1], e.toSun[2], e.sunStrength})
	p.vec4("s_extra", [4]float32{e.sunBias, 0, 0, 0})
	gl.BindTextureUnit(3, e.sunDepth)
	g.run(p, t, g.output, w, h, nil, false)
}

func (t *SunShadow) Delete() {
	if t == nil {
		return
	}
	t.deleteGL()
	for i, f := range t.frames {
		if f != nil {
			f.Close()
			t.frames[i] = nil
		}
	}
}
