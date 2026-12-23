// Better Skies: a sky painted from a few colours. The palette travels in the
// projector matrix, which the sky does not otherwise use.
float skyHash(vec2 p) {
 vec3 q = fract(vec3(p.xyx)*0.1031);
 q += dot(q, q.yzx + 33.33);
 return fract((q.x + q.y)*q.z);
}
float skyNoise(vec2 p) {
 vec2 i = floor(p), f = fract(p);
 f = f*f*(3.0 - 2.0*f);
 return mix(mix(skyHash(i), skyHash(i+vec2(1,0)), f.x), mix(skyHash(i+vec2(0,1)), skyHash(i+vec2(1,1)), f.x), f.y);
}

// The aurora is three wavering curtains around the sky and one patch overhead,
// each a few noise lookups: it must stay as cheap as the rest of the sky.
vec3 skyLinear(vec3 c) { return mix(c/12.92, pow((c+0.055)/1.055, vec3(2.4)), step(0.04045, c)); }
vec3 skyGamma(vec3 c) { return mix(c*12.92, 1.055*pow(c, vec3(1.0/2.4))-0.055, step(0.0031308, c)); }

vec3 aurora3(vec3 dir, float time) {
 // Points on a circle give a heading with no seam.
 vec2 around = dir.xz/max(length(dir.xz), 0.001);
 float sway = skyNoise(around*2.3 + vec2(time*0.11, -time*0.07)) - 0.5;
 float side = 1.0 - smoothstep(0.62, 0.95, dir.y);
 vec3 sum = vec3(0.0);
 for (int i = 0; i < 3; i++) {
  float k = float(i);
  float base = 0.09 + 0.17*k + 0.36*(skyNoise(around*(1.7 + 0.5*k) + vec2(k*7.3 + time*0.075, -time*0.050)) - 0.5) + 0.16*sway;
  float rise = dir.y - base;
  float body = smoothstep(-0.035, 0.020, rise)*exp(-max(rise, 0.0)*(8.5 + 1.5*k));
  if (body*side < 0.01) continue;
  // Blotches drift along the curtain and light it unevenly.
  float patches = smoothstep(0.38, 0.72, skyNoise(around*3.4 + vec2(k*13.0 - time*0.17, dir.y*3.0 + sway*2.0)));
  float rays = 0.40 + 1.20*skyNoise(around*(34.0 + 9.0*k) + vec2(sway*5.0 + time*0.40, k*3.0));
  vec3 low = mix(vec3(0.02, 1.0, 0.32), vec3(0.0, 0.80, 0.82), smoothstep(0.0, 0.8, patches*0.4 + k*0.3 + sway));
  vec3 tone = mix(low, vec3(0.05, 0.28, 0.95), smoothstep(0.05, 0.30, rise));
  sum += tone*body*side*rays*(0.06 + 1.00*patches)*(1.0 - 0.18*k);
 }
 // Overhead, where headings converge, a slow patch takes over.
 float high = smoothstep(0.35, 0.80, dir.y);
 if (high > 0.0) {
  vec2 at = dir.xz/(dir.y + 0.2)*1.9 + sway*1.6;
  float blot = skyNoise(at + vec2(time*0.13, -time*0.08))*0.65 + skyNoise(at*2.3 - time*0.11)*0.35;
  sum += vec3(0.01, 0.55, 0.62)*smoothstep(0.48, 0.82, blot)*high*0.42;
 }
 return sum*(0.85 + 0.20*gx.dayLift.w);
}

