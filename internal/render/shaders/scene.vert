#version 450 core
#include "scene_uniforms.glsl"
#define VARYING(slot) layout(location = slot)
#ifdef GX_CLOTH_INSTANCED
layout(location=0) in uint cloakPositionOffset;
#else
layout(location=0) in vec3 pos;
#endif
#ifdef GX_CLOTH_BATCH
layout(location=1) in uint instanceTexture;
const vec3 nrm = vec3(0.0, 1.0, 0.0);
#elif defined(GX_EFFECT_PACKED_KEYS)
layout(location=1) in vec4 instancePose;
const vec3 nrm = vec3(0.0, 1.0, 0.0);
#else
layout(location=1) in vec3 nrm;
#endif
layout(location=2) in vec2 uv;
layout(location=3) in vec2 uv2;
VARYING(0) out vec2 vUV;
VARYING(1) out vec2 vUV2;
VARYING(2) out float vDiffuse;
VARYING(3) out float vDepth;
VARYING(4) out vec4 vEffectColor;
VARYING(5) out vec4 vProjection;
#ifdef GX_FRAGMENT_CLIP
VARYING(6) out float vClipDistance;
#endif
#ifdef GX_INSTANCE_COLOR
layout(location=16) in vec4 instanceColor;
layout(location=7) flat out vec4 vInstanceColor;
#endif
#if defined(GX_EFFECT_KEYS) || defined(GX_EFFECT_PACKED_KEYS)
struct EffectKey { vec4 position; vec4 uv; };
#ifdef GX_EFFECT_PACKED_KEYS
layout(set=2,binding=0,std430) readonly buffer EffectKeyframes { EffectKey effectKeys[]; };
#else
layout(set=1,binding=0,std430) readonly buffer EffectKeyframes { EffectKey effectKeys[]; };
layout(location=17) in vec4 instancePose;
#endif
#endif
#ifdef GX_CLOTH_INSTANCED
layout(set=0,binding=10,std430) readonly buffer CloakPositions { vec4 cloakPositions[]; };
#endif
#ifdef GX_EFFECT_BATCH
layout(location=17) in uint instanceTexture;
#endif
#ifdef GX_EQUIPMENT_BATCH
layout(location=16) in uint instanceTexture;
layout(location=7) flat out float vEquipmentAlpha;
#endif
#if defined(GX_EFFECT_BATCH) || defined(GX_CLOTH_BATCH) || defined(GX_EQUIPMENT_BATCH)
layout(location=8) flat out uint vEffectTexture;
#endif
layout(location=9) out vec4 vSun;
void main() {
#ifdef GX_EQUIPMENT_BATCH
 vEffectTexture = instanceTexture & 15u;
 vEquipmentAlpha = (instanceTexture & 16u) != 0u ? 0.5 : -1.0;
#elif defined(GX_EFFECT_BATCH) || defined(GX_CLOTH_BATCH)
 vEffectTexture = instanceTexture;
#endif
	#ifdef GX_CLOTH_INSTANCED
	vec4 local = vec4(cloakPositions[cloakPositionOffset + uint(gl_VertexIndex)].xyz, 1.0);
#else
	vec4 local = vec4(pos, 1.0);
#endif
	vUV = uv; vUV2 = uv2;
	#if defined(GX_EFFECT_KEYS) || defined(GX_EFFECT_PACKED_KEYS)
	#ifdef GX_EFFECT_PACKED_KEYS
	if (instancePose.w != 0.0) {
	#endif
	EffectKey keyA = effectKeys[int(instancePose.x) + gl_VertexIndex];
	EffectKey keyB = effectKeys[int(instancePose.y) + gl_VertexIndex];
	precise vec3 position = keyA.position.xyz + (keyB.position.xyz - keyA.position.xyz) * instancePose.z;
	precise vec2 texCoord = keyA.uv.xy + (keyB.uv.xy - keyA.uv.xy) * instancePose.z;
	local = vec4(position, 1.0);
	vUV = texCoord;
	#ifdef GX_EFFECT_PACKED_KEYS
	}
	#endif
	#endif
	mat4 wm = world;
	mat4 mv = worldView;
	mat4 mvp = worldViewProj;
	vEffectColor = vec4(1.0);
	gl_Position = mvp * local;
	vProjection = gx.projector * local;
	if (mode == 13) vEffectColor = vec4(nrm, uv.x);
	if (mode == 14) vEffectColor = vec4(local.xyz, 1.0);
	// Water: the way to the eye, recovered from the rigid view matrix.
	if (mode == 6) vEffectColor = vec4(-(transpose(mat3(mv)) * mv[3].xyz) - (wm * local).xyz, 1.0);
#ifdef GX_INSTANCE_COLOR
	vInstanceColor = instanceColor;
#endif
#ifdef GX_FRAGMENT_CLIP
	vClipDistance = dot(wm * local, clipPlane);
#else
	gl_ClipDistance[0] = dot(wm * local, clipPlane);
#endif
	vDepth = (mv * local).z;
	vSun = gx.sunMatrix * (wm * local);
	vec3 n = (wm * vec4(nrm, 0.0)).xyz;
	n *= inversesqrt(max(dot(n, n), 1e-12));
	vDiffuse = (lit & 1) != 0 ? clamp(ambient + max(0.0, dot(n, -normalize(lightDir))), 0.0, 1.0) : 1.0;
}
