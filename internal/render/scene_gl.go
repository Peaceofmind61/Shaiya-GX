package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	shaders "github.com/Spelunkern/Shaiya-GX/internal/render/glshaders"
	"strings"
)

type dx11SceneState struct {
	shadow                                            bool
	world                                             M4
	viewDepth, lightAmbient, fogStartColor, clipPlane [4]float32
	fogEnd, corpseFade                                float32
	lit, replaceAlpha, reverseDepth                   bool
}

type dx11Instance struct {
	transform, world M4
	viewDepth, tint  [4]float32
}

type dx11ModelStyle struct {
	waterBackground                 *Texture
	waterNormals                    [2]*Texture
	waterTime                       float32
	waterBelow                      bool
	reflection                      *Texture
	reflectionWeight                float32
	shadowMode                      uint32
	cullBack                        bool
	instances                       []dx11Instance
	scene                           dx11SceneState
	lit, replaceAlpha               bool
	effect                          bool
	effectSource, effectDestination int32
	effectRepeat                    bool
	tint                            [4]float32
	alphaRef                        float32
	blend, additive, noDepth        bool
	uvOffset                        [2]float32
	lightmap                        *Texture
	tileSize                        float32
}

func NewScene3D() (*Scene3D, error) {
	vertex := shaders.SceneVertex
	if sceneStorageSupported {
		vertex = strings.Replace(vertex, "#version 450 core\n", "#version 450 core\n#define SCENE_STORAGE\n", 1)
	} else if gl.Core33 && coreCrowdTexels != 0 {
		vertex = strings.Replace(vertex, "#version 450 core\n", "#version 450 core\n#define GX_GL33_CLOTH\n", 1)
	}
	p, err := Program("3D scene", vertex, shaders.SceneFragment)
	if err != nil {
		return nil, err
	}
	u := func(n string) int32 { return gl.GetUniformLocation(p, gl.Str(n+"\x00")) }
	if gl.Core33 && coreCrowdTexels != 0 {
		gl.ProgramUniform1i(p, u("clothPositionAtlas"), 11)
		gl.ProgramUniform1i(p, u("clothPlacementAtlas"), 12)
		gl.ProgramUniform1i(p, u("instanceColorAtlas"), 13)
		gl.ProgramUniform1i(p, u("effectKeyAtlas"), 14)
		gl.ProgramUniform1i(p, u("effectPoseAtlas"), 15)
	}
	return &Scene3D{prog: p, day: dayLocations(p), uRealistic: u("waterRealistic"), uWaterLight: u("waterLight"), uRain: u("rainWater"), uClothBase: u("clothBase"), uInstanced: u("instanced"), uInstanceColorOffset: u("instanceColorOffset"), uEffectPoseOffset: u("effectPoseOffset"), uTerrainLight: u("hasTerrainLight"), uTerrainLayerBit: u("terrainLayerBit"), uWorld: u("world"), uViewProj: u("worldViewProj"), uView: u("worldView"), uLight: u("lightDir"),
		uAmb: u("ambient"), uLit: u("lit"), uMode: u("mode"), uRef: u("alphaRef"), uFogColor: u("fogColor"), uFogRange: u("fogRange"), uTile: u("tileSize"), uTint: u("tint"), uUVOff: u("uvOffset"), uClipPlane: u("clipPlane"), uWaterReflection: u("hasWaterReflection"), uWaterViewport: u("waterViewport"), uWaterNormals: u("hasWaterNormals"), uWaterTime: u("waterTime"), uWaterBelow: u("waterBelow"),
		LightDir: V3{-1, -1, -1}, Ambient: 128.0 / 255}, nil
}

// UsesOpenGL33 reports whether this scene uses the compatibility renderer.

func (s *Scene3D) UsesOpenGL33() bool { return !s.UsesVulkan() && gl.Core33 }

