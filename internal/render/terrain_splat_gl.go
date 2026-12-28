package render

import (
	"fmt"
	"log"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	shaders "github.com/Spelunkern/Shaiya-GX/internal/render/glshaders"
)

// OpenGL composites the terrain layers in the fragment shader: each pixel is
// rasterised, fogged and written once instead of once per layer, and a layer
// that does not show there is not read, as Vulkan does for its overlays. The
// fallback blends one pass per layer.

// splatLayers is how many layers one pass holds: with their masks, the
// lightmap and the layer bits they fit the 16 texture units OpenGL 3.3
// guarantees. Maps with more blend the rest on top.
const splatLayers = 7

const (
	splatMaskUnit  = splatLayers // the base layer has no mask
	splatLightUnit = 2*splatLayers - 1
)

type terrainSplatProgram struct {
	id                             uint32
	worldViewProj, worldView, clip int32
	fogColor, fogRange, lit        int32
	sizes, bits                    int32
	day                            dayUniforms
	rich                           int32
}

const terrainSplatVS = `#version 330 core
layout(location=0) in vec3 pos;
layout(location=2) in vec2 uv;
layout(location=3) in vec2 uv2;
uniform mat4 worldViewProj;
uniform mat4 worldView;
uniform vec4 clipPlane;
out vec2 vUV, vUV2;
out float vDepth;
void main() {
 vec4 p = vec4(pos, 1);
 gl_Position = worldViewProj * p;
 gl_ClipDistance[0] = dot(p, clipPlane);
 vDepth = (worldView * p).z;
 vUV = uv;
 vUV2 = uv2;
}`

// terrainSplatFS unrolls the layers: GLSL 3.30 only indexes sampler arrays
// with constants. The gradients are taken outside the branches, so skipping a
// read keeps the mip level.
func terrainSplatFS(count int) string {
	var b strings.Builder
	b.WriteString("#version 330 core\n")
	fmt.Fprintf(&b, "uniform sampler2D tiles[%d];\nuniform sampler2D masks[%d];\n", count, count-1)
	fmt.Fprintf(&b, "uniform float sizes[%d];\nuniform uint bits[%d];\n", count, count)
	b.WriteString(`uniform sampler2D lightmap;
uniform vec3 fogColor;
uniform vec2 fogRange;
uniform int lit;
uniform vec4 dayLight; // Better Skies
uniform vec4 dayLift;
uniform int rich; // Rich Terrain
in vec2 vUV, vUV2;
in float vDepth;
out vec4 frag;
`)
	b.WriteString(strings.Replace(shaders.TerrainLayerBlocks, "layout(binding=15) ", "", 1))
	b.WriteString(shaders.RichTerrain)
	b.WriteString(`
void main() {
 vec3 c = texture(tiles[0], vUV2 / sizes[0], rich != 0 ? -0.7 : 0.0).rgb;
 if (rich != 0) c = richShade(tiles[0], vUV2 / sizes[0], c, 1.0, vDepth).rgb;
 vec2 dx = dFdx(vUV2), dy = dFdy(vUV2);
 float a;
`)
	for i := 1; i < count; i++ {
		fmt.Fprintf(&b, ` a = texture(masks[%[2]d], vUV).a;
 if (a > 7.5/255.0 && terrainLayerEnabled(vUV2, bits[%[1]d]))
 {
  float sharp = rich != 0 ? 0.616 : 1.0; // Rich Terrain reads a little sharper (bias -0.7)
  vec3 t = textureGrad(tiles[%[1]d], vUV2 / sizes[%[1]d], sharp * dx / sizes[%[1]d], sharp * dy / sizes[%[1]d]).rgb;
  if (rich != 0) { vec4 r = richShade(tiles[%[1]d], vUV2 / sizes[%[1]d], t, a, vDepth); t = r.rgb; a = r.a; }
  c = mix(c, t, a);
 }
`, i, i-1)
	}
	b.WriteString(` if (lit != 0) c *= texture(lightmap, vUV).rgb;
 if (dayLight.w > 0.0) c = c*dayLight.rgb + dayLift.rgb*(1.0 - clamp(c, 0.0, 1.0));
 if (fogRange.y > fogRange.x)
  c = mix(fogColor, c, clamp((fogRange.y - vDepth) / (fogRange.y - fogRange.x), 0.0, 1.0));
 frag = vec4(c, 1);
}`)
	return b.String()
}

