package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// Scene3D holds the per-frame camera and draw state.
type Scene3D struct {
	// Post holds the screen-space GX Effects of the OpenGL renderer.
	Post              PostEffects
	LimitCrowdUploads bool

	HideMapEffects       bool
	TemporalJitter       [2]float32
	StaticObjectLOD      bool
	GeometryReduction    int // 0 high, 1 medium, 2 low
	ViewportW, ViewportH int
	Occlusion            *TerrainOcclusion
	occlusionWorlds      []M4
	occlusionColors      [][4]float32
	HideWeaponEffects    bool
	held                 heldEffects
	// NightGlow is how strongly effects light their surroundings; zero is off.
	DimDungeonGlow      bool // Dungeon Environments is dimming this map
	NightGlow           float32
	Lights              []vulkan.NightLight
	ReverseDepth        bool
	cameraView          M4
	cameraEye           V3
	cameraValid         bool
	projection          M4   // current main/sky projection, combined before vertex transformation
	Shadow              bool // native black silhouette capture, preserving texture alpha
	effectPass          effectPassState
	terrainHalo         terrainHalo
	View, Proj, SkyProj M4
	LightDir            V3
	// Realistic Water: depth of the water per terrain sample over the map span.
	RealisticWater bool
	Pushers        [GrassPushers][4]float32 // what bends the grass
	Wind           [4]float32               // strength, clock and direction of the wind; zero strength is calm
	Rain           [4]float32               // amount of rain striking the water and its clock; zero is dry

	DayLight, DayLift [4]float32 // Better Skies; zero leaves the art as it is
	RichTerrain       bool       // relief, variation and cleaner blends on the ground
	WaterDepth        *Texture
	WaterSpan         float32
	SunMatrix         M4
	SunStrength       float32
	sunCapture        bool
	actorDepth        int
	sunBias           float32
	Ambient           float32
	CharacterAmbient  float32 // optional UI preview fill; zero keeps native character lighting
	FogColor          V3
	FogStart, FogEnd  float32
	ClipPlane         [4]float32 // world-space half-plane; zero disables clipping
	CullProjection    M4         // optional cropped reflection frustum
	WaterReflection   *WaterTarget
	WaterNormals      [2]*Texture
	WaterTime         float32
	WaterLighting     M4 // Ambient brightness and sun or moon for the water draw.
	WaterBelow        bool
	waterBackground   *Texture
	sceneGL
	sceneVulkan
}

// Begin establishes D3D depth range and two-sided drawing. World meshes
// scope back-face culling only for proven coincident front/back surfaces.
func (s *Scene3D) Begin() {
	if gl.Active() {
		s.BeginGL()
		return
	}
	s.projection = s.depthProjection(s.Proj)

	s.vulkanRaster = vulkan.MeshRaster{DepthTest: true, DepthWrite: true, ReverseZ: s.ReverseDepth && !s.Shadow}
}

// GrassPushers is how many walkers can bend grass at once.
const GrassPushers = 8

// SetWeather forwards the frame's rain or snow.
func (s *Scene3D) SetWeather(w vulkan.Weather) {
	if s.vulkanFrame != nil {
		s.vulkanFrame.SetWeather(w)
	} else if gl.Active() {
		s.Post.weather, s.Post.hasWeath = w, w.Kind > 0 || w.Fog > 0
	}
}

// SetNightLights forwards the frame's effect lights.
func (s *Scene3D) SetNightLights(l vulkan.NightLights) {
	if s.vulkanFrame != nil {
		s.vulkanFrame.SetNightLights(l)
	} else if gl.Active() {
		s.Post.lights = l
	}
}

// SetSunRays forwards the frame's light shafts.
func (s *Scene3D) SetSunRays(r vulkan.SunRays) {
	if s.vulkanFrame != nil {
		s.vulkanFrame.SetSunRays(r)
	} else if gl.Active() {
		s.Post.rays = r
	}
}

// End restores the 2D state.
func (s *Scene3D) End() {
	if gl.Active() {
		s.EndGL()
		return
	}

}

// DrawSolid draws a static coloured surface with the world's depth and fog.
func (s *Scene3D) DrawSolid(m *Mesh, tint [4]float32) {
	if gl.Active() {
		s.DrawSolidGL(m, tint)
		return
	}
	id := Identity()

	s.queueVulkan(m, id, vulkanSceneStyle{mode: 5, alphaRef: -1, tint: tint})
}

