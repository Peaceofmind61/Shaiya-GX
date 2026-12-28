package glshaders

import (
	_ "embed"
	"strings"
)

//go:embed scene.vert
var sceneVertex string

//go:embed scene.frag
var sceneFragment string

//go:embed skin.vert
var skinVertex string

//go:embed scene_uniforms.glsl
var sceneUniforms string

//go:embed rich_terrain.glsl
var richTerrain string

// RichTerrain is the shared Rich Terrain code for GLSL 3.30, which cannot ask
// a texture how many levels it has: they follow from its size.
var RichTerrain = strings.Replace(richTerrain, "float levels = float(textureQueryLevels(tex));",
	"ivec2 span = textureSize(tex, 0); float levels = floor(log2(float(max(span.x, span.y)))) + 1.0;", 1)

//go:embed terrain_layer_blocks.glsl
var TerrainLayerBlocks string

// OpenGL consumes a single source string. GLSLC handles these includes directly.
var sceneIncludes = strings.NewReplacer(
	`#include "scene_uniforms.glsl"`, sceneUniforms,
	`#include "terrain_layer_blocks.glsl"`, TerrainLayerBlocks,
)

var (
	SceneVertex   = sceneIncludes.Replace(sceneVertex)
	SceneFragment = sceneIncludes.Replace(sceneFragment)
	SkinVertex    = sceneIncludes.Replace(skinVertex)
)
