#version 450 core
// Better Weather: rain and snow drawn over the finished 3D scene, with what
// they leave on it. Surfaces are rebuilt from depth; alpha below one marks
// characters and water, which take no snow or wetness.
// Mode 0 does the work at half resolution: what falls in alpha and what the
// surface carries in rgb. Mode 1 lays that over the scene at full resolution.
layout(binding=0) uniform sampler2D sceneTexture;
layout(binding=1) uniform sampler2D depthTexture; // reversed depth
layout(binding=2) uniform sampler2D layerTexture; // mode 0's result
layout(push_constant) uniform Weather {
 vec4 right;   // w: tangent of half the vertical field of view
 vec4 up;      // w: near plane
 vec4 forward; // w: seconds
 vec4 eye;     // w: 1 rain, 2 snow
 vec4 amount;  // x: falling, y: settled, z: lightning, w: keep the alpha mark
 vec4 haze;    // rgb: fog colour, w: fog end
 vec4 extra;   // x: far plane, y: mode, z: depth over which the fog eases in, w: fog amount
 vec4 sun;     // xyz: towards the sun, w: distance from the eye where fog begins
} w;
layout(location=0) out vec4 frag;

const float TAU = 6.2831853;

float hash(vec2 p) {
 vec3 q = fract(vec3(p.xyx)*0.1031);
 q += dot(q, q.yzx + 33.33);
 return fract((q.x + q.y)*q.z);
}
float noise(vec2 p) {
 vec2 i = floor(p), f = fract(p);
 f = f*f*(3.0 - 2.0*f);
 return mix(mix(hash(i), hash(i+vec2(1,0)), f.x), mix(hash(i+vec2(0,1)), hash(i+vec2(1,1)), f.x), f.y);
}

ivec2 size;

// View-space position of a pixel, y up.
vec3 viewAt(ivec2 p) {
 p = clamp(p, ivec2(0), size-1);
 float d = texelFetch(depthTexture, p, 0).r;
 // Exact for the reversed projection; near/d alone drifts with distance and
 // made what lay on the ground slide as the camera moved.
 float near_ = w.up.w, far_ = w.extra.x;
 float z = d > 0.0 ? near_*far_/(d*(far_ - near_) + near_) : 1.0e5;
 vec2 ndc = (vec2(p)+0.5)/vec2(size)*2.0 - 1.0;
 return vec3(ndc.x*float(size.x)/float(size.y)*w.right.w*z, ndc.y*w.right.w*z, z);
}
vec3 toWorld(vec3 v) { return w.right.xyz*v.x + w.up.xyz*v.y + w.forward.xyz*v.z; }

// Splashes where drops land: one small ring per cell, each on its own clock,
// quick and thin so they read as impacts and not as standing water.
float ripples(vec2 at, float time) {
 vec2 cell = floor(at);
 float phase = fract(time*1.9 + hash(cell));
 vec2 centre = vec2(hash(cell+17.0), hash(cell+43.0))*0.5 + 0.25;
 float r = length(at - cell - centre);
 float ring = abs(r - phase*0.32);
 float inner = abs(r - phase*0.20);
 float rings = (1.0 - smoothstep(0.012, 0.06, ring)) + 0.5*(1.0 - smoothstep(0.010, 0.045, inner));
 return rings*(1.0 - phase)*(1.0 - phase*0.6);
}

