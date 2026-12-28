// Rich Terrain: what the flat tiled ground gains, from the art's own textures.

float richLuma(vec3 c) { return dot(c, vec3(0.2126, 0.7152, 0.0722)); }

// One terrain layer; alpha is its blend mask and c the texel already read for
// it. Two more reads, only near the camera.
vec4 richShade(sampler2D tex, vec2 uv, vec3 c, float alpha, float far) {
 // Past this the ground keeps only its texture, a little sharper than the
 // filter's own choice: the sampler bias costs nothing.
 if (far > 110.0) return vec4(c, alpha);
 float levels = float(textureQueryLevels(tex));
 if (levels < 4.0) return vec4(c, alpha);
 // The texture's own average: the smallest mip, always the same texel.
 float mean = max(richLuma(textureLod(tex, vec2(0.5), levels - 1.0).rgb), 0.02);
 float rel = richLuma(c)/mean;

 // Relief: no extra read. Texels that stand out from the average are pushed
 // further out, so the grain reads crisper. Fades out before it turns to noise.
 float bump = clamp((rel - 1.0)*0.42, -0.28, 0.28)*(1.0 - smoothstep(15.0, 35.0, far));

 // Variation: the same texture, much larger and turned, shades whole patches
 // so the tiling no longer shows across open ground.
 float wide = 1.0 - smoothstep(70.0, 110.0, far);
 float shade = 1.0;
 if (wide > 0.0) {
  mat2 turn = mat2(0.8, 0.6, -0.6, 0.8);
  float patch_ = richLuma(textureLod(tex, turn*uv*0.137, min(4.0, levels - 1.0)).rgb)/mean;
  shade = mix(1.0, clamp(patch_, 0.6, 1.5), 0.4*wide);
 }
 c *= (1.0 + bump)*shade;

 // Layers meet along their own relief: the brighter parts of the upper one
 // push through first. Full and empty mask stay as they were.
 if (alpha < 1.0) {
  float height = (rel - 1.0)*0.7;
  alpha = smoothstep(0.12, 0.88, clamp(alpha + height*alpha*(1.0 - alpha)*2.0, 0.0, 1.0));
 }
 return vec4(c, alpha);
}

// The reads sit behind the mask test, since most layers cover little ground.
// cut is the reference below which the layer is thrown away.
vec4 richTerrain(sampler2D tex, vec2 uv, float alpha, float cut, float far) {
 if (alpha <= cut) return vec4(0.0, 0.0, 0.0, alpha);
 return richShade(tex, uv, texture(tex, uv, -0.7).rgb, alpha, far);
}
