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

// The aurora is a glow held in the air above the land: the view ray is cut at
// a stack of altitudes and each cut samples the same drifting ground plan, so
// folds and patches gain height and perspective of their own.
vec3 skyLinear(vec3 c) { return mix(c/12.92, pow((c+0.055)/1.055, vec3(2.4)), step(0.04045, c)); }
vec3 skyGamma(vec3 c) { return mix(c*12.92, 1.055*pow(c, vec3(1.0/2.4))-0.055, step(0.0031308, c)); }

float skyFbm2(vec2 p) {
 return skyNoise(p)*0.70 + skyNoise(p*2.13+11.7)*0.30;
}
float skyFbm(vec2 p) {
 return skyNoise(p)*0.62 + skyNoise(p*2.13+11.7)*0.26 + skyNoise(p*4.37-5.3)*0.12;
}

const int auroraSteps = 28;

vec3 aurora3(vec3 dir, float time) {
 float pulse = gx.dayLift.w;
 // Near the horizon the cuts lie far apart and fine detail is smaller than a
 // pixel: widen the folds and calm the rays there, so nothing turns to grain.
 float open_ = smoothstep(0.04, 0.55, dir.y);
 vec3 sum = vec3(0.0);
 vec2 mid = dir.xz*(1.4/(dir.y + 0.16));
 // Whole regions lean to emerald, turquoise or magenta.
 float region = skyNoise(mid*0.30 + vec2(2.0, time*0.040));
 vec3 low = mix(vec3(0.02, 1.0, 0.30), vec3(0.0, 0.75, 0.85), smoothstep(0.57, 0.76, region));
 vec3 high = mix(vec3(0.02, 0.55, 0.80), vec3(0.07, 0.22, 0.95), clamp(skyNoise(mid*0.47 - time*0.055)*2.4 - 1.05 + 0.25*pulse, 0.0, 1.0));
 for (int i = 0; i < auroraSteps; i++) {
  float f = (float(i) + 0.5)/float(auroraSteps); // 0 the lower edge, 1 the top
  vec2 at = dir.xz*((1.0 + 0.85*f)/(dir.y + 0.16));
  // A slow swirl of the ground plan, so no edge stays straight.
  vec2 q = at + (vec2(skyNoise(at*0.62 + vec2(time*0.110, time*0.031)), skyNoise(at*0.62 + vec2(5.2 - time*0.043, -time*0.095))) - 0.5)*1.5;
  // Ribbons follow the middle contour of a noise field.
  float ridge = 1.0 - abs(skyFbm2(q*0.85 + vec2(-time*0.065, time*0.038))*2.0 - 1.0);
  float ribbon = pow(ridge, mix(5.0, 15.0, open_));
  // Patches come and go along them, and some glow on their own.
  float patches = smoothstep(0.40, 0.66, skyNoise(q*0.42 + vec2(time*0.085, 3.1 + time*0.027)));
  float blot = smoothstep(0.68, 0.86, skyNoise(q*1.25 + vec2(8.0 + time*0.060, -time*0.150)));
  float density = ribbon*(0.12 + 1.45*patches) + blot*patches*0.30;
  if (density < 0.004) continue;
  float rays = 1.0 + (skyNoise(q*9.0 + vec2(time*0.45, -time*0.28)) - 0.5)*1.3*open_;
  // Waves of light run along the folds.
  float surge = 0.35 + 1.30*smoothstep(0.20, 0.80, skyNoise(q*1.1 + vec2(-time*0.42, time*0.23)));
  float height = smoothstep(0.0, 0.07, f)*exp(-f*3.3);
  float crown = smoothstep(0.18, 0.75, f)*(1.0 - smoothstep(0.75, 1.0, f));
  vec3 tone = mix(low, high, smoothstep(0.22, 0.70, f));
  vec3 fringe = vec3(0.10, 0.55, 0.80)*smoothstep(0.0, 0.03, f)*(1.0 - smoothstep(0.03, 0.12, f))*blot;
  sum += (tone*(height + crown*0.34) + fringe*0.5)*density*rays*surge;
 }
 sum *= 7.2/float(auroraSteps);
 // Roll off the brightest folds without washing their colour out.
 float peak = max(max(sum.r, sum.g), max(sum.b, 0.0001));
 return sum*((1.0 - exp(-peak*1.35))/peak);
}