// A bolt in the sky: a jagged channel at one bearing with a branch, its glow
// and the lit cloud around it. The bearing rides in the fraction of eye.w.
vec3 lightning(vec3 dir, float strength) {
 if (strength <= 0.0 || dir.y < 0.0) return vec3(0.0);
 float bearing = fract(w.eye.w)/0.39*TAU - 3.14159265;
 float x = atan(sin(atan(dir.x, dir.z) - bearing), cos(atan(dir.x, dir.z) - bearing));
 float y = dir.y;
 float seed = bearing*3.1;
 // The channel wanders more the longer it runs.
 float jag = (noise(vec2(y*8.0, seed)) - 0.5)*0.15 + (noise(vec2(y*21.0, seed + 9.0)) - 0.5)*0.05 + (noise(vec2(y*3.0, seed + 4.0)) - 0.5)*0.22;
 float reach = smoothstep(0.0, 0.05, y)*(1.0 - smoothstep(0.62, 0.86, y));
 float d = abs(x - jag);
 float core = exp(-d*d/0.00006)*reach;
 float glow = exp(-d*d/0.004)*reach;
 // One branch leaves the channel part way down and bends away.
 float forkAt = 0.30 + 0.10*hash(vec2(seed, 3.0));
 float side = hash(vec2(seed, 5.0)) > 0.5 ? 1.0 : -1.0;
 float branch = max(y - forkAt, 0.0);
 float db = abs(x - (noise(vec2(forkAt*8.0, seed)) - 0.5)*0.15 - side*branch*0.9 - (noise(vec2(y*17.0, seed + 2.0)) - 0.5)*0.05);
 float fork = exp(-db*db/0.00005)*smoothstep(0.0, 0.03, branch)*(1.0 - smoothstep(0.05, 0.22, branch))*reach;
 // The cloud around lights up, brightest at the channel.
 float cloud = exp(-x*x/0.35)*smoothstep(0.0, 0.5, y + 0.2)*(0.4 + 0.6*noise(vec2(x*5.0, y*9.0 + seed)));
 return strength*(vec3(0.82, 0.88, 1.0)*(core*1.4 + fork*0.9) + vec3(0.45, 0.55, 0.95)*glow*0.55 + vec3(0.34, 0.40, 0.62)*cloud*0.65);
}

// Snow as real flakes in the world: each cell of a three-dimensional grid holds
// at most one, which drifts with the blizzard and flutters. A ray looks through
// the cells along its length and meets a flake where it truly passes, so the
// flakes stay where they are as the camera turns and moves, near ones sliding
// past faster than far ones. Three grids of different grain give near, middle
// and far flakes; each flake is never thinner than a half resolution pixel.
float snowfall(vec3 dir, float distance_, float pixel) {
 float time = w.forward.w;
 vec3 eye = w.eye.xyz;
 const vec3 blow = vec3(2.2, -1.3, 0.9);
 const float grain[3] = float[3](0.9, 2.2, 5.5);
 float total = 0.0;
 for (int layer = 0; layer < 3; layer++) {
  float cs = grain[layer];
  int first = layer == 0 ? 0 : 2;
  for (int k = 0; k < 6; k++) {
   float t = (float(k + first) + 0.5)*cs;
   if (t > distance_ || t > 26.0) break;
   vec3 cell = floor((eye + dir*t - blow*time)/cs);
   float seed = hash(vec2(cell.x + cell.y*57.0, cell.z + float(layer)*131.0));
   if (seed > 0.92) continue;
   vec3 jitter = vec3(hash(cell.xz + 3.0), hash(cell.yx + 8.0), hash(cell.zy + 13.0));
   vec3 flake = (cell + 0.15 + 0.7*jitter)*cs;
   flake.x += sin(time*(0.8 + seed) + seed*40.0)*0.12*cs;
   vec3 away = flake + blow*time - eye;
   float along = dot(away, dir);
   if (along < 0.2) continue;
   float perp = length(away - dir*along);
   float r = max(cs*(0.011 + 0.009*seed), along*pixel*0.6);
   float soft = 1.0 - smoothstep(0.0, r, perp);
   soft *= soft;
   // Flakes thin out with distance and the near, large ones are fainter.
   float strength = (1.0 - smoothstep(6.0, 26.0, along))*(0.45 + 0.4*seed);
   total += soft*strength*0.8;
  }
 }
 return total;
}