// Dawn: gold at the horizon through apricot and a clear turquoise to
// periwinkle, with combed high cloud and low banks rimmed by the rising sun.
vec3 dawnSky(vec3 dir, vec3 sun, float time, vec3 zenith, vec3 horizon, vec3 glow) {
 float up = clamp(dir.y, 0.0, 1.0);
 float facing = max(dot(normalize(dir.xz + 0.0001), normalize(sun.xz)), 0.0);
 float warm = facing*facing;
 vec3 c = mix(horizon, vec3(0.99, 0.66, 0.50), smoothstep(0.02, 0.16, up));
 c = mix(c, mix(vec3(0.66, 0.74, 0.86), vec3(0.93, 0.80, 0.68), warm), smoothstep(0.10, 0.34, up));
 c = mix(c, zenith, smoothstep(0.24, 0.85, up));
 float toward = max(dot(dir, sun), 0.0);
 float t2 = toward*toward, t8 = t2*t2*t2*t2, t64 = t8*t8*t8*t8*t8*t8*t8*t8;
 c += glow*(t8*0.16 + t64*0.20)*(1.0 - up*0.6);
 // Soft shafts fan out from the sun.
 vec3 side = normalize(cross(vec3(0.0, 1.0, 0.0), sun)), over = cross(sun, side);
 vec2 fan = vec2(dot(dir, side), dot(dir, over));
 vec2 spoke = fan/max(length(fan), 0.001);
 c += glow*smoothstep(0.45, 0.85, skyNoise(spoke*4.5 + time*0.05))*t8*0.16;
 // High cirrus, combed by the wind and lit from below.
 vec2 high = dir.xz/(up + 0.22);
 high = vec2(high.x*0.80 + high.y*0.60, high.y*0.80 - high.x*0.60);
 float comb = skyNoise(high*vec2(1.7, 7.5) + vec2(time*0.012, 0.0))*0.62 + skyNoise(high*vec2(4.5, 19.0) - vec2(time*0.020, 0.0))*0.38;
 float cirrus = smoothstep(0.55, 0.86, comb)*smoothstep(0.15, 0.40, up)*(1.0 - smoothstep(0.65, 0.95, up));
 c = mix(c, mix(vec3(1.0, 0.72, 0.68), vec3(1.0, 0.88, 0.62), warm), cirrus*0.62);
 // Low banks: flat bellies in lavender, tops and sunward edges in gold.
 if (up < 0.45) {
  vec2 around = dir.xz/max(length(dir.xz), 0.001);
  vec2 at = around*8.5 + vec2(time*0.012, up*19.0);
  float shape = skyNoise(at)*0.66 + skyNoise(at*2.7 + 9.0)*0.34;
  float sunward = skyNoise(at + vec2(0.0, 0.40))*0.66 + skyNoise((at + vec2(0.0, 0.40))*2.7 + 9.0)*0.34;
  float band = smoothstep(0.06, 0.12, up)*(1.0 - smoothstep(0.20, 0.42, up));
  float bank = smoothstep(0.54, 0.64, shape)*band;
  float rim = clamp((shape - sunward)*4.0, 0.0, 1.0);
  vec3 body = mix(vec3(0.58, 0.52, 0.70), vec3(0.80, 0.54, 0.58), warm);
  body = mix(body, vec3(1.0, 0.86, 0.60) + glow*t8*0.25, rim);
  c = mix(c, body, bank*0.92);
 }
 return c;
}

