#version 450 core
// Ambient occlusion over the finished 3D scene, before the interface. Mode 0
// works at half resolution and writes occlusion with its distance; mode 1
// smooths that at full resolution and darkens the scene with it. Sky and
// ground beside it are told apart per sample only where something rises.
layout(binding=0) uniform sampler2D sceneTexture; // alpha 0 marks skinned actors
layout(binding=1) uniform sampler2D depthTexture; // reversed depth, near/z
layout(binding=2) uniform sampler2D occlusionTexture;
layout(push_constant) uniform OcclusionParams { float near; float tanHalf; int mode; } params;
layout(location=0) out vec4 frag;

const float farthest = 120.0;
ivec2 size, last;

float depthAt(ivec2 p) { return texelFetch(depthTexture, clamp(p, ivec2(0), last), 0).r; }

// View-space position of a pixel.
vec3 position(ivec2 p, float d) {
 float z = params.near / max(d, 1.0e-7);
 vec2 ndc = (vec2(p)+0.5)/vec2(size)*2.0 - 1.0;
 return vec3(ndc*vec2(float(size.x)/float(size.y), 1.0)*params.tanHalf*z, z);
}

// Of the two neighbours along an axis, the one on the same surface.
vec3 tangent(ivec2 p, vec3 centre, ivec2 axis) {
 vec3 a = position(p+axis, depthAt(p+axis)) - centre;
 vec3 b = centre - position(p-axis, depthAt(p-axis));
 return abs(a.z) < abs(b.z) ? a : b;
}

// Alpha below one marks an actor.
bool actorAt(ivec2 p) { return texelFetch(sceneTexture, clamp(p, ivec2(0), last), 0).a < 0.99; }

float occlusion(ivec2 p, vec3 centre) {
 bool actor = actorAt(p);
 vec3 n = normalize(cross(tangent(p, centre, ivec2(1,0)), tangent(p, centre, ivec2(0,1))));
 if (dot(n, centre) > 0.0) n = -n;
 // World units around the pixel that can shade it.
 const float reach = 1.5;
 float radius = clamp(reach/(centre.z*params.tanHalf)*float(size.y)*0.5, 4.0, float(size.y)*0.12);
 // A 2x2 pattern of turns continues one golden sequence, which the smoothing
 // pass averages over exactly the four pixels it covers.
 ivec2 cell = ivec2(gl_FragCoord.xy) & 1;
 float turn = float(cell.x + cell.y*2)*6.0*2.39996;
 float sum = 0.0;
 for (int i = 0; i < 6; i++) {
  float t = (float(i) + 0.5)/6.0;
  float angle = turn + float(i)*2.39996;
  ivec2 q = p + ivec2(round(vec2(cos(angle), sin(angle))*radius*t));
  float sd = depthAt(q);
  // Actors never shade the scenery: it read as smoke trailing them.
  if (sd <= 0.0) continue;
  vec3 v = position(q, sd) - centre;
  float len = length(v);
  // The bias keeps flat and gently curved ground clean.
  float rise = dot(v, n)/max(len, 0.001) - 0.18 - centre.z*0.003;
  // Most samples shade nothing: only those that do ask whether an actor is behind them.
  if (rise <= 0.0 || (!actor && actorAt(q))) continue;
  sum += rise * (1.0 - smoothstep(reach*0.7, reach*1.8, len));
 }
 return clamp(sum/6.0*4.2, 0.0, 1.0) * (1.0 - smoothstep(farthest*0.5, farthest, centre.z));
}

// Distance in two channels of an 8-bit target.
vec2 pack(float v) {
 v = clamp(v/farthest, 0.0, 1.0)*255.0;
 return vec2(floor(v)/255.0, fract(v));
}
float unpack(vec2 v) { return (v.x + v.y/255.0)*farthest; }

void main() {
 size = textureSize(depthTexture, 0);
 last = size - 1;
 if (params.mode == 0) {
  ivec2 p = ivec2(gl_FragCoord.xy)*2;
  float d = depthAt(p);
  float shade = 0.0, z = farthest, scenery = actorAt(p) ? 0.0 : 1.0;
  if (d > 0.0) {
   vec3 centre = position(p, d);
   z = centre.z;
   if (z < farthest) shade = occlusion(p, centre);
  }
  frag = vec4(shade, pack(z), scenery);
  return;
 }

 ivec2 p = ivec2(gl_FragCoord.xy);
 vec4 scene = texelFetch(sceneTexture, p, 0);
 vec3 c = scene.rgb;
 float d = depthAt(p);
 float z = d > 0.0 ? params.near/d : farthest;
 if (z < farthest) {
  // Average the pattern, keeping to texels at a similar distance.
  ivec2 half_ = p/2, halfLast = textureSize(occlusionTexture, 0) - 1;
  // The four half-resolution texels around this pixel.
  ivec2 toward = (p & 1)*2 - 1;
  float sum = 0.0, weight = 0.0;
  for (int y = 0; y <= 1; y++) for (int x = 0; x <= 1; x++) {
   vec4 t = texelFetch(occlusionTexture, clamp(half_+ivec2(x,y)*toward, ivec2(0), halfLast), 0);
   // An actor's shade never spreads onto the ground beside it.
   float w = (t.a > 0.5) == (scene.a > 0.99) ? max(0.0, 1.0 - abs(unpack(t.gb) - z)/(z*0.05)) : 0.0;
   sum += t.r*w;
   weight += w;
  }
  if (weight > 0.0) {
   float l = dot(c, vec3(0.2126, 0.7152, 0.0722));
   // Actors take much less, so their faces and armour stay clean. Lit
   // surfaces hide their occlusion, as they would.
   float strength = mix(0.2, 0.7, scene.a);
   c *= 1.0 - sum/weight*strength*(1.0 - 0.6*smoothstep(0.6, 1.0, l));
  }
 }
 frag = vec4(c, 1.0);
}