// One curtain of falling drops or flakes on a cylinder of this radius around
// the camera, so it stays put while the view turns.
float curtain(vec3 dir, float radius, float layer, float pixel, bool snow) {
 float time = w.forward.w;
 float flat_ = max(length(dir.xz), 0.2);
 float bearing = atan(dir.x, dir.z);
 vec2 at = vec2(bearing*radius, w.eye.y + dir.y/flat_*radius);
 vec2 cellSize = snow ? vec2(0.55, 0.6) : vec2(0.55, 4.2);
 // A whole number of cells around, so no seam shows behind the camera.
 float columns = floor(TAU*radius/cellSize.x);
 cellSize.x = TAU*radius/columns;
 at.x += snow ? time*(1.5 + layer*0.25) + sin(time*0.4 + layer)*0.5 : at.y*0.07; // blown across, or wind slant
 at.y += time*(snow ? 1.1 + layer*0.12 : 15.0 + layer);
 float column = mod(floor(at.x/cellSize.x), columns);
 at.y += hash(vec2(column, layer))*cellSize.y; // columns never fall in step
 vec2 cell = vec2(column, floor(at.y/cellSize.y));
 vec2 local = vec2(fract(at.x/cellSize.x), fract(at.y/cellSize.y))*cellSize;
 float seed = hash(cell + layer*71.0);
 if (seed > (snow ? 0.7 : 0.62)) return 0.0;
 vec2 spot = vec2(0.2 + 0.6*hash(cell+5.0), 0.25 + 0.5*hash(cell+9.0))*cellSize;
 if (!snow) spot.y = hash(cell+9.0)*(cellSize.y - 1.9); // the whole streak fits
 if (snow) {
  spot.x += sin(time*(0.8 + seed) + seed*40.0)*0.09;
  float r = max(0.018 + seed*0.025, pixel*0.8);
  return 1.0 - smoothstep(r*0.3, r, length(local - spot));
 }
 // A drop as the eye smears it: a soft bright head and a tail that fades
 // upwards, never thinner than the half resolution can hold.
 float length_ = 0.8 + seed*1.7, halfWidth = max(0.007, pixel*1.1);
 float across = 1.0 - smoothstep(0.0, halfWidth, abs(local.x - spot.x));
 float along = (local.y - spot.y)/length_;
 if (along < 0.0 || along > 1.0) return 0.0;
 float tail = smoothstep(0.0, 0.12, along)*(1.0 - along)*(1.0 - along);
 return across*tail*(0.75 + 0.45*hash(cell+3.0));
}

// Soft, rounded patches: three octaves, each turned from the last so no
// direction of the grid shows, read through a gentle warp of the position.
float patchNoise(vec2 p) {
 p += (vec2(noise(p*0.31), noise(p*0.31 + 7.0)) - 0.5)*3.2;
 const mat2 turn = mat2(0.8, 0.6, -0.6, 0.8);
 float amp = 0.5, sum = 0.0;
 for (int i = 0; i < 3; i++) {
  sum += amp*noise(p);
  p = turn*p*2.03 + 17.0;
  amp *= 0.5;
 }
 return sum/0.875;
}

// What lies on the ground and on upward faces, drawn in the full resolution
// pass. The face's tilt comes free from how depth changes between neighbouring
// pixels of the same surface. Snow gathers in world-fixed patches, more of it
// on bright, upward surfaces as it builds. Rain darkens everything a little
// and, once it has lasted, stands as shallow puddles that mirror the sky and
// ring where drops land.
// The step along the surface towards one of the two neighbours on an axis: the
// one closer in depth, so a silhouette beside the pixel does not tilt it.
vec3 along(ivec2 p, vec3 v, ivec2 axis) {
 vec3 before = v - viewAt(p - axis), after = viewAt(p + axis) - v;
 return abs(before.z) < abs(after.z) ? before : after;
}

