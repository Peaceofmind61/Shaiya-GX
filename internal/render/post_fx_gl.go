package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	shaders "github.com/Spelunkern/Shaiya-GX/internal/render/glshaders"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"log"
	"math"
	"regexp"
	"strings"
)

// Screen-space GX Effects for the OpenGL 3.3 renderer: ambient occlusion,
// weather and volumetric fog, light shafts and night lights. They run the same
// fragment sources as Vulkan over the resolved scene and its depth, after the
// 3D pass and before the interface.

var (
	pushBlock  = regexp.MustCompile(`(?s)layout\(push_constant\)\s*uniform\s+\w+\s*\{([^}]*)\}\s*(\w+);`)
	lineNotes  = regexp.MustCompile(`//[^\n]*`)
	pushMember = regexp.MustCompile(`(\w+)\s+(\w+)\s*;`)
)

// loosePush turns a push-constant block into plain uniforms named var_member.
func loosePush(src string) string {
	m := pushBlock.FindStringSubmatch(src)
	if m == nil {
		return src
	}
	var decl strings.Builder
	for _, member := range pushMember.FindAllStringSubmatch(lineNotes.ReplaceAllString(m[1], ""), -1) {
		decl.WriteString("uniform " + member[1] + " " + m[2] + "_" + member[2] + ";\n")
		src = regexp.MustCompile(`\b`+m[2]+`\.`+member[2]+`\b`).ReplaceAllString(src, m[2]+"_"+member[2])
	}
	return pushBlock.ReplaceAllString(src, decl.String())
}

type postProgram struct {
	id   uint32
	locs map[string]int32
}

func (p *postProgram) loc(name string) int32 {
	if l, ok := p.locs[name]; ok {
		return l
	}
	l := gl.GetUniformLocation(p.id, gl.Str(name+"\x00"))
	p.locs[name] = l
	return l
}

func (p *postProgram) vec4(name string, v [4]float32) {
	gl.Uniform4f(p.loc(name), v[0], v[1], v[2], v[3])
}

type postLayer struct {
	fbo, tex      uint32
	width, height int32
	bytes         uint64
}

type glPost struct {
	vao           uint32
	programs      map[string]*postProgram
	scratch       postLayer // copy of the scene
	layers        map[int32]*postLayer
	output        uint32 // frame color without depth
	outputFor     uint32
	width, height int32
	failed        bool
}

func (g *glPost) program(name, src string) *postProgram {
	if p, ok := g.programs[name]; ok {
		return p
	}
	id, err := Program(name, glowVS, loosePush(src))
	if err != nil {
		log.Printf("%s effect: %v", name, err)
		g.programs[name] = nil
		return nil
	}
	p := &postProgram{id: id, locs: map[string]int32{}}
	g.programs[name] = p
	return p
}