// DrawWater is the native WTR flipbook surface: tiled albedo * ARGB,
// alpha blending, fog and read-only scene depth.
func (s *Scene3D) DrawWater(m *Mesh, t *Texture, tileSize float32, tint [4]float32) {
	if gl.Active() {
		s.DrawWaterGL(m, t, tileSize, tint)
		return
	}
	id := Identity()

	style := vulkanSceneStyle{mode: 6, tile: tileSize, tint: tint, blend: vulkan.MeshAlpha, noDepthWrite: true}
	style.textures[0] = t
	// Realistic Water needs depth, normals and time even without a reflection.
	if s.WaterDepth != nil {
		style.textures[1], style.uv = s.WaterDepth, [2]float32{s.WaterSpan, 0}
		style.textures[5], style.textures[6], style.waterTime = s.WaterNormals[0], s.WaterNormals[1], s.WaterTime
		style.realisticWater = true
		style.projector = s.WaterLighting
		if style.projector[2] == 0 {
			style.projector = M4{1, 1, 1, 0, 1, .97, .87, 0, 0, .643, .766, 0}
		} else {
			level := min(max((style.projector[0]-.06)/.37, 0), 1)
			style.projector[0] = level * level * (3 - 2*level)
		}
	}
	if target := s.WaterReflection; target != nil && target.nativeTexture != nil {
		style.textures[3], style.waterFlags[0] = target.nativeTexture, 1
		w, h := s.vulkanFrame.Size()
		style.waterViewport = [4]float32{0, 0, float32(w), float32(h)}
		if s.WaterBelow {
			style.waterFlags[2] = 1
		}
		if (s.WaterBelow || s.waterBackground != nil) && s.WaterNormals[0] != nil && s.WaterNormals[1] != nil {
			style.textures[4] = s.waterBackground
			style.textures[5], style.textures[6] = s.WaterNormals[0], s.WaterNormals[1]
			style.waterTime, style.waterFlags[1] = s.WaterTime, 1
		}
	}
	s.queueVulkan(m, id, style)
}

// DrawModel draws a mesh with texture * clamped Gouraud diffuse.
func (s *Scene3D) DrawModel(m *Mesh, t *Texture, world M4, alphaRef float32, blend bool) {
	s.drawModel(m, t, world, alphaRef, blend, true)
}

// DrawEquipment uses the clockwise front faces of the native rigid item pass.
func (s *Scene3D) DrawEquipment(m *Mesh, t *Texture, world M4, alphaRef float32, blend bool) {
	if gl.Active() {
		beginModelFaces(true)
		s.DrawModel(m, t, world, alphaRef, blend)
		endModelFaces(true)
		return
	}
	if gl.Active() {
		beginModelFaces(true)
		s.DrawModel(m, t, world, alphaRef, blend)
		endModelFaces(true)
		return
	}

	s.drawVulkanModel(m, t, world, alphaRef, blend, true, true)
}

func (s *Scene3D) drawModel(m *Mesh, t *Texture, world M4, alphaRef float32, blend, lit bool) {
	if s.meshOccluded(m, world) {
		return
	}
	s.drawVisibleModel(m, t, world, alphaRef, blend, lit)
}

func (s *Scene3D) drawVisibleModel(m *Mesh, t *Texture, world M4, alphaRef float32, blend, lit bool) {
	if gl.Active() {
		s.drawVisibleModelGL(m, t, world, alphaRef, blend, lit)
		return
	}

	s.drawVulkanModel(m, t, world, alphaRef, blend, lit, false)
}

// DrawTerrainLayer draws one layer pass: first opaque, later alpha-blended.
func (s *Scene3D) DrawTerrainLayer(m *Mesh, layer TerrainSplat, light, layerBlocks *Texture, first bool) {
	if gl.Active() {
		s.terrainLayerState(layer, light, layerBlocks, first)
		m.Draw()
		return
	}
	if gl.Active() {
		s.terrainLayerState(layer, light, layerBlocks, first)
		m.Draw()
		return
	}

	s.queueVulkanTerrain(m, layer, light, layerBlocks, first, nil)
}

