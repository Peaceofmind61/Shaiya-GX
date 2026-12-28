// Dynamic Shadows: a depth map seen from the sun. Depth is packed in RGB.
layout(set=0,binding=11) uniform sampler2D sunDepth;
vec4 sunPackDepth(float z) {
 vec3 e = fract(z*vec3(1.0,255.0,65025.0));
 e -= e.yzz*vec3(1.0/255.0,1.0/255.0,0.0);
 return vec4(e,1.0);
}
// Derive the receiver plane in light space before any per-fragment discards.
vec2 sunReceiverSlope(vec4 p) {
 if (gx.sunParams.x > 0.0 || gx.sunParams.y <= 0.0) return vec2(0.0);
 vec3 light = p.xyz/p.w;
 vec3 normal = cross(dFdx(light), dFdy(light));
 // A plane viewed edge-on from the sun has no stable depth gradient.
 if (abs(normal.z) <= 0.001 * length(normal)) return vec2(0.0);
 return -normal.xy/normal.z;
}
// 1 is lit, 1-strength fully shadowed.
float sunVisibility(vec4 p, vec2 receiverSlope) {
 if (gx.sunParams.y <= 0.0) return 1.0;
 vec2 uv = p.xy/p.w*0.5+0.5;
 float z = p.z/p.w - gx.sunParams.z;
 if (any(lessThan(uv,vec2(0.0))) || any(greaterThan(uv,vec2(1.0))) || z >= 1.0) return 1.0;
 vec2 size = vec2(textureSize(sunDepth,0));
 vec2 at = uv*size - 0.5;
 ivec2 base = ivec2(floor(at));
 vec2 f = fract(at);
 vec2 depthPerTexel = receiverSlope * (2.0/size);
 float occluded = 0.0;
 // Bilinear percentage-closer filter over the four nearest texels: the map is
 // fine enough (about 7 cm a texel) that a wider kernel only costs reads.
 for (int y=0; y<=1; y++) for (int x=0; x<=1; x++) {
  float w = (x==0 ? 1.0-f.x : f.x) * (y==0 ? 1.0-f.y : f.y);
  ivec2 t = clamp(base+ivec2(x,y), ivec2(0), ivec2(size)-1);
  // Compare at the texel center so a sloped plane does not shadow itself.
  float receiverDepth = z + dot(vec2(t)-at, depthPerTexel);
  float casterDepth = dot(texelFetch(sunDepth,t,0).rgb, vec3(1.0,1.0/255.0,1.0/65025.0));
  if (casterDepth < min(receiverDepth, 1.0)) occluded += w;
 }
 vec2 edge = smoothstep(vec2(0.0),vec2(0.08),min(uv,1.0-uv));
 return 1.0 - gx.sunParams.y*(occluded)*edge.x*edge.y;
}