func (s *Scene3D) BeginGL() {
	s.worldUniformsValid = false
	s.projection = s.depthProjection(s.Proj)

	if nativeClipDepth {
		gl.ClipControl(gl.LOWER_LEFT, gl.ZERO_TO_ONE)
	}
	gl.Enable(gl.DEPTH_TEST)
	s.applyDepthMode()
	gl.DepthMask(true)
	gl.Disable(gl.CULL_FACE)
	gl.UseProgram(s.prog)
	if s.ClipPlane != [4]float32{} {
		gl.Enable(gl.CLIP_DISTANCE0)
	} else {
		gl.Disable(gl.CLIP_DISTANCE0)
	}
	gl.Uniform4fv(s.uClipPlane, 1, &s.ClipPlane[0])
	gl.Uniform3f(s.uLight, s.LightDir[0], s.LightDir[1], s.LightDir[2])
	gl.Uniform1f(s.uAmb, s.Ambient)
	gl.Uniform3f(s.uFogColor, s.FogColor[0], s.FogColor[1], s.FogColor[2])
	gl.Uniform2f(s.uFogRange, s.FogStart, s.FogEnd)
	s.day.set(s)
}

func (s *Scene3D) EndGL() {
	if s.vulkanFrame != nil {
		return
	}
	gl.Disable(gl.CLIP_DISTANCE0)
	gl.Disable(gl.DEPTH_TEST)
	gl.DepthMask(true)
	gl.Disable(gl.BLEND)
}

func (s *Scene3D) DrawSolidGL(m *Mesh, tint [4]float32) {
	if s.sunCapture { // the sun depth holds solid casters only
		return
	}
	id := Identity()

	s.setWorld(id)
	gl.Uniform1i(s.uMode, 5)
	gl.Uniform1i(s.uLit, 0)
	gl.Uniform1f(s.uRef, -1)
	gl.Uniform4f(s.uTint, tint[0], tint[1], tint[2], tint[3])
	s.blend(false)
	m.Draw()
}

func (s *Scene3D) DrawWaterGL(m *Mesh, t *Texture, tileSize float32, tint [4]float32) {
	if s.sunCapture { // the sun depth holds solid casters only
		return
	}
	id := Identity()

	s.setWorld(id)
	gl.Uniform1i(s.uMode, 6)
	gl.Uniform1i(s.uLit, 0)
	gl.Uniform1f(s.uRef, 0)
	gl.Uniform1f(s.uTile, tileSize)
	gl.Uniform4f(s.uTint, tint[0], tint[1], tint[2], tint[3])
	realistic := s.RealisticWater && s.WaterDepth != nil && s.WaterNormals[0] != nil && s.WaterNormals[1] != nil && !s.WaterBelow
	gl.Uniform1i(s.uRealistic, b2i(realistic))
	if realistic {
		// The same lighting terms the Vulkan draw hands the water.
		light := s.WaterLighting
		if light[2] == 0 {
			light = M4{1, 1, 1, 0, 1, .97, .87, 0, 0, .643, .766, 0}
		} else {
			level := min(max((light[0]-.06)/.37, 0), 1)
			light[0] = level * level * (3 - 2*level)
		}
		gl.UniformMatrix4fv(s.uWaterLight, 1, false, &light[0])
		gl.Uniform4fv(s.uRain, 1, &s.Rain[0])
		gl.Uniform2f(s.uUVOff, s.WaterSpan, 0)
		gl.Uniform1f(s.uWaterTime, s.WaterTime)
		gl.BindTextureUnit(1, s.WaterDepth.ID)
		gl.BindTextureUnit(5, s.WaterNormals[0].ID)
		gl.BindTextureUnit(6, s.WaterNormals[1].ID)
		var viewport [4]int32
		gl.GetIntegerv(gl.VIEWPORT, &viewport[0])
		gl.Uniform4f(s.uWaterViewport, float32(viewport[0]), float32(viewport[1]), float32(viewport[2]), float32(viewport[3]))
	}
	if s.WaterReflection != nil && s.WaterReflection.color != 0 {
		var viewport [4]int32
		gl.GetIntegerv(gl.VIEWPORT, &viewport[0])
		gl.Uniform1i(s.uWaterReflection, 1)
		below := int32(0)
		if s.WaterBelow {
			below = 1
		}
		gl.Uniform1i(s.uWaterBelow, below)
		gl.Uniform4f(s.uWaterViewport, float32(viewport[0]), float32(viewport[1]), float32(viewport[2]), float32(viewport[3]))
		gl.BindTextureUnit(3, s.WaterReflection.color)
		if (s.WaterBelow || s.waterBackground != nil) && s.WaterNormals[0] != nil && s.WaterNormals[1] != nil {
			gl.Uniform1i(s.uWaterNormals, 1)
			gl.Uniform1f(s.uWaterTime, s.WaterTime)
			if !s.WaterBelow {
				gl.BindTextureUnit(4, s.waterBackground.ID)
			}
			gl.BindTextureUnit(5, s.WaterNormals[0].ID)
			gl.BindTextureUnit(6, s.WaterNormals[1].ID)
		} else {
			gl.Uniform1i(s.uWaterNormals, 0)
		}
	} else {
		gl.Uniform1i(s.uWaterReflection, 0)
		gl.Uniform1i(s.uWaterNormals, 0)
	}
	gl.BindTextureUnit(0, t.ID)
	s.blend(true)
	gl.DepthMask(false)
	m.Draw()
	gl.DepthMask(true)
	gl.Disable(gl.BLEND)
}