// DrawLightmap multiplies the frame by the terrain lightmap.
func (s *Scene3D) DrawLightmap(m *Mesh, lm *Texture) {
	if gl.Active() {
		s.DrawLightmapGL(m, lm)
		return
	}
	id := Identity()

	style := vulkanSceneStyle{mode: 2, blend: vulkan.MeshMultiply}
	style.textures[0] = lm
	s.queueVulkan(m, id, style)
}

// SetWrap sets a texture's addressing (terrain tiles repeat).
func (t *Texture) SetWrap(repeat bool) {
	if gl.Active() {
		t.SetWrapGL(repeat)
		return
	}
	if t != nil {
		t.repeat = repeat
	}
}

// BeginSky switches to the sky projection (near 10, far 100000) without
// depth; EndSky restores the scene projection and depth.
func (s *Scene3D) BeginSky() {
	if gl.Active() {
		s.BeginSkyGL()
		return
	}
	s.projection = s.depthProjection(s.SkyProj)

	s.vulkanRaster.DepthTest, s.vulkanRaster.DepthWrite = false, false
}

func (s *Scene3D) EndSky() {
	if gl.Active() {
		s.EndSkyGL()
		return
	}
	s.projection = s.depthProjection(s.Proj)

	s.vulkanRaster.DepthTest, s.vulkanRaster.DepthWrite = true, true
}

// DrawPaintedSky draws the sky dome from a palette instead of its texture.
func (s *Scene3D) DrawPaintedSky(m *Mesh, t *Texture, world, palette M4) {
	if gl.Active() {
		s.drawPaintedSkyGL(m, world, palette)
		return
	}
	style := vulkanSceneStyle{mode: 14, projector: palette}
	style.textures[0] = t
	s.queueVulkan(m, world, style)
}

// DrawUnlit draws texture * (1,1,1,alpha) with alpha blending.
func (s *Scene3D) DrawUnlit(m *Mesh, t *Texture, world M4, alpha float32, uvOff [2]float32) {
	s.DrawUnlitTint(m, t, world, [4]float32{1, 1, 1, alpha}, uvOff)
}

func (s *Scene3D) DrawUnlitTint(m *Mesh, t *Texture, world M4, tint [4]float32, uvOff [2]float32) {
	if gl.Active() {
		s.DrawUnlitTintGL(m, t, world, tint, uvOff)
		return
	}

	style := vulkanSceneStyle{mode: 3, blend: vulkan.MeshAlpha, tint: tint, uv: uvOff}
	style.textures[0] = t
	s.queueVulkan(m, world, style)
}

// DrawLightmapped draws DG geometry: texture * lightmap (clamp), unlit.
func (s *Scene3D) DrawLightmapped(m *Mesh, t, lm *Texture) {
	s.drawLightmapped(m, t, lm, false)
}

func (s *Scene3D) drawLightmapped(m *Mesh, t, lm *Texture, visible bool) {
	if gl.Active() {
		s.drawLightmappedGL(m, t, lm, visible)
		return
	}
	if !visible && s.meshOccluded(m, Identity()) {
		return
	}
	id := Identity()

	style := vulkanSceneStyle{mode: 4, alphaRef: NativeWorldAlphaRef(true)}
	style.textures[0], style.textures[1] = t, lm
	s.queueVulkan(m, id, style)
}

// DrawTinted draws texture*tint unlit. blend: alpha blending; additive:
// SRCALPHA/ONE. Blended draws do not write depth.
func (s *Scene3D) DrawTinted(m *Mesh, t *Texture, world M4, tint [4]float32, blend, additive bool) {
	if gl.Active() {
		s.DrawTintedGL(m, t, world, tint, blend, additive)
		return
	}
	if t == nil {
		return
	}

	style := vulkanSceneStyle{mode: 3, tint: tint, noDepthWrite: blend}
	style.textures[0] = t
	if blend {
		style.blend = vulkan.MeshAlpha
		if additive {
			style.blend = vulkan.MeshAdditive
		}
	}
	s.queueVulkan(m, world, style)
}

// SetCameraView retains the eye independently of the rounded view translation.
func (s *Scene3D) SetCameraView(eye, target, up V3) {
	s.View = LookAtLH(eye, target, up)
	s.cameraView, s.cameraEye, s.cameraValid = s.View, eye, true
}

func (s *Scene3D) modelView(world M4) M4 {
	mv := world.Mul(s.View)
	if s.cameraValid && s.View == s.cameraView {
		t := cameraRelativeTranslation(world, s.View, s.cameraEye)
		mv[12], mv[13], mv[14] = t[0], t[1], t[2]
	}
	return mv
}