vec3 paintedSky(vec3 ray) {
 vec3 dir = normalize(ray);
 vec3 zenith = gx.projector[0].rgb, horizon = gx.projector[1].rgb, glow = gx.projector[2].rgb;
 float stars = gx.projector[0].a, overcast = gx.projector[1].a, time = gx.projector[2].a;
 vec3 sun = gx.projector[3].xyz;
 float aurora = max(stars - 1.0, 0.0); // the stars channel carries it above one
 float dawn = clamp(-stars, 0.0, 1.0); // and morning below zero
 stars = clamp(stars, 0.0, 1.0);
 float disc = gx.projector[3].w; // angular radius of the sun or moon
 float high = clamp(dir.y, 0.0, 1.0);
 vec3 c = mix(horizon, zenith, pow(high, 0.55));
 // Warm air gathers along the horizon on the sun's side.
 if (dawn > 0.0) c = mix(c, dawnSky(dir, sun, time, zenith, horizon, glow), dawn);
 float toward = max(dot(dir, sun), 0.0);
 c = mix(c, glow, (pow(toward, 6.0)*0.18*(1.0 - high) + pow(toward, 160.0)*0.25)*(1.0 - dawn));
 if (stars > 0.0 && dir.y > 0.0) {
  // Stars alone: round points of about a pixel, most of them faint.
  float rise = smoothstep(0.0, 0.12, dir.y);
  vec2 at = dir.xz/(dir.y + 0.6)*230.0;
  vec2 cell = floor(at);
  float seed = skyHash(cell);
  if (seed > 0.975) {
   vec2 centre = 0.25 + 0.5*vec2(skyHash(cell + 7.0), skyHash(cell + 19.0));
   float power = skyHash(cell + 31.0);
   float point = 1.0 - smoothstep(0.0, 0.14 + 0.20*power*power, length(fract(at) - centre));
   float twinkle = 0.8 + 0.2*sin(time*1.5 + seed*900.0);
   c += mix(vec3(0.72, 0.82, 1.0), vec3(1.0, 0.90, 0.80), power)*point*(0.30 + 0.70*power*power)*twinkle*stars*rise;
  }
 }
 vec3 glowing = vec3(0.0);
 if (aurora > 0.0 && dir.y > 0.0) {
  // A faint galaxy and its dust of small stars cross the sky.
  float band = exp(-pow(dot(dir, vec3(0.52, -0.50, 0.69))*4.2, 2.0));
  vec2 plane = dir.xz/(dir.y + 0.6);
  float cloudy = skyNoise(plane*9.0 + 17.0);
  float rise = smoothstep(0.02, 0.30, dir.y);
  c += vec3(0.055, 0.060, 0.120)*band*cloudy*cloudy*1.8*rise;
  vec2 fine = plane*520.0;
  float seed = skyHash(floor(fine) + 3.0);
  float dot1 = 1.0 - smoothstep(0.05, 0.32, length(fract(fine) - 0.5));
  c += vec3(0.62, 0.70, 0.95)*dot1*step(0.985 - 0.03*band, seed)*0.55*rise;
  glowing = aurora3(dir, time)*aurora*smoothstep(0.015, 0.20, dir.y);
  // Light spilling along the horizon under the display.
  c += vec3(0.0, 0.065, 0.058)*exp(-dir.y*9.0)*aurora;
  c = skyGamma(clamp(skyLinear(c)*(1.0 - 0.35*min(dot(glowing, vec3(0.5)), 1.0)) + glowing, 0.0, 1.0));
 }
 float body = 1.0 - smoothstep(disc*0.85, disc, length(dir - sun));
 c = mix(c, glow*1.15 + 0.15, body);
 if (dir.y > 0.0 && (dawn < 1.0 || overcast > 0.0)) {
  vec2 at = dir.xz/(dir.y + 0.16);
  float shape = skyNoise(at*1.3 + time*0.008)*0.55 + skyNoise(at*3.1 - time*0.012)*0.3 + skyNoise(at*7.7 + time*0.02)*0.15;
  float cover = smoothstep(mix(0.52, 0.28, overcast), mix(0.82, 0.62, overcast), shape)*smoothstep(0.0, 0.18, dir.y);
  vec3 bright = mix(horizon, glow, 0.35 + 0.4*toward) + 0.03;
  vec3 shade = mix(zenith, horizon, 0.45);
  vec3 cloud = mix(bright, shade, smoothstep(0.55, 0.9, shape));
  float night = min(aurora, 1.0)*(1.0 - overcast);
  cloud = mix(cloud, zenith*0.55 + skyGamma(clamp(glowing*0.30, 0.0, 1.0))*0.6, night);
  // Dawn has its own clouds; only bad weather covers them.
  c = mix(c, cloud, cover*mix(0.85, 0.45, night)*mix(1.0, overcast, dawn));
 }
 c = mix(c, vec3(dot(c, vec3(0.299, 0.587, 0.114))*0.85), overcast*0.75);
 // The lowest sky is the fog, so the far land melts into it.
 return mix(fogColor, c, smoothstep(-0.01, 0.14, dir.y));
}