func (s *Scene3D) drawVisibleModelGL(m *Mesh, t *Texture, world M4, alphaRef float32, blend, lit bool) {

	s.setWorld(world)
	gl.Uniform1i(s.uMode, 0)
	if s.Shadow {
		gl.Uniform1i(s.uMode, 7)
		blend = false
	}
	lighting := int32(0)
	if lit {
		lighting = 1
	}
	gl.Uniform1i(s.uLit, lighting)
	gl.Uniform1f(s.uRef, alphaRef)
	s.blend(blend)
	bindDiffuse(t)
	m.Draw()
}

func (s *Scene3D) terrainLayerState(layer TerrainSplat, light, layerBlocks *Texture, first bool) {
	gl.Uniform1f(s.uTile, layer.TileSize)
	id := Identity()
	s.setWorld(id)
	gl.Uniform1i(s.uMode, 1)
	gl.Uniform1i(s.uLit, 0)
	if first {
		gl.Uniform1f(s.uRef, -1)
		s.blend(false)
	} else {
		gl.Uniform1f(s.uRef, 7.5/255)
		s.blend(true)
	}
	var layerBit uint32
	if !first && layerBlocks != nil {
		gl.BindTextureUnit(terrainLayerBlocksUnit, layerBlocks.ID)
		layerBit = layer.LayerBit
	}
	gl.Uniform1ui(s.uTerrainLayerBit, layerBit)
	gl.BindTextureUnit(0, layer.Mask.ID)
	gl.BindTextureUnit(1, layer.Tile.ID)
	gl.Uniform1i(s.uTerrainLight, 0)
	if light != nil {
		gl.BindTextureUnit(2, light.ID)
		gl.Uniform1i(s.uTerrainLight, 1)
	}
}

func (s *Scene3D) DrawLightmapGL(m *Mesh, lm *Texture) {
	id := Identity()

	s.setWorld(id)
	gl.Uniform1i(s.uMode, 2)
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.DST_COLOR, gl.ZERO)
	gl.BindTextureUnit(0, lm.ID)
	m.Draw()
	gl.Disable(gl.BLEND)
}

func (s *Scene3D) blend(on bool) {
	if on {
		gl.Enable(gl.BLEND)
		gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
	} else {
		gl.Disable(gl.BLEND)
	}
}

