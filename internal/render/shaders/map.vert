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

#ifdef GX_MAP_BATCH
// Grass parts around whoever walks through it: the higher above its root a
// point stands, the further it gives way. Returns the move in model space.
vec3 grassBend(vec4 local) {
    vec3 at = (world * local).xyz;
    vec3 root = world[3].xyz;
    float height = clamp((at.y - root.y) / 1.1, 0.0, 1.0);
    if (height <= 0.0) return vec3(0.0);
    vec3 move = vec3(0.0);
    for (int i = 0; i < 8; i++) {
        vec4 p = gx.pushers[i];
        if (p.w <= 0.0 || abs(p.y - root.y) > 3.0) continue;
        vec2 away = at.xz - p.xz;
        float far_ = length(away);
        float push = (1.0 - smoothstep(0.35, 1.7, far_)) * p.w;
        if (push <= 0.0) continue;
        move.xz += away / max(far_, 0.05) * push * 0.85;
        move.y -= push * 0.45;
    }
    float reach = length(move.xz);
    if (reach > 1.0) move.xz /= reach;
    move.y = max(move.y, -0.6);
    mat3 basis = mat3(world);
    return (transpose(basis) * (move * height)) / max(dot(basis[0], basis[0]), 1e-4);
}
#endif

// Wind: the crowns of trees, other cut-out foliage and the grass lean with a
// slow gust. Opaque walls and ground keep still; buildings barely reach the
// height where it starts.
vec3 windBend(vec4 local, float alpha) {
    if (gx.wind.x <= 0.0) return vec3(0.0);
    vec3 at = (world * local).xyz;
    vec3 root = world[3].xyz;
    float up = at.y - root.y;
    float amount;
    if (alpha < -1.5) amount = clamp(up / 1.1, 0.0, 1.0) * 0.06;      // grass
    else if (alpha >= 3.0) amount = smoothstep(0.5, 6.0, up) * 0.12; // foliage
    else return vec3(0.0);
    if (amount <= 0.0) return vec3(0.0);
    float t = gx.wind.y;
    float phase = dot(root.xz, vec2(0.37, 0.21));
    float gust = 0.55 + 0.45 * (sin(t * 1.1 + phase) * 0.6 + sin(t * 2.3 + phase * 1.7 + at.y * 0.35) * 0.4);
    float flutter = sin(t * 5.0 + dot(at, vec3(1.3, 2.1, 1.7))) * 0.12 * (alpha >= 0.0 ? 1.0 : 0.6);
    vec2 away = gx.wind.zw * (gust + flutter) * amount * gx.wind.x;
    vec3 move = vec3(away.x, -length(away) * 0.15, away.y);
    mat3 basis = mat3(world);
    return (transpose(basis) * move) / max(dot(basis[0], basis[0]), 1e-4);
}

// Preserve the reference map shader's separate lighting and varyings.
layout(location=7) out vec4 vSun;
void main() {
    vec4 local = vec4(pos, 1);
#ifdef GX_MAP_BATCH
    if (mapAlpha < -1.5) local.xyz += grassBend(local); // marked as grass
    local.xyz += windBend(local, mapAlpha);
#endif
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
