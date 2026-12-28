package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"unsafe"
)

// SkinVertex is the GPU layout of a skinned vertex. Legacy meshes use two
// influences, with the third weight set to zero.
type SkinVertex struct {
	Pos, Normal                       V3
	UV                                [2]float32
	Weight, SecondWeight, ThirdWeight float32
	Bone0, Bone1, Bone2               uint8
}

func (v SkinVertex) Influences() (bones [3]int, weights [3]float32) {
	return [3]int{int(v.Bone0), int(v.Bone1), int(v.Bone2)},
		[3]float32{v.Weight, v.SecondWeight, v.ThirdWeight}
}

// StealthOpacity gives concealment its subtle fade while preserving original colors.
// Native texture factor replaces the authored texture alpha; multiplying
// that alpha made otherwise opaque clothing disappear.
const StealthOpacity float32 = .65

// GhostOpacity is the spirit of a dead player: Game.exe 0x414fb0 draws state-2
// characters with texture factor 0x64FFFFFF, an alpha of 100/255.
const GhostOpacity float32 = 100.0 / 255

const MaxBones = 256 // EP5 bone indices occupy one byte.
const skinVertexStride = int(unsafe.Sizeof(SkinVertex{}))

// SkinMesh is a skinned triangle list.
type SkinMesh struct {
	vulkan      *vulkan.Mesh
	Count       int32
	vertexCount int

	// OpenGL 3.3 state.
	alternate interface{ Close() }
	vao       uint32
	vbo       uint32
	ebo       uint32
	indexType uint32
	bytes     uint64
}

func (m *SkinMesh) Delete() {
	if gl.Active() {
		m.DeleteGL()
		return
	}
	if m == nil {
		return
	}
	if m.vulkan != nil {
		m.vulkan.Close()
	}
	*m = SkinMesh{}
}

// Skinner draws skinned meshes with the shared fragment stage.
type Skinner struct {
	nativeAmbient, nativeFade            float32
	nativePalette                        int
	uniformWorld, uniformView, uniformVP M4
	camera                               *Scene3D
	view, projection                     M4
	opacity                              float32

	// OpenGL 3.3 state.

	native             bool
	palette            uint32
	prog               uint32
	uBoneCount         int32
	uWorld             int32
	uViewProj          int32
	uView              int32
	uLight             int32
	uAmb               int32
	uMode              int32
	uRef               int32
	uFogColor          int32
	uFogRange          int32
	uClipPlane         int32
	uOpacity           int32
	uCorpseFade        int32
	day                dayUniforms
	uCrowdBase         int32
	crowdAtlas         vertexTexels
	crowdBuffers       [2]uint32
	crowdBytes         [2]uint64
	indirect           *Skinner
	boundCrowdTextures bool
	uCrowdDrawOffset   int32
}

// CrowdInstancing reports whether this program can read batched poses.
func (k *Skinner) CrowdInstancing() bool { return !gl.Active() || k.uCrowdBase >= 0 }

// Begin binds the program with the scene's camera, light and fog.
func (k *Skinner) Begin(s *Scene3D, ambient float32) {
	if gl.Active() {
		k.BeginGL(s, ambient)
		return
	}

	k.camera = s
	k.view, k.projection = s.View, s.depthProjection(s.Proj)
	k.nativeAmbient, k.opacity, k.nativeFade, k.nativePalette = ambient, 1, 0, 0
}

// SetPose uploads the per-bone skin matrices (B*F, row-vector).
func (k *Skinner) SetPose(world M4, bones []M4) {
	k.SetWorld(world)
	k.SetPalette(bones)
}

// SetWorld sets the transforms shared by all parts of an actor.
func (k *Skinner) SetWorld(world M4) {
	if gl.Active() {
		k.SetWorldGL(world)
		return
	}
	mv := k.camera.modelView(world)
	mvp := mv.Mul(k.projection)
	k.uniformWorld, k.uniformView, k.uniformVP = world, mv, mvp
}

// SetPalette selects the inverse-bind palette for subsequent parts.
func (k *Skinner) SetPalette(bones []M4) {
	if gl.Active() {
		k.SetPaletteGL(bones)
		return
	}
	n := min(len(bones), MaxBones)

	k.nativePalette = k.camera.vulkanFrame.AddSkinPalette(skinPaletteMatrices(bones[:n]))
}

func (k *Skinner) Delete() {
	if gl.Active() {
		k.DeleteGL()
		return
	}
}

func (k *Skinner) Draw(m *SkinMesh, t *Texture, alphaRef float32) {
	k.draw(m, t, alphaRef, false)
}

// DrawTwoSided preserves D3DCULL_NONE for thin character surfaces.
func (k *Skinner) DrawTwoSided(m *SkinMesh, t *Texture, alphaRef float32) {
	k.draw(m, t, alphaRef, true)
}

func (k *Skinner) draw(m *SkinMesh, t *Texture, alphaRef float32, twoSided bool) {
	if gl.Active() {
		k.drawGL(m, t, alphaRef, twoSided)
		return
	}
	if m.Count == 0 {
		return
	}

	k.drawVulkan(m, t, alphaRef, twoSided)
}

// SetAmbient selects a part's native lighting. Cloak shoulders disable D3D
// lighting and therefore use their texture at full brightness.
func (k *Skinner) SetAmbient(ambient float32) {
	if gl.Active() {
		k.SetAmbientGL(ambient)
		return
	}

	k.nativeAmbient = ambient
}

// SetOpacity applies a scoped ghost alpha; Begin restores opaque drawing.
func (k *Skinner) SetOpacity(alpha float32) {
	if gl.Active() {
		k.SetOpacityGL(alpha)
		return
	}
	k.opacity = alpha
}

// SetCorpseFade keeps depth writes and opaque drawing, with no blending pass.
func (k *Skinner) SetCorpseFade(fade float32) {
	if gl.Active() {
		k.SetCorpseFadeGL(fade)
		return
	}
	fade = min(1, max(0, fade))

	k.nativeFade = fade
}