// splatProgram builds the program for a layer count once; a zero id means it
// failed and the layers are blended instead.
func (s *Scene3D) splatProgram(count int) *terrainSplatProgram {
	if p := s.terrainSplats[count]; p != nil {
		return p
	}
	p := &terrainSplatProgram{}
	s.terrainSplats[count] = p
	vs, err := compile("terrain splat", "vertex", gl.VERTEX_SHADER, terrainSplatVS)
	if err != nil {
		log.Printf("terrain splat shader: %v", err)
		return p
	}
	defer gl.DeleteShader(vs)
	fs, err := compile("terrain splat", "fragment", gl.FRAGMENT_SHADER, terrainSplatFS(count))
	if err != nil {
		log.Printf("terrain splat shader: %v", err)
		return p
	}
	defer gl.DeleteShader(fs)
	id, err := link("terrain splat", vs, fs)
	if err != nil {
		log.Printf("terrain splat shader: %v", err)
		return p
	}
	location := func(name string) int32 { return gl.GetUniformLocation(id, gl.Str(name+"\x00")) }
	p.id = id
	p.worldViewProj, p.worldView, p.clip = location("worldViewProj"), location("worldView"), location("clipPlane")
	p.fogColor, p.fogRange, p.lit = location("fogColor"), location("fogRange"), location("lit")
	p.sizes, p.bits = location("sizes"), location("bits")
	p.day = dayLocations(id)
	p.rich = location("rich")
	gl.UseProgram(id)
	for i := range count {
		gl.Uniform1i(location(fmt.Sprintf("tiles[%d]", i)), int32(i))
		if i > 0 {
			gl.Uniform1i(location(fmt.Sprintf("masks[%d]", i-1)), int32(splatMaskUnit+i-1))
		}
	}
	gl.Uniform1i(location("lightmap"), splatLightUnit)
	gl.Uniform1i(location("terrainLayerBlocks"), terrainLayerBlocksUnit)
	gl.UseProgram(s.prog)
	return p
}

// drawTerrainSplatsGL draws the base and as many overlays as one pass holds,
// and returns how many layers it drew; zero leaves them all to the caller.
func (s *Scene3D) drawTerrainSplatsGL(m *Mesh, layers []TerrainSplat, light, layerBlocks *Texture, ranges int) int {
	count := min(len(layers), splatLayers)
	if count < 2 || s.Shadow {
		return 0
	}
	p := s.splatProgram(count)
	if p.id == 0 {
		return 0
	}
	gl.UseProgram(p.id)
	mv := s.modelView(Identity())
	mvp := mv.Mul(s.projection)
	gl.UniformMatrix4fv(p.worldViewProj, 1, false, &mvp[0])
	gl.UniformMatrix4fv(p.worldView, 1, false, &mv[0])
	gl.Uniform4fv(p.clip, 1, &s.ClipPlane[0])
	gl.Uniform3fv(p.fogColor, 1, &s.FogColor[0])
	gl.Uniform2f(p.fogRange, s.FogStart, s.FogEnd)
	p.day.set(s)
	gl.Uniform1i(p.rich, b2i(s.RichTerrain))
	var sizes [splatLayers]float32
	var bits [splatLayers]uint32
	if layerBlocks != nil {
		gl.BindTextureUnit(terrainLayerBlocksUnit, layerBlocks.ID)
	}
	for i, layer := range layers[:count] {
		sizes[i] = layer.TileSize
		gl.BindTextureUnit(uint32(i), layer.Tile.ID)
		if i == 0 {
			continue // the base covers everything
		}
		gl.BindTextureUnit(uint32(splatMaskUnit+i-1), layer.Mask.ID)
		if layerBlocks != nil {
			bits[i] = layer.LayerBit
		}
	}
	lit := int32(0)
	if light != nil {
		gl.BindTextureUnit(splatLightUnit, light.ID)
		lit = 1
	}
	gl.Uniform1i(p.lit, lit)
	gl.Uniform1fv(p.sizes, int32(count), &sizes[0])
	gl.Uniform1uiv(p.bits, int32(count), &bits[0])
	s.blend(false)
	if ranges == 0 {
		m.Draw()
	} else {
		s.drawPreparedTerrain(m, ranges)
	}
	gl.UseProgram(s.prog)
	return count
}

func (s *Scene3D) deleteTerrainSplats() {
	for i, p := range s.terrainSplats {
		if p != nil && p.id != 0 {
			gl.DeleteProgram(p.id)
		}
		s.terrainSplats[i] = nil
	}
}