vec3 settle(vec3 c, ivec2 p, vec3 v, bool snow) {
 float settled = w.amount.y;
 if (settled <= 0.0 || v.z > 140.0) return c;
 vec3 dx = along(p, v, ivec2(1,0)), dy = along(p, v, ivec2(0,1));
 float edge = max(abs(dx.z), abs(dy.z))/max(v.z, 0.1);
 float sure = 1.0 - smoothstep(0.05, 0.16, edge);
 vec3 n = normalize(toWorld(cross(dx, dy)));
 vec3 ray = normalize(toWorld(v));
 if (dot(n, ray) > 0.0) n = -n;
 float range_ = 1.0 - smoothstep(60.0, 130.0, v.z);
 vec3 at = w.eye.xyz + toWorld(v);
 float luma = dot(c, vec3(0.2126, 0.7152, 0.0722));
 if (snow) {
  float up = smoothstep(0.35, 0.90, n.y)*sure*range_;
  float patches = patchNoise(at.xz*0.17);
  float catch_ = patches*0.88 + clamp(luma*1.2, 0.0, 1.0)*0.12;
  // Wide edges so the drifts melt into the ground instead of ending on a line.
  float cover = up*smoothstep(0.92 - settled*0.55, 1.12 - settled*0.25, catch_);
  vec3 white = vec3(0.80, 0.85, 0.93)*(0.66 + 0.40*luma);
  return mix(c, white, cover*0.88);
 }
 float wet = settled*range_;
 float flat_ = smoothstep(0.55, 0.9, n.y)*sure;
 c *= 1.0 - 0.24*wet;
 float pools = patchNoise(at.xz*0.07);
 float puddle = smoothstep(0.65, 0.80, pools)*flat_*wet*smoothstep(0.35, 1.0, settled);
 float graze = pow(1.0 - clamp(-ray.y, 0.0, 1.0), 3.0);
 vec3 sky = w.haze.rgb*1.1 + vec3(0.04, 0.05, 0.07) + w.amount.z*0.5;
 // Clear water: the ground shows through, darker and glossy, with the sky
 // only at grazing angles.
 c *= 1.0 - 0.14*puddle;
 c = mix(c, sky*(0.55 + 0.35*luma), puddle*(0.08 + 0.30*graze));
 if (w.amount.x > 0.0 && v.z < 40.0)
  // Rings read as a bright rim over a darker centre, strongest where the
  // puddle is deepest and fading with distance.
  c += ripples(at.xz*1.5, w.forward.w)*smoothstep(0.0, 0.6, puddle)*w.amount.x*(1.0 - smoothstep(12.0, 40.0, v.z))*(0.20 + 0.25*graze)*(0.6 + 0.8*luma);
 return c;
}

float precipitation(vec3 dir, float distance_, bool snow) {
 if (w.amount.x <= 0.0) return 0.0;
 float pixel = 4.0*w.right.w/float(size.y); // of the half resolution target
 float steep = 1.0 - smoothstep(0.75, 0.95, abs(dir.y));
 const float radii[3] = float[3](3.5, 8.0, 17.0);
 if (snow) return clamp(snowfall(dir, distance_, pixel), 0.0, 1.0)*w.amount.x*steep;
 float total = 0.0;
 for (int i = 0; i < 3; i++) {
  if (radii[i]/max(length(dir.xz), 0.2) > distance_) break;
  total += curtain(dir, radii[i], float(i), pixel*radii[i]*0.6, snow)*(1.0 - float(i)*0.2);
 }
 return clamp(total, 0.0, 1.0)*w.amount.x*steep;
}

// Distance mist with slow drifting banks and light scattered towards the sun.
// Height plays no part in it, so hills and the camera's tilt do not change it.
vec3 volumetricFog(vec3 c, ivec2 p, bool sky) {
 vec3 v = viewAt(p);
 vec3 dir = normalize(toWorld(v));
 float t = length(v);
 // Only the far distance: none up to sun.w, then easing in over extra.z.
 float reach = smoothstep(w.sun.w, w.sun.w + w.extra.z, t);
 if (reach <= 0.0) return c;
 // Banks that drift, read where the mist begins.
 vec2 drift = vec2(w.forward.w*0.55, w.forward.w*0.21);
 vec3 at = w.eye.xyz + dir*w.sun.w;
 float banks = noise((at.xz + drift)*0.045)*0.6 + noise((at.xz - drift*1.7)*0.018)*0.4;
 float amount = reach*(0.28 + 0.30*banks)*w.extra.w;
 // Only the sky thins upwards; the land keeps its mist at any height.
 if (sky) amount *= 1.0 - smoothstep(0.0, 0.08, dir.y);
 float glow = pow(max(dot(dir, w.sun.xyz), 0.0), 8.0);
 // Mist is mostly grey; a strongly coloured map fog only tints it.
 vec3 haze = mix(w.haze.rgb, vec3(dot(w.haze.rgb, vec3(0.2126, 0.7152, 0.0722))), 0.55);
 vec3 tone = haze*1.14 + 0.05 + vec3(0.20, 0.14, 0.07)*glow;
 return mix(c, tone, amount);
}

