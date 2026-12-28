#version 450 core
// Night Illumination: the light that map effects and enchantments throw on what
// is around them. Mode 0 draws one light, inside its own screen rectangle, into
// a half resolution buffer; mode 1 lays that buffer over the scene. Both rely on
// the screen pass blend (source times source colour, plus the target).
layout(binding=0) uniform sampler2D sceneTexture;
layout(binding=1) uniform sampler2D depthTexture; // reversed depth
layout(binding=2) uniform sampler2D lightTexture; // mode 0's result
layout(push_constant) uniform Light {
 vec4 right;   // xyz: camera basis, w: tan(fovx/2)
 vec4 up;      // xyz, w: tan(fovy/2)
 vec4 forward; // xyz, w: near plane
 vec4 eye;     // xyz, w: far plane
 vec4 at;      // xyz: the light, w: its reach
 vec4 color;   // rgb, w: mode
} l;
layout(location=0) out vec4 frag;

// The half resolution light brought up without spilling across silhouettes:
// each of the four nearest texels counts by how close its depth is to this
// pixel's.
vec3 upsampleLight(ivec2 p) {
 ivec2 half_ = textureSize(lightTexture, 0), full = textureSize(depthTexture, 0);
 vec2 at = (vec2(p) + 0.5)*0.5 - 0.5;
 ivec2 base = ivec2(floor(at));
 vec2 f = at - vec2(base);
 float near_ = l.forward.w, far_ = l.eye.w;
 float d0 = texelFetch(depthTexture, p, 0).r;
 float z0 = near_*far_/(d0*(far_ - near_) + near_);
 vec3 sum = vec3(0.0);
 float total = 0.0;
 for (int i = 0; i < 4; i++) {
  ivec2 o = ivec2(i & 1, i >> 1);
  ivec2 q = clamp(base + o, ivec2(0), half_ - 1);
  float d = texelFetch(depthTexture, min(q*2, full - 1), 0).r;
  float near = abs(near_*far_/(d*(far_ - near_) + near_) - z0)/(0.04*z0 + 0.05);
  float wgt = (o.x == 0 ? 1.0 - f.x : f.x)*(o.y == 0 ? 1.0 - f.y : f.y)/(1.0 + near*near*8.0);
  sum += texelFetch(lightTexture, q, 0).rgb*wgt;
  total += wgt;
 }
 return total > 1e-4 ? sum/total : texelFetch(lightTexture, clamp(p/2, ivec2(0), half_ - 1), 0).rgb;
}

void main() {
 if (l.color.w > 0.5) {
  ivec2 p = ivec2(gl_FragCoord.xy);
  vec4 at_ = texelFetch(sceneTexture, p, 0);
  vec3 scene = at_.rgb;
  vec3 light = upsampleLight(p);
  // Surfaces take the light in their own colour, with a faint haze in the air.
  vec3 add = light*(scene*1.7 + 0.07)*(1.0 - clamp(scene, 0.0, 1.0)*0.5);
  // Characters keep their own colours. The mark is partial along antialiased
  // edges, so it blends rather than switching.
  add *= mix(0.25, 1.0, clamp(at_.a, 0.0, 1.0));
  frag = vec4(sqrt(add), 1.0);
  return;
 }
 ivec2 size = textureSize(depthTexture, 0);
 ivec2 p = min(ivec2(gl_FragCoord.xy)*2, size-1);
 float d = texelFetch(depthTexture, p, 0).r;
 if (d <= 0.0) discard;
 float near_ = l.forward.w, far_ = l.eye.w;
 float z = near_*far_/(d*(far_ - near_) + near_);
 vec2 ndc = (vec2(p) + 0.5)/vec2(size)*2.0 - 1.0;
 vec3 at = l.eye.xyz + l.right.xyz*(ndc.x*l.right.w*z) + l.up.xyz*(ndc.y*l.up.w*z) + l.forward.xyz*z;
 vec3 gap = at - l.at.xyz;
 float near2 = dot(gap, gap)/(l.at.w*l.at.w);
 if (near2 >= 1.0) discard;
 float fall = (1.0 - near2)*(1.0 - near2);
 frag = vec4(sqrt(l.color.rgb*fall), 1.0);
}