vec3 paintedSky(vec3 ray) {
 vec3 dir = normalize(ray);
 vec3 zenith = gx.projector[0].rgb, horizon = gx.projector[1].rgb, glow = gx.projector[2].rgb;
 float stars = gx.projector[0].a, overcast = gx.projector[1].a, time = gx.projector[2].a;
 vec3 sun = gx.projector[3].xyz;
 float aurora = max(stars - 1.0, 0.0); // the stars channel carries it above one
 stars = min(stars, 1.0);
 float disc = gx.projector[3].w; // angular radius of the sun or moon
 float high = clamp(dir.y, 0.0, 1.0);
 vec3 c = mix(horizon, zenith, pow(high, 0.55));
 // Warm air gathers along the horizon on the sun's side.
 float toward = max(dot(dir, sun), 0.0);
 c = mix(c, glow, pow(toward, 6.0)*0.18*(1.0 - high) + pow(toward, 160.0)*0.25);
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
  float cloudy = skyFbm(plane*5.0 + 17.0);
  float rise = smoothstep(0.02, 0.30, dir.y);
  c += vec3(0.055, 0.060, 0.120)*band*cloudy*cloudy*1.8*rise;
  vec2 fine = plane*520.0;
  float seed = skyHash(floor(fine) + 3.0);
  float dot1 = 1.0 - smoothstep(0.05, 0.32, length(fract(fine) - 0.5));
  c += vec3(0.62, 0.70, 0.95)*dot1*step(0.985 - 0.03*band, seed)*0.55*rise;
  glowing = aurora3(dir, time)*aurora*smoothstep(0.015, 0.20, dir.y);
  // Light spilling along the horizon under the display.
  c += vec3(0.0, 0.085, 0.075)*exp(-dir.y*9.0)*aurora*(0.55 + 0.45*skyNoise(plane*1.1 + time*0.02));
  c = skyGamma(clamp(skyLinear(c)*(1.0 - 0.35*min(dot(glowing, vec3(0.5)), 1.0)) + glowing, 0.0, 1.0));
 }
 float body = 1.0 - smoothstep(disc*0.85, disc, length(dir - sun));
 c = mix(c, glow*1.15 + 0.15, body);
 if (dir.y > 0.0) {
  vec2 at = dir.xz/(dir.y + 0.16);
  float shape = skyNoise(at*1.3 + time*0.008)*0.55 + skyNoise(at*3.1 - time*0.012)*0.3 + skyNoise(at*7.7 + time*0.02)*0.15;
  float cover = smoothstep(mix(0.52, 0.28, overcast), mix(0.82, 0.62, overcast), shape)*smoothstep(0.0, 0.18, dir.y);
  vec3 bright = mix(horizon, glow, 0.35 + 0.4*toward) + 0.03;
  vec3 shade = mix(zenith, horizon, 0.45);
  vec3 cloud = mix(bright, shade, smoothstep(0.55, 0.9, shape));
  float night = min(aurora, 1.0)*(1.0 - overcast);
  cloud = mix(cloud, zenith*0.55 + skyGamma(clamp(glowing*0.30, 0.0, 1.0))*0.6, night);
  c = mix(c, cloud, cover*mix(0.85, 0.45, night));
 }
 c = mix(c, vec3(dot(c, vec3(0.299, 0.587, 0.114))*0.85), overcast*0.75);
 // The lowest sky is the fog, so the far land melts into it.
 return mix(fogColor, c, smoothstep(-0.01, 0.14, dir.y));
}