// The half resolution layer brought up to full resolution without smearing
// across edges: each of the four nearest texels counts by how close its
// depth is to this pixel's, so trees, roofs and the ground keep their own cover.
vec4 upsampleLayer(ivec2 p) {
 ivec2 half_ = textureSize(layerTexture, 0);
 vec2 at = (vec2(p) + 0.5)*0.5 - 0.5;
 ivec2 base = ivec2(floor(at));
 vec2 f = at - vec2(base);
 float z0 = viewAt(p).z;
 vec4 sum = vec4(0.0);
 float total = 0.0;
 for (int i = 0; i < 4; i++) {
  ivec2 o = ivec2(i & 1, i >> 1);
  ivec2 q = clamp(base + o, ivec2(0), half_ - 1);
  float zq = viewAt(q*2).z;
  float near = abs(zq - z0)/(0.04*z0 + 0.05);
  float wgt = (o.x == 0 ? 1.0 - f.x : f.x)*(o.y == 0 ? 1.0 - f.y : f.y)/(1.0 + near*near*8.0);
  sum += texelFetch(layerTexture, q, 0)*wgt;
  total += wgt;
 }
 return total > 1e-4 ? sum/total : texelFetch(layerTexture, clamp(p/2, ivec2(0), half_ - 1), 0);
}

void main() {
 size = textureSize(depthTexture, 0);
 bool snow = w.eye.w > 1.5; // the fraction of eye.w is the bolt's bearing, below 0.5
 if (w.extra.y < 0.5) {
  if (w.eye.w < 0.5) { // fog alone: nothing falls or settles
   frag = vec4(0.0);
   return;
  }
  ivec2 p = ivec2(gl_FragCoord.xy)*2;
  vec3 v = viewAt(p);
  vec3 dir = normalize(toWorld(v));
  frag = vec4(0.0, 0.0, 0.0, precipitation(dir, length(v), snow));
  return;
 }

 ivec2 p = ivec2(gl_FragCoord.xy);
 vec4 scene = texelFetch(sceneTexture, p, 0);
 vec4 layer = upsampleLayer(p);
 vec3 vv = viewAt(p);
 vec3 c = scene.rgb;
 bool sky = texelFetch(depthTexture, p, 0).r <= 0.0;
 float falling = w.amount.x, settled = w.amount.y;
 float luma = dot(c, vec3(0.2126, 0.7152, 0.0722));

 if (!sky && scene.a > 0.99 && w.eye.w > 0.5) c = settle(c, p, vv, snow);

 // Overcast light: a touch less colour, the same in every channel.
 float gloom = snow ? max(falling, settled)*0.5 : falling;
 c = mix(c, vec3(dot(c, vec3(0.2126, 0.7152, 0.0722))), 0.18*gloom);
 c *= 1.0 - (snow ? 0.0 : 0.08)*falling;
 if (sky) {
  vec3 v = viewAt(p);
  c += lightning(normalize(toWorld(v)), w.amount.z) + vec3(0.10, 0.12, 0.18)*w.amount.z;
 } else {
  // The land takes a cool, brief light, not a white-out.
  c += vec3(0.62, 0.70, 0.95)*w.amount.z*0.17;
 }
 if (w.extra.w > 0.0) c = volumetricFog(c, p, sky);

 // Rain is clear: it lightens and bends what lies behind it, with a cool
 // tint, and only catches real light from lightning. Snow stays white.
 vec3 drop = snow ? vec3(0.95, 0.96, 0.98) : c*1.35 + vec3(0.07, 0.085, 0.10) + w.amount.z*0.6;
 c = mix(c, drop, layer.a*(snow ? 0.7 : 0.5));
 frag = vec4(clamp(c, 0.0, 1.0), w.amount.w > 0.5 ? scene.a : 1.0);
}