func newLayer(w, h int32) *postLayer {
	l := &postLayer{width: w, height: h}
	gl.CreateFramebuffers(1, &l.fbo)
	gl.CreateTextures(gl.TEXTURE_2D, 1, &l.tex)
	gl.TextureStorage2D(l.tex, 1, gl.RGBA8, w, h)
	gl.TextureParameteri(l.tex, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
	gl.TextureParameteri(l.tex, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
	gl.TextureParameteri(l.tex, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TextureParameteri(l.tex, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	gl.NamedFramebufferTexture(l.fbo, gl.COLOR_ATTACHMENT0, l.tex, 0)
	l.bytes = uint64(w) * uint64(h) * 4
	addGPUBytes(l.bytes)
	return l
}

func (l *postLayer) delete() {
	if l == nil || l.fbo == 0 {
		return
	}
	gl.DeleteFramebuffers(1, &l.fbo)
	gl.DeleteTextures(1, &l.tex)
	removeGPUBytes(l.bytes)
	*l = postLayer{}
}

// prepare sizes the helper targets to the frame.
func (g *glPost) prepare(t *WaterTarget) {
	if g.vao == 0 {
		gl.CreateVertexArrays(1, &g.vao)
		g.programs = map[string]*postProgram{}
		g.layers = map[int32]*postLayer{}
	}
	if g.width != t.width || g.height != t.height {
		g.scratch.delete()
		for k, l := range g.layers {
			l.delete()
			delete(g.layers, k)
		}
		g.width, g.height = t.width, t.height
		g.scratch = *newLayer(t.width, t.height)
	}
	if g.outputFor != t.color || g.output == 0 {
		if g.output != 0 {
			gl.DeleteFramebuffers(1, &g.output)
		}
		gl.CreateFramebuffers(1, &g.output)
		gl.NamedFramebufferTexture(g.output, gl.COLOR_ATTACHMENT0, t.color, 0)
		g.outputFor = t.color
	}
}

func (g *glPost) layer(divisor int32) *postLayer {
	if l, ok := g.layers[divisor]; ok {
		return l
	}
	l := newLayer((g.width+divisor-1)/divisor, (g.height+divisor-1)/divisor)
	g.layers[divisor] = l
	return l
}

// copyScene snapshots the frame so a pass may read what it overwrites.
func (g *glPost) copyScene(t *WaterTarget) {
	gl.BlitNamedFramebuffer(t.fbo, g.scratch.fbo, 0, 0, t.width, t.height, 0, 0, t.width, t.height, gl.COLOR_BUFFER_BIT, gl.NEAREST)
}

// run draws one full-screen pass into fbo (width x height), with the scene
// copy, the depth and a layer bound.
func (g *glPost) run(p *postProgram, t *WaterTarget, fbo uint32, w, h int32, layer *postLayer, blend bool) {
	gl.BindFramebuffer(gl.DRAW_FRAMEBUFFER, fbo)
	// Layers carry data in alpha; the frame keeps its own.
	gl.ColorMask(true, true, true, fbo != g.output)
	gl.Viewport(0, 0, w, h)
	gl.UseProgram(p.id)
	gl.BindTextureUnit(0, g.scratch.tex)
	gl.BindTextureUnit(1, t.depth)
	if layer != nil {
		gl.BindTextureUnit(2, layer.tex)
	}
	if blend {
		gl.Enable(gl.BLEND)
		gl.BlendEquation(gl.FUNC_ADD)
		gl.BlendFunc(gl.SRC_COLOR, gl.ONE)
	} else {
		gl.Disable(gl.BLEND)
	}
	gl.DrawArrays(gl.TRIANGLES, 0, 3)
	drawCalls++
}

// PostEffects holds the frame's requests; the application sets them while it
// draws and ApplyPostEffects consumes them.
type PostEffects struct {
	g         glPost
	weather   vulkan.Weather
	hasWeath  bool
	lights    vulkan.NightLights
	rays      vulkan.SunRays
	occlusion bool

	// Dynamic Shadows
	sunDepth     uint32
	sunMatrix    M4
	toSun        V3
	sunBias      float32
	sunStrength  float32
	shadowCamera vulkan.Weather
	near, tan    float32
}

func (e *PostEffects) SetOcclusion(near, fovY float32) {
	e.occlusion, e.near, e.tan = true, near, float32(math.Tan(float64(fovY)/2))
}

func (e *PostEffects) Delete() {
	if e == nil {
		return
	}
	e.g.scratch.delete()
	for _, l := range e.g.layers {
		l.delete()
	}
	if e.g.output != 0 {
		gl.DeleteFramebuffers(1, &e.g.output)
	}
	if e.g.vao != 0 {
		gl.DeleteVertexArrays(1, &e.g.vao)
	}
	e.g = glPost{}
}

// Apply runs the requested effects over the resolved frame in t and clears
// the requests. It leaves the target bound and the GL state it found.
func (e *PostEffects) Apply(t *WaterTarget) {
	weather, lights, rays, occlusion := e.hasWeath, len(e.lights.Lights) > 0, e.rays.Strength > 0, e.occlusion
	shadows := e.sunStrength > 0 && e.sunDepth != 0 && e.shadowCamera.Far > 0
	defer func() {
		e.sunStrength, e.shadowCamera = 0, vulkan.Weather{}
		e.hasWeath, e.weather, e.lights, e.rays, e.occlusion = false, vulkan.Weather{}, vulkan.NightLights{}, vulkan.SunRays{}, false
	}()
	if t == nil || e.g.failed || !(weather || lights || rays || occlusion || shadows) {
		return
	}
	g := &e.g
	var draw, read, program, vao, active int32
	var viewport [4]int32
	var mask [4]bool
	gl.GetIntegerv(gl.DRAW_FRAMEBUFFER_BINDING, &draw)
	gl.GetIntegerv(gl.READ_FRAMEBUFFER_BINDING, &read)
	gl.GetIntegerv(gl.CURRENT_PROGRAM, &program)
	gl.GetIntegerv(gl.VERTEX_ARRAY_BINDING, &vao)
	gl.GetIntegerv(gl.VIEWPORT, &viewport[0])
	gl.GetBooleanv(gl.COLOR_WRITEMASK, &mask[0])
	gl.GetIntegerv(gl.ACTIVE_TEXTURE, &active)
	var blendSrc, blendDst [2]int32
	gl.GetIntegerv(gl.BLEND_SRC_RGB, &blendSrc[0])
	gl.GetIntegerv(gl.BLEND_DST_RGB, &blendDst[0])
	gl.GetIntegerv(gl.BLEND_SRC_ALPHA, &blendSrc[1])
	gl.GetIntegerv(gl.BLEND_DST_ALPHA, &blendDst[1])
	caps := [...]uint32{gl.DEPTH_TEST, gl.BLEND, gl.CULL_FACE, gl.SCISSOR_TEST, gl.CLIP_DISTANCE0}
	var enabled [len(caps)]bool
	for i, c := range caps {
		enabled[i] = gl.IsEnabled(c)
		gl.Disable(c)
	}
	g.prepare(t)
	gl.ColorMask(true, true, true, false)
	gl.BindVertexArray(g.vao)
	w, h := t.width, t.height

	if shadows {
		e.shadowPass(t, w, h)
	}
	if lights {
		e.nightLights(t, w, h)
	}
	if weather {
		e.weatherPass(t, w, h)
	}
	if occlusion {
		e.occlusionPass(t, w, h)
	}
	if rays {
		e.raysPass(t, w, h)
	}

	gl.BindFramebuffer(gl.DRAW_FRAMEBUFFER, uint32(draw))
	gl.BindFramebuffer(gl.READ_FRAMEBUFFER, uint32(read))
	gl.Viewport(viewport[0], viewport[1], viewport[2], viewport[3])
	gl.UseProgram(uint32(program))
	gl.BindVertexArray(uint32(vao))
	gl.ColorMask(mask[0], mask[1], mask[2], mask[3])
	gl.BlendFuncSeparate(uint32(blendSrc[0]), uint32(blendDst[0]), uint32(blendSrc[1]), uint32(blendDst[1]))
	for i, c := range caps {
		if enabled[i] {
			gl.Enable(c)
		} else {
			gl.Disable(c)
		}
	}
	gl.ActiveTexture(uint32(active))
}

func (e *PostEffects) weatherPass(t *WaterTarget, w, h int32) {
	g := &e.g
	p := g.program("weather", shaders.WeatherFragment)
	if p == nil {
		g.failed = true
		return
	}
	g.copyScene(t)
	x := e.weather
	gl.UseProgram(p.id)
	p.vec4("w_right", [4]float32{x.Right[0], x.Right[1], x.Right[2], x.TanHalf})
	p.vec4("w_up", [4]float32{x.Up[0], x.Up[1], x.Up[2], x.Near})
	p.vec4("w_forward", [4]float32{x.Forward[0], x.Forward[1], x.Forward[2], x.Seconds})
	p.vec4("w_eye", [4]float32{x.Eye[0], x.Eye[1], x.Eye[2], x.Kind})
	p.vec4("w_amount", [4]float32{x.Falling, x.Settled, x.Lightning, 0})
	p.vec4("w_haze", [4]float32{x.Haze[0], x.Haze[1], x.Haze[2], x.HazeEnd})
	layer := g.layer(2)
	p.vec4("w_extra", [4]float32{x.Far, 0, x.FogRamp, x.Fog})
	p.vec4("w_sun", [4]float32{x.Sun[0], x.Sun[1], x.Sun[2], x.FogStart})
	g.run(p, t, layer.fbo, layer.width, layer.height, nil, false)
	p.vec4("w_extra", [4]float32{x.Far, 1, x.FogRamp, x.Fog})
	g.run(p, t, g.output, w, h, layer, false)
}

func (e *PostEffects) occlusionPass(t *WaterTarget, w, h int32) {
	g := &e.g
	p := g.program("ambient occlusion", shaders.AmbientOcclusionFragment)
	if p == nil {
		g.failed = true
		return
	}
	g.copyScene(t)
	layer := g.layer(2)
	gl.UseProgram(p.id)
	gl.Uniform1f(p.loc("params_near"), e.near)
	gl.Uniform1f(p.loc("params_tanHalf"), e.tan)
	gl.Uniform1i(p.loc("params_mode"), 0)
	g.run(p, t, layer.fbo, layer.width, layer.height, nil, false)
	gl.Uniform1i(p.loc("params_mode"), 1)
	g.run(p, t, g.output, w, h, layer, false)
}

func (e *PostEffects) raysPass(t *WaterTarget, w, h int32) {
	g := &e.g
	p := g.program("sun rays", shaders.SunRaysFragment)
	if p == nil {
		g.failed = true
		return
	}
	g.copyScene(t)
	r := e.rays
	layer := g.layer(4)
	gl.UseProgram(p.id)
	p.vec4("r_color", [4]float32{r.Color[0], r.Color[1], r.Color[2], float32(w) / float32(h)})
	p.vec4("r_sun", [4]float32{r.X, r.Y, r.Strength, 0})
	g.run(p, t, layer.fbo, layer.width, layer.height, nil, false)
	p.vec4("r_sun", [4]float32{r.X, r.Y, r.Strength, 1})
	g.run(p, t, g.output, w, h, layer, false)
}

func (e *PostEffects) nightLights(t *WaterTarget, w, h int32) {
	g := &e.g
	p := g.program("night lights", shaders.NightLightsFragment)
	if p == nil {
		g.failed = true
		return
	}
	g.copyScene(t)
	c := e.lights
	layer := g.layer(2)
	set := func(l vulkan.NightLight, mode float32) {
		p.vec4("l_right", [4]float32{c.Right[0], c.Right[1], c.Right[2], c.TanHalfY * float32(w) / float32(h)})
		p.vec4("l_up", [4]float32{c.Up[0], c.Up[1], c.Up[2], c.TanHalfY})
		p.vec4("l_forward", [4]float32{c.Forward[0], c.Forward[1], c.Forward[2], c.Near})
		p.vec4("l_eye", [4]float32{c.Eye[0], c.Eye[1], c.Eye[2], c.Far})
		p.vec4("l_at", [4]float32{l.Pos[0], l.Pos[1], l.Pos[2], l.Radius})
		p.vec4("l_color", [4]float32{l.Color[0], l.Color[1], l.Color[2], mode})
	}
	gl.UseProgram(p.id)
	gl.BindFramebuffer(gl.DRAW_FRAMEBUFFER, layer.fbo)
	black := [4]float32{}
	gl.ClearBufferfv(gl.COLOR, 0, &black[0])
	for _, l := range c.Lights {
		x, y, rw, rh, ok := lightRect(c, l, layer.width, layer.height)
		if !ok {
			continue
		}
		gl.Enable(gl.SCISSOR_TEST)
		gl.Scissor(x, y, rw, rh)
		set(l, 0)
		g.run(p, t, layer.fbo, layer.width, layer.height, nil, true)
	}
	gl.Disable(gl.SCISSOR_TEST)
	set(vulkan.NightLight{}, 1)
	g.run(p, t, g.output, w, h, layer, true)
}
