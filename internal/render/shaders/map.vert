#version 450 core
#include "scene_uniforms.glsl"

layout(location=0) in vec3 pos;
layout(location=1) in vec3 nrm;
layout(location=2) in vec2 uv;
#ifdef GX_MAP_BATCH
layout(location=3) in float mapAlpha;
#else
layout(location=3) in vec2 uv2;
#endif
layout(location=0) out vec2 vUV;
layout(location=1) out vec2 vUV2;
layout(location=2) out float vDepth;
layout(location=3) out float vDiffuse;
#ifdef GX_FRAGMENT_CLIP
layout(location=4) out float vClipDistance;
#endif
#ifdef GX_MAP_BATCH
layout(location=16) in uint mapTextureIndex;
layout(location=5) flat out uint vMapTexture;
layout(location=6) flat out float vMapAlpha;
#endif

float lightDot(vec3 a, vec3 b) {
    return fma(a.z, b.z, fma(a.y, b.y, a.x * b.x));
}

vec3 normalized(vec3 v) {
    // Keep the rounding of the reference normal length before lighting.
    precise float magnitude = (v.x * v.x + v.y * v.y) + v.z * v.z;
    return v * inversesqrt(magnitude);
}

// Preserve the reference map shader's separate lighting and varyings.
layout(location=7) out vec4 vSun;
void main() {
    vec4 local = vec4(pos, 1);
    gl_Position = worldViewProj * local;
    vSun = gx.sunMatrix * (world * local);
#ifdef GX_FRAGMENT_CLIP
    vClipDistance = dot(world * local, clipPlane);
#else
    gl_ClipDistance[0] = dot(world * local, clipPlane);
#endif
    vDepth = (worldView * local).z;
    vDiffuse = clamp(ambient + max(0.0, lightDot(normalized((world * vec4(nrm, 0)).xyz), -normalized(lightDir))), 0.0, 1.0);
    vUV = uv;
#ifdef GX_MAP_BATCH
    vUV2 = vec2(0.0);
    vMapTexture = mapTextureIndex;
    vMapAlpha = mapAlpha >= 3.0 ? mapAlpha - 4.0 : mapAlpha;
#else
    vUV2 = uv2;
#endif
}
