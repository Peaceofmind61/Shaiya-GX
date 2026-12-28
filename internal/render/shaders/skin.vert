#version 450 core
#include "scene_uniforms.glsl"
#define VARYING(slot) layout(location = slot)
#define boneCount gx.waterFlags.w
#define actorOpacity gx.color.a
layout(location=0) in vec3 pos;
layout(location=1) in vec3 nrm;
layout(location=2) in vec2 uv;
layout(location=3) in vec3 weights;
layout(location=4) in uvec3 boneIndices;
#if defined(GX_SKIN_CROWD)
struct CrowdInstance { mat4 model; mat4 modelView; mat4 modelViewProj; ivec4 palette; };
#endif
#ifdef GX_SKIN_CROWD
layout(set=1, binding=0, std430) readonly buffer CrowdInstances { CrowdInstance instances[]; };
layout(set=1, binding=1, std430) readonly buffer CrowdPalettes { mat4 crowdBones[]; };
#else
layout(set=0, binding=9, std140) uniform BonePalette { mat4 bones[256]; };
#endif
#ifdef GX_SKIN_CROWD
mat4 skinBone(int i, int base) { return crowdBones[base+i]; }
#else
mat4 skinBone(int i, int base) { return bones[i]; }
#endif
VARYING(0) out vec2 vUV;
VARYING(1) out vec2 vUV2;
VARYING(2) out float vDiffuse;
VARYING(3) out float vDepth;
VARYING(4) out vec4 vEffectColor;
VARYING(5) out vec4 vProjection;
#ifdef GX_FRAGMENT_CLIP
VARYING(6) out float vClipDistance;
#endif
// Keep skinned clip coordinates on the reference renderer's arithmetic path.
precise gl_Position;
#ifdef GX_SKIN_BATCH
layout(location=7) flat out int vSkinSlot;
layout(location=8) flat out float vSkinAlphaRef;
#endif
layout(location=9) out vec4 vSun;
void main() {
	vec4 p = vec4(pos, 1.0);
	vec3 n = nrm;
	float materialAmbient = ambient;
	#ifdef GX_SKIN_CROWD
	CrowdInstance instance = instances[gl_InstanceIndex];
	int count = instance.palette.y;
	int base = instance.palette.x;
	float instanceFade = intBitsToFloat(instance.palette.z);
	mat4 model = instance.model, mv = instance.modelView, mvp = instance.modelViewProj;
	#ifdef GX_SKIN_BATCH
	vSkinSlot = instance.palette.w & 15;
	int column = vSkinSlot / 4, row = vSkinSlot % 4;
	vSkinAlphaRef = gx.projector[column][row];
	materialAmbient = (instance.palette.w & 16) != 0 ? 1.0 : ambient;
	#endif
	#else
	int count = boneCount;
	int base = 0;
	float instanceFade = 0.0;
	mat4 model = world, mv = worldView, mvp = worldViewProj;
	#endif
	vEffectColor = vec4(instanceFade, materialAmbient, 1.0, actorOpacity);
	if (count > 0) {
		p = vec4(0.0); n = vec3(0.0);
		for (int i = 0; i < 3; i++) {
			float weight = weights[i];
			if (weight > 0.0) {
				mat4 bone = skinBone(clamp(int(boneIndices[i]), 0, count-1), base);
				p += weight * (bone * vec4(pos, 1.0));
				n += weight * (bone * vec4(nrm, 0.0)).xyz;
			}
		}
	}
	vec4 local = vec4(p.xyz, 1.0);
	gl_Position = mvp * local;
	vSun = gx.sunMatrix * (model * local);
	vProjection = vec4(0);
#ifdef GX_FRAGMENT_CLIP
	vClipDistance = dot(model * local, clipPlane);
#else
	gl_ClipDistance[0] = dot(model * local, clipPlane);
#endif
	vDepth = (mv * local).z;
	vUV = uv; vUV2 = vec2(0.0);
	n = (model * vec4(n, 0.0)).xyz;
	n *= inversesqrt(max(dot(n, n), 1e-12));
	vDiffuse = clamp(materialAmbient + max(0.0, dot(n, -normalize(lightDir))), 0.0, 1.0);
}
