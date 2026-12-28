#version 450 core
// Dynamic Shadows for the OpenGL 3.3 renderer. The scene is shaded afterwards:
// each pixel is rebuilt from depth, looked up in the depth map seen from the
// sun, and darkened where something stands between them and the light.
layout(binding=0) uniform sampler2D sceneTexture;
layout(binding=1) uniform sampler2D depthTexture; // reversed
layout(binding=3) uniform sampler2D sunDepth;
layout(push_constant) uniform SunShadow {
 mat4 matrix; // world to the sun's clip space
 vec4 right;   // xyz camera basis, w: tangent of half the vertical field of view
 vec4 up;      // w: near plane
 vec4 forward;
 vec4 eye;     // w: far plane
 vec4 light;   // xyz: towards the sun, w: strength
 vec4 extra;   // x: depth bias
} s;
layout(location=0) out vec4 frag;

void main() {
 ivec2 p = ivec2(gl_FragCoord.xy);
 vec4 scene = texelFetch(sceneTexture, p, 0);
 float d = texelFetch(depthTexture, p, 0).r;
 frag = scene;
 if (d <= 0.0) return;
 ivec2 size = textureSize(depthTexture, 0);
 float near_ = s.up.w, far_ = s.eye.w;
 float z = near_*far_/(d*(far_ - near_) + near_);
 vec2 ndc = (vec2(p) + 0.5)/vec2(size)*2.0 - 1.0;
 vec3 world = s.eye.xyz + s.right.xyz*(ndc.x*float(size.x)/float(size.y)*s.right.w*z)
            + s.up.xyz*(ndc.y*s.right.w*z) + s.forward.xyz*z;
 // Surfaces turned from the sun are already unlit; the map would only double it.
 vec3 n = normalize(cross(dFdx(world), dFdy(world)));
 if (dot(n, world - s.eye.xyz) > 0.0) n = -n;
 float facing = smoothstep(0.0, 0.25, dot(n, s.light.xyz));
 if (facing <= 0.0) return;
 vec4 q = s.matrix*vec4(world, 1.0);
 vec3 at = q.xyz/q.w;
 vec3 lightSlope = cross(dFdx(at), dFdy(at));
 vec2 slope = abs(lightSlope.z) > 0.001*length(lightSlope) ? -lightSlope.xy/lightSlope.z : vec2(0.0);
 vec2 uv = at.xy*0.5 + 0.5;
 float zr = at.z - s.extra.x;
 if (any(lessThan(uv, vec2(0.0))) || any(greaterThan(uv, vec2(1.0))) || zr >= 1.0) return;
 vec2 map = vec2(textureSize(sunDepth, 0));
 vec2 pos = uv*map - 0.5;
 ivec2 base = ivec2(floor(pos));
 vec2 f = fract(pos);
 vec2 perTexel = slope*(2.0/map);
 float occluded = 0.0;
 for (int y = 0; y <= 1; y++) for (int x = 0; x <= 1; x++) {
  float w = (x == 0 ? 1.0 - f.x : f.x)*(y == 0 ? 1.0 - f.y : f.y);
  ivec2 t = clamp(base + ivec2(x, y), ivec2(0), ivec2(map) - 1);
  float receiver = zr + dot(vec2(t) - pos, perTexel);
  if (texelFetch(sunDepth, t, 0).r < min(receiver, 1.0)) occluded += w;
 }
 vec2 edge = smoothstep(vec2(0.0), vec2(0.08), min(uv, 1.0 - uv));
 float visibility = 1.0 - s.light.w*occluded*edge.x*edge.y*facing;
 frag = vec4(scene.rgb*visibility, scene.a);
}