func (t *Texture) SetWrapGL(repeat bool) {
	if t == nil {
		return
	}
	t.repeat = repeat
	if t.alternate != nil || t.vulkan != nil {
		return
	}
	mode := int32(gl.CLAMP_TO_EDGE)
	if repeat {
		mode = gl.REPEAT
	}
	gl.TextureParameteri(t.ID, gl.TEXTURE_WRAP_S, mode)
	gl.TextureParameteri(t.ID, gl.TEXTURE_WRAP_T, mode)
}

func (s *Scene3D) BeginSkyGL() {
	s.projection = s.depthProjection(s.SkyProj)

	gl.Disable(gl.CLIP_DISTANCE0)
	gl.Disable(gl.DEPTH_TEST)
	gl.DepthMask(false)
}

func (s *Scene3D) EndSkyGL() {
	s.projection = s.depthProjection(s.Proj)

	if s.ClipPlane != [4]float32{} {
		gl.Enable(gl.CLIP_DISTANCE0)
	}
	gl.Enable(gl.DEPTH_TEST)
	gl.DepthMask(true)
	gl.Disable(gl.BLEND)
}

// drawPaintedSkyGL draws the dome from the palette (Better Skies).
func (s *Scene3D) drawPaintedSkyGL(m *Mesh, world, palette M4) {
	s.setWorld(world)
	gl.Uniform1i(s.uMode, 14)
	gl.Uniform1i(s.uLit, 0)
	gl.UniformMatrix4fv(s.day.palette, 1, false, &palette[0])
	s.blend(false)
	m.Draw()
}

func (s *Scene3D) DrawUnlitTintGL(m *Mesh, t *Texture, world M4, tint [4]float32, uvOff [2]float32) {
	if s.sunCapture { // the sun depth holds solid casters only
		return
	}

	s.setWorld(world)
	gl.Uniform1i(s.uMode, 3)
	gl.Uniform4f(s.uTint, tint[0], tint[1], tint[2], tint[3])
	gl.Uniform2f(s.uUVOff, uvOff[0], uvOff[1])
	s.blend(true)
	bindDiffuse(t)
	m.Draw()
}

func (s *Scene3D) drawLightmappedGL(m *Mesh, t, lm *Texture, visible bool) {
	if !visible && s.meshOccluded(m, Identity()) {
		return
	}
	id := Identity()

	s.setWorld(id)
	gl.Uniform1i(s.uMode, 4)
	gl.Uniform1f(s.uRef, NativeWorldAlphaRef(true))
	s.blend(false)
	bindDiffuse(t)
	gl.BindTextureUnit(1, lm.ID)
	m.Draw()
}

func (s *Scene3D) DrawTintedGL(m *Mesh, t *Texture, world M4, tint [4]float32, blend, additive bool) {
	if s.sunCapture { // the sun depth holds solid casters only
		return
	}
	if t == nil {
		return
	}

	s.setWorld(world)
	gl.Uniform1i(s.uMode, 3)
	gl.Uniform4f(s.uTint, tint[0], tint[1], tint[2], tint[3])
	gl.Uniform2f(s.uUVOff, 0, 0)
	if blend {
		gl.Enable(gl.BLEND)
		if additive {
			gl.BlendFunc(gl.SRC_ALPHA, gl.ONE)
		} else {
			gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
		}
		gl.DepthMask(false)
	} else {
		gl.Disable(gl.BLEND)
	}
	gl.BindTextureUnit(0, t.ID)
	m.Draw()
	gl.DepthMask(true)
	gl.Disable(gl.BLEND)
}

// Combine model and camera transforms before the shader adds small local
// positions. This avoids float cancellation at map coordinates, as Godot's
// MODELVIEW_MATRIX, while retaining the native LH camera and projection.
func (s *Scene3D) setWorld(world M4) {
	gl.Uniform1i(s.uInstanced, 0)
	mv := s.modelView(world)
	mvp := mv.Mul(s.projection)
	if s.worldUniformsValid && s.uniformWorld == world && s.uniformView == mv && s.uniformVP == mvp {
		return
	}
	s.uniformWorld, s.uniformView, s.uniformVP = world, mv, mvp
	s.worldUniformsValid = true
	gl.UniformMatrix4fv(s.uWorld, 1, false, &s.uniformWorld[0])
	gl.UniformMatrix4fv(s.uView, 1, false, &s.uniformView[0])
	gl.UniformMatrix4fv(s.uViewProj, 1, false, &s.uniformVP[0])
}

