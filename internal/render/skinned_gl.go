package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	shaders "github.com/Spelunkern/Shaiya-GX/internal/render/glshaders"
	"log"
	"strings"
	"unsafe"
)

func NewSkinMesh(v []SkinVertex, idx []uint32) *SkinMesh {
	m := &SkinMesh{Count: int32(len(idx)), vertexCount: len(v)}
	if len(v) == 0 || len(idx) == 0 {
		return m
	}
	gl.CreateBuffers(1, &m.vbo)
	gl.NamedBufferStorage(m.vbo, len(v)*skinVertexStride, unsafe.Pointer(&v[0]), 0)
	gl.CreateBuffers(1, &m.ebo)
	var indexBytes uintptr
	m.indexType, indexBytes = uploadMeshIndices(m.ebo, idx)
	m.bytes = uint64(len(v)*skinVertexStride + len(idx)*int(indexBytes))
	addGPUBytes(m.bytes)
	gl.CreateVertexArrays(1, &m.vao)
	bindSkinMeshLayout(m.vao, m.vbo, m.ebo)
	return m
}

func bindSkinMeshLayout(vao, vbo, ebo uint32) {
	gl.VertexArrayVertexBuffer(vao, 0, vbo, 0, int32(skinVertexStride))
	gl.VertexArrayElementBuffer(vao, ebo)
	for i, a := range []struct {
		n   int32
		off uint32
	}{{3, 0}, {3, 12}, {2, 24}, {3, 32}} {
		gl.EnableVertexArrayAttrib(vao, uint32(i))
		gl.VertexArrayAttribFormat(vao, uint32(i), a.n, gl.FLOAT, false, a.off)
		gl.VertexArrayAttribBinding(vao, uint32(i), 0)
	}
	gl.EnableVertexArrayAttrib(vao, 4)
	gl.VertexArrayAttribIFormat(vao, 4, 3, gl.UNSIGNED_BYTE, 44)
	gl.VertexArrayAttribBinding(vao, 4, 0)
}

func (m *SkinMesh) DeleteGL() {
	if m == nil {
		return
	}
	if m.alternate != nil {
		m.alternate.Close()
		*m = SkinMesh{}
		return
	}
	if m.vulkan != nil {
		m.vulkan.Close()
		*m = SkinMesh{}
		return
	}
	if m.vao == 0 {
		return
	}
	gl.DeleteVertexArrays(1, &m.vao)
	gl.DeleteBuffers(1, &m.vbo)
	gl.DeleteBuffers(1, &m.ebo)
	removeGPUBytes(m.bytes)
	*m = SkinMesh{}
}

func NewSkinner() (*Skinner, error) {
	vertex := shaders.SkinVertex
	name := "skinned meshes"
	if skinCrowdSupported {
		define := "SKIN_CROWD"
		if gl.Core33 {
			define = "GX_GL33_CROWD"
		}
		vertex = strings.Replace(vertex, "#version 450 core\n", "#version 450 core\n#define "+define+"\n", 1)
		name = "skinned instancing"
	}
	p, err := Program(name, vertex, shaders.SceneFragment)
	if err != nil {
		return nil, err
	}
	var palette uint32
	gl.CreateBuffers(1, &palette)
	gl.NamedBufferData(palette, MaxBones*64, nil, gl.STREAM_DRAW)
	addGPUBytes(MaxBones * 64)
	k := skinProgram(p, palette)
	if gl.Core33 && skinCrowdSupported {
		gl.ProgramUniform1i(p, gl.GetUniformLocation(p, gl.Str("crowdInstances\x00")), 9)
		gl.ProgramUniform1i(p, gl.GetUniformLocation(p, gl.Str("crowdPalette\x00")), 10)
	}
	if skinMultidrawSupported {
		vertex := strings.Replace(vertex, "#version 450 core\n", "#version 450 core\n#extension GL_ARB_shader_draw_parameters : require\n#define SKIN_INDIRECT\n", 1)
		if skinIndirectSupported {
			fragment := strings.Replace(shaders.SceneFragment, "#version 450 core\n", "#version 450 core\n#extension GL_ARB_bindless_texture : require\n#define SKIN_INDIRECT\n", 1)
			indirect, err := Program("skinned bindless indirect", vertex, fragment)
			if err != nil {
				log.Printf("skinned bindless shader: %v", err)
			} else {
				k.indirect = skinProgram(indirect, palette)
			}
		}
		if k.indirect == nil {
			fragment := strings.Replace(shaders.SceneFragment, "#version 450 core\n", "#version 450 core\n#define SKIN_INDIRECT\n#define SKIN_BOUND\n", 1)
			indirect, err := Program("skinned bound indirect", vertex, fragment)
			if err != nil {
				log.Printf("skinned bound shader: %v", err)
			} else {
				k.indirect = skinProgram(indirect, palette)
				k.indirect.boundCrowdTextures = true
				log.Printf("OpenGL crowd draw path: indirect with bound textures")
			}
		}
	}
	return k, nil
}

func skinProgram(p, palette uint32) *Skinner {
	u := func(n string) int32 { return gl.GetUniformLocation(p, gl.Str(n+"\x00")) }
	return &Skinner{prog: p, uCrowdBase: u("crowdBase"), uCrowdDrawOffset: u("drawOffset"), palette: palette, uBoneCount: u("boneCount"), uWorld: u("world"), uViewProj: u("worldViewProj"), uView: u("worldView"),
		uLight: u("lightDir"), uAmb: u("ambient"), uMode: u("mode"), uRef: u("alphaRef"),
		uFogColor: u("fogColor"), uFogRange: u("fogRange"), uClipPlane: u("clipPlane"), uOpacity: u("actorOpacity"), uCorpseFade: u("corpseFade"), day: dayLocations(p)}
}

