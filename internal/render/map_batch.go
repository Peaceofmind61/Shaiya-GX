package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"slices"
)

// Packed geometry budgets of one map batch.
const (
	mapMaxVertices = 128 << 20
	mapMaxIndices  = 64 << 20
)

// MapBatch retains immutable geometry and placements for one map. Each camera
// uploads only its ordered draw commands, materials and placement IDs.
type MapBatch struct {
	Transforms []M4

	draws            []mapDraw
	visible          []uint32
	fallback         []M4
	vulkanGeometry   vulkan.MapGeometry
	vulkanStream     *vulkan.StreamedMapGeometry
	vulkanDraws      []vulkan.MapBatchDraw
	vulkanPlacements []vulkan.MeshInstance
	vulkanPoseReady  []bool

	// OpenGL 3.3 state.

	packed              packedMap
	packedEquipment     bool
	vao                 uint32
	boundVertexCapacity int
	boundIndexCapacity  int
	maxVertices         int
	maxIndices          int
	vertices            packedMeshBuffer
	indices             packedMeshBuffer
	meshes              map[*Mesh]skinLocation
	placements          effectUpload
	matrices            effectUpload
	references          effectUpload
	commands            effectUpload
	materials           effectUpload
	uploaded            bool
	serialDraws         []mapDraw
	drawCommands        []indexedDrawCommand
	drawMaterials       [][5]uint32
	runs                []mapDrawRun
}

type mapDraw struct {
	mesh          *Mesh
	tex, lightmap *Texture
	first, count  int
	alpha         float32
	unlit         bool
}

func (b *MapBatch) Placements(ids []uint32) int {
	first := len(b.visible)
	b.visible = append(b.visible, ids...)
	return first
}

func (b *MapBatch) Add(mesh *Mesh, tex, lightmap *Texture, alpha float32, first, count int) {
	b.add(mesh, tex, lightmap, alpha, false, first, count)
}

// AddTranslucent queues a blended world-model draw (alpha test disabled,
// two-sided) for DrawTranslucent while preserving exact submission order.
func (b *MapBatch) AddTranslucent(mesh *Mesh, tex *Texture, lit bool, first, count int) {
	b.add(mesh, tex, nil, -1, !lit, first, count)
}

// grassAlpha marks, for the map shader, a blended draw that bends out of the
// way of walkers. No texel is ever that transparent.
const grassAlpha = -2

// WindFoliageMark added to a packed draw's alpha reference tells the map shader
// the model is a tree whose crown may sway; the shader removes it again.
const WindFoliageMark = 4

// unmarkedAlpha removes the sway mark for paths whose shader does not read it.
func unmarkedAlpha(a float32) float32 {
	if a >= 3 {
		return a - WindFoliageMark
	}
	return a
}

// AddGrass is AddTranslucent for grass.
func (b *MapBatch) AddGrass(mesh *Mesh, tex *Texture, lit bool, first, count int) {
	b.add(mesh, tex, nil, grassAlpha, !lit, first, count)
}

func (b *MapBatch) add(mesh *Mesh, tex, lightmap *Texture, alpha float32, unlit bool, first, count int) {
	if mesh == nil || mesh.Count == 0 || count <= 0 {
		return
	}
	if n := len(b.draws); n > 0 {
		last := &b.draws[n-1]
		if last.mesh == mesh && last.tex == tex && last.lightmap == lightmap &&
			last.alpha == alpha && last.unlit == unlit && last.first+last.count == first {
			last.count += count
			return
		}
	}
	b.draws = append(b.draws, mapDraw{mesh, tex, lightmap, first, count, alpha, unlit})
}

func (b *MapBatch) Draw(s *Scene3D) {
	if gl.Active() {
		b.DrawGL(s)
		return
	}
	if len(b.draws) == 0 {
		b.visible = b.visible[:0]
		return
	}
	mapMaterial := s.vulkanRaster.MapMaterial
	s.vulkanRaster.MapMaterial = !s.Silhouette()
	defer func() { s.vulkanRaster.MapMaterial = mapMaterial }()
	if !s.Silhouette() && len(b.draws) >= 4 && s.vulkanFrame.Device().MapBatchLimit() > 0 {
		b.drawVulkan(s, false)
	} else {
		b.drawSerial(s, b.draws)
	}
	clear(b.draws)
	b.draws, b.visible = b.draws[:0], b.visible[:0]
}

// DrawTranslucent renders queued translucent world models in exact submission
// order with source-alpha blending, read-only depth testing and two-sided faces,
// matching BeginTranslucentWorldModels / DrawTranslucentWorldModel.
func (b *MapBatch) DrawTranslucent(s *Scene3D) {
	if gl.Active() {
		b.DrawTranslucentGL(s)
		return
	}
	if len(b.draws) == 0 || s.Shadow {
		clear(b.draws)
		b.draws, b.visible = b.draws[:0], b.visible[:0]
		return
	}
	mapMaterial := s.vulkanRaster.MapMaterial
	s.BeginTranslucentWorldModels()
	s.vulkanRaster.MapMaterial = true
	defer func() { s.vulkanRaster.MapMaterial = mapMaterial }()
	// Grass bends only in the batched shader, so a lone patch takes it too.
	grass := slices.ContainsFunc(b.draws, func(d mapDraw) bool { return d.alpha == grassAlpha })
	if (len(b.draws) >= 2 || grass) && s.vulkanFrame.Device().MapBatchLimit() > 0 {
		b.drawVulkan(s, true)
	} else {
		for _, d := range b.draws {
			b.drawSerialTranslucentOne(s, d)
		}
	}
	s.EndTranslucentWorldModels()
	clear(b.draws)
	b.draws, b.visible = b.draws[:0], b.visible[:0]
}

func (b *MapBatch) drawSerialTranslucentOne(s *Scene3D, d mapDraw) {
	b.fallback = b.fallback[:0]
	for _, id := range b.visible[d.first : d.first+d.count] {
		b.fallback = append(b.fallback, b.Transforms[id])
	}
	s.DrawTranslucentWorldModel(d.mesh, d.tex, b.fallback, !d.unlit)
}

func (b *MapBatch) drawSerial(s *Scene3D, draws []mapDraw) {
	for _, d := range draws {
		if d.lightmap != nil {
			s.drawLightmapped(d.mesh, d.tex, d.lightmap, true)
		} else if d.count == 1 {
			s.DrawVisibleWorldModel(d.mesh, d.tex, b.Transforms[b.visible[d.first]], unmarkedAlpha(d.alpha))
		} else {
			b.fallback = b.fallback[:0]
			for _, id := range b.visible[d.first : d.first+d.count] {
				b.fallback = append(b.fallback, b.Transforms[id])
			}
			s.SetInstances(b.fallback)
			s.DrawWorldInstanced(d.mesh, d.tex, unmarkedAlpha(d.alpha))
		}
	}
}

// Trim reclaims dead meshes on residency changes.
func (b *MapBatch) Trim() {
	if gl.Active() {
		b.TrimGL()
		return
	}
	if b.vulkanStream != nil {
		b.vulkanStream.Trim()
	} else {
		b.vulkanGeometry.Trim()
	}
}

func (b *MapBatch) Delete() {
	if gl.Active() {
		b.DeleteGL()
		return
	}
	b.vulkanGeometry.Close()
	if b.vulkanStream != nil {
		b.vulkanStream.Close()
	}
	*b = MapBatch{}
}
