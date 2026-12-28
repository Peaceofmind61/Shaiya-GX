layout(set = 0, binding = 8, std140) uniform SceneUniforms {
    mat4 model;
    mat4 modelViewProjection;
    mat4 modelView;
    vec4 plane;
    vec4 lightAmbient;
    vec4 fog;
    vec4 fogTileAlpha;
    vec4 color;
    vec4 uvTimeFade;
    uvec4 materialFlags;
    ivec4 waterFlags;
    vec4 reflectionViewport;
    mat4 projector;
    mat4 sunMatrix;
    vec4 sunParams; // x: capturing depth, y: shadow strength, z: bias, w: realistic water or rich terrain
    vec4 dayLight; // Better Skies: rgb light on the scenery, w: on
    vec4 dayLift;  // rgb ambient fill, w: aurora colour phase
    vec4 pushers[8]; // what bends the grass: xyz feet, w strength
    vec4 wind; // x strength (zero is calm), y clock, zw direction
    vec4 rain; // x amount of rain on the water, y clock
} gx;

#ifdef GX_INSTANCED
layout(location=4) in mat4 instanceWorld;
layout(location=8) in mat4 instanceWorldView;
layout(location=12) in mat4 instanceWorldViewProjection;
#define world instanceWorld
#define worldViewProj instanceWorldViewProjection
#define worldView instanceWorldView
#else
#define world gx.model
#define worldViewProj gx.modelViewProjection
#define worldView gx.modelView
#endif
#define clipPlane gx.plane
#define lightDir gx.lightAmbient.xyz
#define ambient gx.lightAmbient.w
#define fogColor gx.fog.xyz
#define fogRange gx.fogTileAlpha.xy
#define tileSize gx.fogTileAlpha.z
#define alphaRef gx.fogTileAlpha.w
#define tint gx.color
#define uvOffset gx.uvTimeFade.xy
#define waterTime gx.uvTimeFade.z
#define corpseFade gx.uvTimeFade.w
#define mode int(gx.materialFlags.x)
#define lit int(gx.materialFlags.y)
#define hasTerrainLight int(gx.materialFlags.z)
#define terrainLayerBit gx.materialFlags.w
#define hasWaterReflection gx.waterFlags.x
#define hasWaterNormals gx.waterFlags.y
#define waterBelow gx.waterFlags.z
#define waterViewport gx.reflectionViewport

// The scenery under the chosen time of day.
vec3 daylight(vec3 c) {
 return gx.dayLight.w > 0.0 ? c*gx.dayLight.rgb + gx.dayLift.rgb*(1.0 - clamp(c, 0.0, 1.0)) : c;
}