func (k *Skinner) BeginGL(s *Scene3D, ambient float32) {
	if k.native {
		k.camera = s
		k.view, k.projection = s.View, s.depthProjection(s.Proj)
		k.nativeAmbient, k.opacity, k.nativeFade, k.nativePalette = ambient, 1, 0, 0
		return
	}
	// A creature can follow UI previews, shadows or transparent emitters.
	// Establish its own depth contract instead of inheriting the previous pass.
	gl.Enable(gl.DEPTH_TEST)
	s.applyDepthMode()
	gl.DepthMask(true)
	gl.Disable(gl.BLEND)
	gl.Disable(gl.CULL_FACE)
	gl.Disable(gl.POLYGON_OFFSET_FILL)
	gl.UseProgram(k.prog)
	k.SetOpacity(1)
	k.SetCorpseFade(0)
	gl.BindBufferBase(gl.UNIFORM_BUFFER, 0, k.palette)
	gl.Uniform4fv(k.uClipPlane, 1, &s.ClipPlane[0])
	k.view, k.projection = s.View, s.depthProjection(s.Proj)
	k.camera = s
	gl.Uniform3f(k.uLight, s.LightDir[0], s.LightDir[1], s.LightDir[2])
	gl.Uniform1f(k.uAmb, ambient)
	gl.Uniform3f(k.uFogColor, s.FogColor[0], s.FogColor[1], s.FogColor[2])
	gl.Uniform2f(k.uFogRange, s.FogStart, s.FogEnd)
	k.day.set(s)
	// Native skin uses material/actor opacity, not DDS alpha, after the
	// alpha-test decision. Low-alpha shoulder textures must still write an
	// opaque surface into offscreen world and portrait buffers.
	gl.Uniform1i(k.uMode, 10)
	if s.Shadow {
		gl.Uniform1i(k.uMode, 7)
	}
}

func (k *Skinner) SetWorldGL(world M4) {
	mv := k.camera.modelView(world)
	mvp := mv.Mul(k.projection)
	k.uniformWorld, k.uniformView, k.uniformVP = world, mv, mvp
	if k.native {
		return
	}
	gl.UniformMatrix4fv(k.uWorld, 1, false, &k.uniformWorld[0])
	gl.UniformMatrix4fv(k.uView, 1, false, &k.uniformView[0])
	gl.UniformMatrix4fv(k.uViewProj, 1, false, &k.uniformVP[0])
}

func (k *Skinner) SetPaletteGL(bones []M4) {
	n := min(len(bones), MaxBones)

	if k.native {
		k.nativePalette = k.camera.vulkanFrame.AddSkinPalette(skinPaletteMatrices(bones[:n]))
		return
	}
	gl.Uniform1i(k.uBoneCount, int32(n))
	if n > 0 {
		// Fresh storage per actor, full block size for the uniform binding.
		gl.NamedBufferData(k.palette, MaxBones*64, nil, gl.STREAM_DRAW)
		gl.NamedBufferSubData(k.palette, 0, n*64, unsafe.Pointer(&bones[0][0]))
	}
}

func (k *Skinner) DeleteGL() {
	if k == nil {
		return
	}

	if k.palette == 0 {
		return
	}
	gl.DeleteBuffers(1, &k.palette)
	gl.DeleteProgram(k.prog)
	if k.indirect != nil {
		gl.DeleteProgram(k.indirect.prog)
		k.indirect = nil
	}
	for i, buffer := range k.crowdBuffers {
		if buffer != 0 {
			gl.DeleteBuffers(1, &k.crowdBuffers[i])
			removeGPUBytes(k.crowdBytes[i])
		}
	}
	k.crowdAtlas.delete()
	removeGPUBytes(MaxBones * 64)
	k.palette, k.prog = 0, 0
}

func (k *Skinner) drawGL(m *SkinMesh, t *Texture, alphaRef float32, twoSided bool) {
	if m.Count == 0 {
		return
	}

	if k.native {
		k.drawVulkan(m, t, alphaRef, twoSided)
		return
	}
	gl.Uniform1f(k.uRef, alphaRef)
	// Native skinned surfaces use clockwise front faces, including opaque NPCs.
	if twoSided {
		gl.Disable(gl.CULL_FACE)
	} else {
		gl.Enable(gl.CULL_FACE)
		gl.FrontFace(gl.CW)
		gl.CullFace(gl.BACK)
	}
	if k.opacity < 1 {
		gl.Enable(gl.BLEND)
		gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
		gl.DepthMask(true)
	} else {
		gl.Disable(gl.BLEND)
	}
	bindDiffuse(t)
	gl.BindVertexArray(m.vao)
	gl.DrawElements(gl.TRIANGLES, m.Count, m.indexType, nil)
	gl.DepthMask(true)
	gl.Disable(gl.CULL_FACE)
	gl.FrontFace(gl.CCW)
	gl.Disable(gl.BLEND)
	drawCalls++
}

func (k *Skinner) SetAmbientGL(ambient float32) {
	if k.native {
		k.nativeAmbient = ambient
		return
	}
	gl.Uniform1f(k.uAmb, ambient)
}

func (k *Skinner) SetOpacityGL(alpha float32) {
	k.opacity = alpha
	if k.native {
		return
	}
	gl.Uniform1f(k.uOpacity, alpha)
	if alpha < 1 {
		gl.Uniform1i(k.uMode, 10)
	}
}

func (k *Skinner) SetCorpseFadeGL(fade float32) {
	fade = min(1, max(0, fade))
	if k.native {
		k.nativeFade = fade
		return
	}
	gl.Uniform1f(k.uCorpseFade, fade)
}
