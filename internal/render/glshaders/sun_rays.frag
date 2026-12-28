#version 450 core
// Better Illumination: shafts of light from the sun or moon. Mode 0 walks, at a
// quarter of the resolution, from each pixel towards the sun and counts the open
// sky near it, which whatever stands in between cuts into rays. Mode 1 adds
// that light over the scene.
layout(binding=0) uniform sampler2D sceneTexture;
layout(binding=1) uniform sampler2D depthTexture; // reversed: the sky is zero
layout(binding=2) uniform sampler2D rayTexture;   // mode 0's result
layout(push_constant) uniform Rays {
 vec4 sun;   // xy: its place on the screen (0..1, may lie outside), z: strength, w: mode
 vec4 color; // rgb: light, w: width over height
} r;
layout(location=0) out vec4 frag;

const int steps = 28;

void main() {
 if (r.sun.w < 0.5) {
  vec2 size = vec2(textureSize(depthTexture, 0));
  vec2 uv = gl_FragCoord.xy*4.0/size;
  vec2 way = r.sun.xy - uv;
  vec2 shape = vec2(r.color.w, 1.0);
  float far_ = length(way*shape);
  way *= min(1.0, 0.75/max(far_, 1e-4)); // long walks would skip leaves
  // Interleaved noise hides the steps without grain.
  float jitter = fract(52.9829189*fract(dot(gl_FragCoord.xy, vec2(0.06711056, 0.00583715))));
  float light = 0.0, weight = 1.0, total = 0.0;
  for (int i = 0; i < steps; i++) {
   vec2 at = uv + way*(float(i) + jitter)/float(steps);
   if (all(greaterThanEqual(at, vec2(0.0))) && all(lessThan(at, vec2(1.0))) && textureLod(depthTexture, at, 0.0).r <= 0.0)
    light += weight*exp(-length((at - r.sun.xy)*shape)*6.5);
   total += weight;
   weight *= 0.975;
  }
  frag = vec4(light/total*exp(-far_*0.7), 0.0, 0.0, 1.0);
  return;
 }
 vec4 scene = texelFetch(sceneTexture, ivec2(gl_FragCoord.xy), 0);
 vec2 texel = 1.0/vec2(textureSize(rayTexture, 0));
 vec2 uv = gl_FragCoord.xy*0.25*texel;
 float light = 0.25*(texture(rayTexture, uv + texel*vec2(-0.75, -0.25)).r + texture(rayTexture, uv + texel*vec2(0.25, -0.75)).r
                   + texture(rayTexture, uv + texel*vec2(0.75, 0.25)).r + texture(rayTexture, uv + texel*vec2(-0.25, 0.75)).r);
 vec3 add = r.color.rgb*light*r.sun.z*1.7;
 // Screened on, so that bright places never burn out.
 frag = vec4(scene.rgb + add*(1.0 - clamp(scene.rgb, 0.0, 1.0)), scene.a);
}