func cameraRelativeTranslation(world, view M4, eye V3) (t V3) {
	// Subtract large positions before rotating, instead of cancelling two
	// separately rounded world-space dot products.
	x := float64(world[12]) - float64(eye[0])
	y := float64(world[13]) - float64(eye[1])
	z := float64(world[14]) - float64(eye[2])
	for j := range t {
		t[j] = float32(x*float64(view[j]) + y*float64(view[4+j]) + z*float64(view[8+j]))
	}
	return t
}

func jitterProjection(p M4, jitter [2]float32) M4 {
	if jitter == [2]float32{} {
		return p
	}
	for row := 0; row < 4; row++ {
		p[row*4] += jitter[0] * p[row*4+3]
		p[row*4+1] += jitter[1] * p[row*4+3]
	}
	return p
}

// VisibilityProjection matches raster jitter while the original Proj remains
// stable for input rays and UI/name anchors. Reflections/shadows stay unjittered.
func (s *Scene3D) VisibilityProjection() M4 {
	if s.CullProjection != (M4{}) {
		return s.CullProjection
	}
	if s.Shadow || s.ClipPlane != [4]float32{} {
		return s.Proj
	}
	return jitterProjection(s.Proj, s.TemporalJitter)
}

// Keep CPU projection/frustum coordinates native; invert only the GPU depth.
func (s *Scene3D) depthProjection(p M4) M4 {
	if !s.Shadow && s.ClipPlane == [4]float32{} {
		p = jitterProjection(p, s.TemporalJitter)
	}
	if s.ReverseDepth && !s.Shadow {
		for i := 0; i < 4; i++ {
			p[i*4+2] = p[i*4+3] - p[i*4+2]
		}
	}
	return p
}

// SetReverseDepth scopes depth state without rebinding the drawing program.
func (s *Scene3D) SetReverseDepth(enabled bool) {
	if gl.Active() {
		s.ReverseDepth = enabled
		s.applyDepthMode()
		return
	}
	if gl.Active() {
		s.ReverseDepth = enabled
		s.applyDepthMode()
		return
	}
	s.ReverseDepth = enabled

	s.vulkanRaster.ReverseZ = enabled && !s.Shadow

}

// DrawModelFaded keeps cutout testing on the source texture and applies
// concealment afterward, matching the character skin alpha.
func (s *Scene3D) DrawModelFaded(m *Mesh, t *Texture, world M4, alphaRef, opacity float32) {
	s.drawModelFaded(m, t, world, alphaRef, opacity, true)
}
func (s *Scene3D) drawModelFaded(m *Mesh, t *Texture, world M4, alphaRef, opacity float32, lit bool) {
	if gl.Active() {
		s.drawModelFadedGL(m, t, world, alphaRef, opacity, lit)
		return
	}
	if s.Shadow || s.meshOccluded(m, world) {
		return
	}

	style := vulkanSceneStyle{
		mode: 9, lit: lit, alphaRef: alphaRef, tint: [4]float32{1, 1, 1, opacity},
		blend: vulkan.MeshAlpha, cullBack: lit,
	}
	style.textures[0] = t
	s.queueVulkan(m, world, style)
}

// DrawClothOverlay draws a decal that follows a cloak: the texture times an
// RGBA tint, alpha blended over the cloth, without writing depth.
func (s *Scene3D) DrawClothOverlay(m *Mesh, t *Texture, world M4, tint [4]float32) {
	if gl.Active() {
		s.DrawClothOverlayGL(m, t, world, tint)
		return
	}
	if s.Shadow || s.meshOccluded(m, world) {
		return
	}

	style := vulkanSceneStyle{mode: 3, blend: vulkan.MeshAlpha, tint: tint, noDepthWrite: true}
	style.textures[0] = t
	s.queueVulkan(m, world, style)
}

// DrawCloth uses a constant diffuse term, like the unlit cloak shoulder pass.
// Cutout, concealment and shadow behavior are shared with ordinary models.
func (s *Scene3D) DrawCloth(m *Mesh, t *Texture, world M4, alphaRef, opacity float32) {
	if opacity < 1 {
		s.drawModelFaded(m, t, world, alphaRef, opacity, false)
	} else {
		s.drawModel(m, t, world, alphaRef, false, false)
	}
}