func (s *Scene3D) applyDepthMode() {
	if s.ReverseDepth && !s.Shadow {
		gl.DepthFunc(gl.GEQUAL)
		gl.ClearDepth(0)
	} else {
		gl.DepthFunc(gl.LEQUAL)
		gl.ClearDepth(1)
	}
}

func (s *Scene3D) drawModelFadedGL(m *Mesh, t *Texture, world M4, alphaRef, opacity float32, lit bool) {
	if s.Shadow || s.meshOccluded(m, world) {
		return
	}

	s.setWorld(world)
	gl.Uniform1i(s.uMode, 9)
	lighting := int32(0)
	if lit {
		lighting = 1
	}
	gl.Uniform1i(s.uLit, lighting)
	gl.Uniform1f(s.uRef, alphaRef)
	gl.Uniform4f(s.uTint, 1, 1, 1, opacity)
	s.blend(true)
	if lit {
		gl.Enable(gl.CULL_FACE)
		gl.FrontFace(gl.CW)
		gl.CullFace(gl.BACK)
	} else {
		gl.Disable(gl.CULL_FACE)
	}
	gl.DepthMask(true)
	bindDiffuse(t)
	m.Draw()
	gl.Disable(gl.CULL_FACE)
	gl.FrontFace(gl.CCW)
	gl.Disable(gl.BLEND)
}

func (s *Scene3D) DrawClothOverlayGL(m *Mesh, t *Texture, world M4, tint [4]float32) {
	if s.sunCapture { // the sun depth holds solid casters only
		return
	}
	if s.Shadow || s.meshOccluded(m, world) {
		return
	}

	gl.Disable(gl.CULL_FACE)
	gl.DepthMask(false)
	s.DrawUnlitTint(m, t, world, tint, [2]float32{})
	gl.DepthMask(true)
}

// sceneGL is the OpenGL state of a Scene3D.
type sceneGL struct {
	coreEffectUploadBytes          int
	uniformWorld                   M4
	uniformView                    M4
	uniformVP                      M4
	worldUniformsValid             bool
	effectPoseAtlas                vertexTexels
	effectColorAtlas               vertexTexels
	instanceBuffer                 uint32
	instanceBytes                  uint64
	instanceCount                  int
	instanceData                   []float32
	uInstanced                     int32
	uClothBase                     int32
	uInstanceColorOffset           int32
	uEffectPoseOffset              int32
	uTerrainLight                  int32
	uTerrainLayerBit               int32
	effectStream                   *Mesh
	effectQueue                    effectQueue
	effectPipeline                 effectPipeline
	mapPipeline                    mapPipeline
	packedMapProgram               packedMapShader
	packedTranslucentMapProgram    packedMapShader
	prog                           uint32
	uWorld                         int32
	uViewProj                      int32
	uView                          int32
	uLight                         int32
	uAmb                           int32
	uLit                           int32
	uMode                          int32
	uRef                           int32
	uFogColor                      int32
	uFogRange                      int32
	uTile                          int32
	uTint                          int32
	uUVOff                         int32
	uClipPlane                     int32
	uWaterReflection               int32
	uWaterViewport                 int32
	uWaterNormals                  int32
	uWaterTime                     int32
	uWaterBelow                    int32
	day                            dayUniforms
	uRealistic, uWaterLight, uRain int32
	terrainIndirect                uint32
	terrainIndirectBytes           uint64
	terrainCommands                []terrainCommand
	terrainCounts                  []int32
	terrainOffsets                 []uintptr
	terrainSplats                  [splatLayers + 1]*terrainSplatProgram // OpenGL, by layer count
	waterBackgroundFBO             uint32
	waterBackgroundFor             uint32
}
