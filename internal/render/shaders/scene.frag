#version 450 core
#include "scene_uniforms.glsl"
#define VARYING(slot) layout(location = slot)
#if defined(GX_EFFECT_BATCH) || defined(GX_CLOTH_BATCH) || defined(GX_EQUIPMENT_BATCH)
layout(set=1,binding=0) uniform sampler2D effectTextures[16];
layout(location=8) flat in uint vEffectTexture;
#endif
#ifdef GX_EQUIPMENT_BATCH
layout(location=7) flat in float vEquipmentAlpha;
#endif
#ifdef GX_TERRAIN_OVERLAY
layout(set=1,binding=0) uniform sampler2D overlayTextures[16];
#endif
#ifdef GX_SKIN_BATCH
layout(set=2,binding=0) uniform sampler2D skinBatchTextures[16];
layout(location=7) flat in int vSkinSlot;
layout(location=8) flat in float vSkinAlphaRef;
#endif
layout(binding=0) uniform sampler2D tex0;
layout(binding=1) uniform sampler2D tex1;
layout(binding=2) uniform sampler2D terrainLight;
layout(binding=3) uniform sampler2D waterReflection;
layout(binding=4) uniform sampler2D waterBackground;
layout(binding=5) uniform sampler2D waterNormalA;
layout(binding=6) uniform sampler2D waterNormalB;
#include "sun_shadow.glsl"
#ifdef GX_WATER
#include "realistic_water.glsl"
#endif
#include "rich_terrain.glsl"
#include "painted_sky.glsl"
layout(location=9) in vec4 vSun;
VARYING(0) in vec2 vUV;
VARYING(1) in vec2 vUV2;
VARYING(2) in float vDiffuse;
VARYING(3) in float vDepth;
VARYING(4) in vec4 vEffectColor;
#ifdef GX_INSTANCE_COLOR
layout(location=7) flat in vec4 vInstanceColor;
#define effectTint vInstanceColor
#else
#define effectTint tint
#endif
VARYING(5) in vec4 vProjection;
#ifdef GX_FRAGMENT_CLIP
VARYING(6) in float vClipDistance;
#endif
VARYING(0) out vec4 frag;
#include "terrain_layer_blocks.glsl"
void main() {
 bool receivesSun = mode == 0 || mode == 1 || mode == 4 || mode == 9 || mode == 10;
 vec2 receiverSlope = vec2(0.0);
 if (receivesSun
#ifdef GX_WATER
     || (mode == 6 && gx.sunParams.w > 0.0 && waterBelow == 0)
#endif
 ) receiverSlope = sunReceiverSlope(vSun);
#ifdef GX_FRAGMENT_CLIP
 if (vClipDistance < 0.0) discard;
#endif
 if (gx.sunParams.x > 0.0) {
  if (mode == 3) discard; // Transparent effects cannot write packed depth.
  #if defined(GX_SKIN_BATCH)
  if (vSkinAlphaRef >= 0.0 && texture(skinBatchTextures[vSkinSlot], vUV).a <= vSkinAlphaRef) discard;
  #elif defined(GX_EQUIPMENT_BATCH)
  if (vEquipmentAlpha >= 0.0 && texture(effectTextures[vEffectTexture], vUV).a <= vEquipmentAlpha) discard;
  #elif defined(GX_CLOTH_BATCH)
  if (alphaRef >= 0.0 && texture(effectTextures[vEffectTexture], vUV).a <= alphaRef) discard;
  #else
  if (alphaRef >= 0.0 && texture(tex0, vUV).a <= alphaRef) discard;
  #endif
  frag = sunPackDepth(gl_FragCoord.z);
  return;
 }
 if (mode == 14) {
  frag = vec4(paintedSky(vEffectColor.xyz), 1.0);
  return;
 }
 if (mode == 13) {
  frag = vEffectColor;
  return;
 }
 if (mode == 11) {
  if (alphaRef >= 0.0 && texture(tex1, vUV).a <= alphaRef) discard;
  vec2 uv = vProjection.xy / vProjection.w * .5 + .5;
  if (any(lessThan(uv,vec2(0))) || any(greaterThan(uv,vec2(1)))) discard;
  float a = texture(tex0, uv).a * tint.a;
  if (fogRange.y > fogRange.x)
   a *= clamp((fogRange.y-vDepth)/(fogRange.y-fogRange.x),0,1);
  frag = vec4(0,0,0,a);
  return;
 }
 if (mode == 12) {
  if (any(greaterThan(abs(vUV2-tint.xy),tint.zw)) || vProjection.w <= 0.0) discard;
  vec2 uv = vProjection.xy / vProjection.w * vec2(9.8,-9.8) + .5;
  if (any(lessThan(uv,vec2(0))) || any(greaterThan(uv,vec2(1)))) discard;
  frag = texture(tex0,uv);
  if (fogRange.y > fogRange.x)
   frag.a *= clamp((fogRange.y-vDepth)/(fogRange.y-fogRange.x),0,1);
  return;
 }
 float fade = mode == 10 ? max(corpseFade, vEffectColor.r) : corpseFade;
 if (fade > 0.0) {
  const int bayer[16]=int[16](0,8,2,10,12,4,14,6,3,11,1,9,15,7,13,5);
  ivec2 pixel=ivec2(gl_FragCoord.xy)&3;
  float threshold=(float(bayer[pixel.y*4+pixel.x])+0.5)/16.0;
  if (1.0-fade <= threshold) discard;
 }
	vec4 c;
	if (mode == 7) {
		#ifdef GX_SKIN_BATCH
		float a = vSkinAlphaRef < 0.0 ? 1.0 : texture(skinBatchTextures[vSkinSlot], vUV).a;
		if (a <= vSkinAlphaRef) discard;
		#else
		float a = alphaRef < 0.0 ? 1.0 : texture(tex0, vUV).a;
		if (a <= alphaRef) discard;
		#endif
		frag = vec4(0, 0, 0, a);
		return;
	} else if (mode == 8) {
		c = texture(tex0, vUV) * vEffectColor * effectTint;
#ifdef GX_WATER
	} else if (mode == 6 && gx.sunParams.w > 0.0 && waterBelow == 0) {
		// vUV2 is (x, -z); uvOffset carries the map size for the depth lookup.
		vec2 spot = vec2(vUV2.x, -vUV2.y);
		float side = float(textureSize(tex1, 0).x);
		vec4 bed = textureLod(tex1, (spot/uvOffset.x*(side-1.0)+0.5)/side, 0.0);
		float depth = bed.r*8.0;
		vec2 screen = (gl_FragCoord.xy - waterViewport.xy) / max(waterViewport.zw, vec2(1.0));
		c = realisticWater(spot, vEffectColor.xyz, depth, bed.gba, vUV2/tileSize, waterTime, screen, sunVisibility(vSun, receiverSlope));
		c.rgb = daylight(c.rgb);
		if (fogRange.y > fogRange.x)
			c.rgb = mix(fogColor, c.rgb, clamp((fogRange.y - vDepth) / (fogRange.y - fogRange.x), 0.0, 1.0));
		frag = c;
		return;
	} else if (mode == 6) {
		c = texture(tex0, vUV2 / tileSize) * tint;
		if (hasWaterReflection != 0) {
			vec2 uv = (gl_FragCoord.xy - waterViewport.xy) / waterViewport.zw;
			if (hasWaterNormals != 0) {
				vec2 base = vUV2 * (2000.0 / 4096.0);
				vec2 n = texture(waterNormalA, base*.15 + vec2(0, waterTime*.045)).xy*.65;
				n += texture(waterNormalA, base*.17 + vec2(0, waterTime*.015)).xy*.45;
				n += texture(waterNormalB, base*.50 + vec2(0, waterTime*.090)).xy*.16;
				n += texture(waterNormalB, base*.55 + vec2(0, waterTime*.030)).xy*.14;
				n -= vec2(.7);
				float divisor = max(vDepth, .1);
				vec2 reflectedUV = uv + (n + vec2(0,-.25)) * (-.128 / divisor);
				vec2 refractedUV = uv + n * (.07 / divisor);
				vec3 water;
				if (waterBelow != 0) {
					water = texture(waterReflection, refractedUV).rgb;
				} else {
					vec3 refraction = texture(waterBackground, refractedUV).rgb;
					vec3 reflection = texture(waterReflection, reflectedUV).rgb;
					// Keep the reference tint blend's single rounding after subtraction.
					vec3 combined = mix(refraction, reflection, .5);
					water = fma(vec3(.25,.62,.40) - combined, vec3(.05), combined);
				}
				c.rgb = mix(c.rgb, water, .5);
			} else {
				c.rgb = mix(c.rgb, texture(waterReflection, uv).rgb, waterBelow != 0 ? .5 : .1);
			}
		}
#endif
	} else if (mode == 5) {
		c = tint;
	} else if (mode == 1) {
		#ifdef GX_TERRAIN_OVERLAY
		// Every overlay in one pass, mixed here as blending them one by one
		// would: a layer is read only where its mask shows it. The gradients
		// are taken outside the branches so the mip level does not change.
		vec3 sum = vec3(0.0);
		float through = 1.0;
		vec2 dx = dFdx(vUV2), dy = dFdy(vUV2);
		for (int layer = 0; layer < 7; layer++) {
			float size = gx.projector[layer / 4][layer % 4];
			if (size <= 0.0) break;
			float mask = texture(overlayTextures[2 * layer], vUV).a;
			uint bit = uint(gx.projector[2 + layer / 4][layer % 4]);
			if (mask > alphaRef && terrainLayerEnabled(vUV2, bit)) {
				vec2 uv = vUV2 / size;
				vec4 top;
				if (gx.sunParams.w > 0.0) {
					// 0.616 is the sharper read's -0.7 level bias, 2^-0.7.
					vec3 texel = textureGrad(overlayTextures[2 * layer + 1], uv, dx / size * 0.616, dy / size * 0.616).rgb;
					top = richShade(overlayTextures[2 * layer + 1], uv, texel, mask, vDepth);
				} else top = vec4(textureGrad(overlayTextures[2 * layer + 1], uv, dx / size, dy / size).rgb, mask);
				if (top.a > alphaRef) {
					sum = mix(sum, top.rgb, top.a);
					through *= 1.0 - top.a;
				}
			}
		}
		if (through >= 1.0) discard;
		c = vec4(sum / (1.0 - through), 1.0 - through);
		if (hasTerrainLight != 0) c.rgb *= texture(terrainLight, vUV).rgb;
		#else
		float mask = texture(tex0, vUV).a;
		if (gx.sunParams.w > 0.0) c = richTerrain(tex1, vUV2 / tileSize, mask, alphaRef, vDepth);
		else c = vec4(texture(tex1, vUV2 / tileSize).rgb, mask);
		if (hasTerrainLight != 0) c.rgb *= texture(terrainLight, vUV).rgb;
		if (!terrainLayerEnabled(vUV2, terrainLayerBit)) discard;
		#endif
	} else if (mode == 4) {
		c = texture(tex0, vUV);
		c.rgb *= texture(tex1, vUV2).rgb;
	} else if (mode == 3) {
		#ifdef GX_EFFECT_BATCH
		frag = texture(effectTextures[vEffectTexture], vUV + uvOffset) * effectTint * vEffectColor;
		#else
		frag = texture(tex0, vUV + uvOffset) * effectTint * vEffectColor;
		#endif
		return;
	} else if (mode == 2) {
		frag = vec4(texture(tex0, vUV).rgb, 1.0);
		return;
	} else {
		#ifdef GX_SKIN_BATCH
		c = texture(skinBatchTextures[vSkinSlot], vUV);
		#elif defined(GX_CLOTH_BATCH) || defined(GX_EQUIPMENT_BATCH)
		c = texture(effectTextures[vEffectTexture], vUV);
		#else
		c = texture(tex0, vUV);
		#endif
		c.rgb *= vDiffuse;
	}
	#if defined(GX_SKIN_BATCH)
	if (c.a <= vSkinAlphaRef) discard;
	#elif defined(GX_EQUIPMENT_BATCH)
	if (c.a <= vEquipmentAlpha) discard;
	#else
	if (c.a <= alphaRef) discard;
	#endif
 if (mode == 0) c *= vEffectColor;
 if (mode == 9 || mode == 10) {
  c.a = mode == 9 ? tint.a : vEffectColor.a;
 }
	if (receivesSun) {
		float visibility = sunVisibility(vSun, receiverSlope);
		if ((lit & 2) != 0) {
			// Only the direct contribution is blocked by the sun map.
			float fill = mode == 10 ? vEffectColor.g : (lit & 1) != 0 ? ambient : 1.0;
			float direct = max(vDiffuse - fill, 0.0);
			visibility = 1.0 - (1.0 - visibility) * direct / max(vDiffuse, 0.001);
		}
		c.rgb = daylight(c.rgb * visibility);
	}
	else if (mode == 6) c.rgb = daylight(c.rgb);
	if (fogRange.y > fogRange.x) {
		float f = clamp((fogRange.y - vDepth) / (fogRange.y - fogRange.x), 0.0, 1.0);
		c.rgb = mix(fogColor, c.rgb, f);
	}
	frag = c;
}
