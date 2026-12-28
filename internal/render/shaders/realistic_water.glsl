// Rain on the water: rings spreading from where drops land, on two scales, each
// cell on its own clock. Returns the slope they add and, in z, a flash of the
// splash itself.
vec3 rainOnWater(vec2 spot, float clock) {
 vec3 total = vec3(0.0);
 for (int layer = 0; layer < 2; layer++) {
  float scale = layer == 0 ? 0.55 : 0.95;
  vec2 at = spot*scale + float(layer)*17.0;
  vec2 cell = floor(at);
  for (int i = 0; i < 2; i++) { // the cell and the one beside it, so rings cross cell borders
   vec2 c = cell + vec2(float(i), 0.0);
   float seed = fract(sin(dot(c, vec2(127.1, 311.7)))*43758.5453);
   float phase = fract(clock*(1.1 + 0.5*float(layer)) + seed*7.0);
   vec2 centre = c + vec2(fract(seed*13.7), fract(seed*91.3));
   vec2 away = at - centre;
   float r = length(away);
   float radius = phase*0.9;
   float band = r - radius;
   float fade = (1.0 - phase)*(1.0 - phase);
   float wave = sin(band*16.0)*exp(-band*band*26.0)*fade;
   total.xy += away/max(r, 0.001)*wave*0.9/scale;
   total.z += exp(-r*r*160.0)*(1.0 - smoothstep(0.0, 0.12, phase))*0.8; // the splash itself
  }
 }
 return total;
}

// GX water with broad traveling swells and shallow light focused by the waves.
vec4 realisticWater(vec2 spot, vec3 toEye, float depth, vec3 body, vec2 pattern, float clock, vec2 screen, float sunLit) {
 // Sky parameters come from GX's current dome. Their strength and colour
 // modulate the same two specular lobes used for sun and moon.
 float skyLevel = gx.projector[0].x;
 float astroStrength = gx.projector[0].y;
 vec3 astroColor = gx.projector[1].rgb;
 vec3 astroDirection = gx.projector[2].xyz;
 const vec3 shallowTint = vec3(0.82,0.94,0.99);
 vec3 deepTint = mix(vec3(0.009,0.026,0.039),vec3(0.029,0.25,0.46),skyLevel);
 clock *= 1.28;
 float distanceToEye = max(length(toEye),0.001);
 vec3 view = toEye/distanceToEye;
 float shore = smoothstep(0.0,0.35,depth);
 float detail = 1.0-smoothstep(23.0,47.0,distanceToEye);
 float sparkle = 1.0-smoothstep(10.0,26.0,distanceToEye);
 float swellFade = 1.0-0.65*smoothstep(24.0,420.0,distanceToEye);
 // Looking down there is little reflection to draw the waves, so the soft
 // swells alone read as paste: small ripples take over and are crestLight by slope.
 float above = smoothstep(0.25,0.75,view.y);
 // The raised camera sits well past the fine detail's range.
 float aboveDetail = above*(1.0-smoothstep(45.0,95.0,distanceToEye));
 const mat2 broadTurn = mat2(0.8,0.6,-0.6,0.8);
 const mat2 fineTurn = mat2(0.35,-0.937,0.937,0.35);

 // Slowly advect two finer wave layers through the broad swell.
 vec2 swell = texture(waterNormalB,broadTurn*spot*0.023 + clock*vec2(0.014,0.007)).xy - 0.5;
 vec2 warped = spot + swell*2.8;
 // Far from the eye only the broad shapes matter: the fine layers are not read.
 vec2 first = vec2(0.0), second = vec2(0.0);
 if (detail > 0.0 || aboveDetail > 0.0) {
  first = texture(waterNormalA,warped*0.081 + clock*vec2(0.031,-0.012)).xy - 0.5;
  second = texture(waterNormalB,fineTurn*warped*0.173 + clock*vec2(-0.017,0.022)).xy - 0.5;
 }
 vec2 ripple = vec2(0.0);
 if (aboveDetail > 0.0) {
  ripple = texture(waterNormalA,broadTurn*spot*0.19 + clock*vec2(-0.034,-0.021)).xy
         + texture(waterNormalB,fineTurn*spot*0.29 + clock*vec2(0.027,0.037)).xy - 1.0;
  ripple *= aboveDetail;
 }
 // A very long swell, so open water keeps its shape and its light at any range.
 vec2 vast = texture(waterNormalA,broadTurn*spot*0.0071 - clock*vec2(0.007,0.004)).xy - 0.5;
 float rain = gx.rain.x;
 vec3 drops = vec3(0.0);
 if (rain > 0.0 && detail > 0.0) drops = rainOnWater(spot, gx.rain.y)*rain*detail;
 // Rain also stirs the whole surface.
 vec2 slope = (swell*0.30*swellFade + vast*0.30)*(1.0 - 0.55*above)*(1.0 + 0.5*rain) + ((first*0.42 + second*0.33)*max(detail,aboveDetail) + ripple*0.28)*(1.0 + 0.4*rain) + drops.xy*1.3;
 vec3 normal = normalize(vec3(slope.x,1.0,slope.y));

 float incidence = clamp(view.y,0.0,1.0);
 float grazing = 1.0-incidence;
 float fresnel = grazing*grazing;
 fresnel *= fresnel*grazing;
 float path = depth/max(incidence,0.35);
 float fade = path/(path+3.7);
 float crest = dot(swell,vec2(0.8,0.6))*0.18*swellFade*(1.0 - 0.8*above);
 float reflectance = clamp((0.07 + 0.72*fresnel)*1.14 + crest,0.025,0.95)*shore;

 // Keep the cloud silhouette stable while the swells move its reflection.
 vec3 reflected = hasWaterReflection != 0
     ? texture(waterReflection,screen + ((first + second)*(0.003 + 0.009*above) + ripple*0.008)*shore*max(detail,aboveDetail)).rgb : fogColor;
 body *= min(1.0,0.28/max(dot(body,vec3(0.299,0.587,0.114)),0.001));
 vec3 water = mix(body,vec3(dot(body,vec3(0.299,0.587,0.114))),0.7);
 water = mix(water*vec3(0.52,0.91,0.86),deepTint,fade*0.80);
 water *= 1.0 - 0.35*above*smoothstep(0.3,0.85,fade); // deeper beds read darker

 // Narrow light bands cross where opposing slopes focus the light.
 float warp = swell.y*0.08;
 float crossingA = 1.0-smoothstep(0.016,0.095,abs(first.x + second.y + warp));
 float crossingB = 1.0-smoothstep(0.016,0.095,abs(first.y - second.x - warp));
 float focus = max(crossingA,crossingB);
 // GX's authored flipbook contributes the small mesh of surface ripples.
 vec2 grainUV = pattern + first*0.07;
 vec2 grainDX = dFdx(grainUV);
 vec2 grainDY = dFdy(grainUV);
 float grain = 0.0;
 if (detail > 0.0) {
  vec3 drawn = textureGrad(tex0,grainUV,grainDX,grainDY).rgb*tint.rgb;
  grain = clamp(dot(drawn,vec3(0.299,0.587,0.114))-0.32,-0.16,0.16)*detail*shore;
 }
 float bottomLight = focus*shore*(1.0-fade)*(1.0-fade)*detail*sunLit*0.82*skyLevel;
 water += vec3(0.19,0.26,0.21)*bottomLight;
 water *= 1.0 + grain*0.74;

 // The sun's road: the sky's light bounced off the swells towards the eye. A
 // low sun lines the reflections up along one long path that widens and
 // brightens with distance, with sparkles inside it where the small waves tip.
 float far_ = smoothstep(8.0,160.0,distanceToEye);
 vec3 bounced = reflect(-view,normal);
 float align = max(dot(bounced,astroDirection),0.0);
 float road = pow(align,mix(15.0,3.5,far_))*mix(0.42,0.72,far_);
 // A faint broad halo makes the road read as a cone opening towards the sun.
 float halo = pow(align,1.6)*0.13*far_;
 float sparkles = pow(align,mix(480.0,85.0,far_))*mix(1.2,1.8,far_);
 float low = 1.0 - smoothstep(0.35,0.9,astroDirection.y); // the lower the sun, the longer the road
 float glint = ((road + halo)*(0.45 + 0.55*low) + sparkles)*shore*sunLit*astroStrength;
 glint = clamp(glint,0.0,0.95);

 // The water takes the light: faces turned to the sun are brighter, the far side deeper.
 float sunFace = dot(normal,astroDirection);
 water *= 1.0 + (clamp(sunFace*1.6 - 0.15,-0.5,0.8))*0.32*sunLit*astroStrength;
 float absorption = mix(0.18 + 0.64*fade, 0.06 + 0.88*fade*fade, above)*shore*mix(0.45,1.0,skyLevel);
 // Seen from above, each ripple shows a crestLight face and a troughShade one, and the
 // steepest catch the sky.
 vec2 toLight = normalize(astroDirection.xz + vec2(0.3,0.2));
 float face = dot((first + second)*0.35 + ripple*0.55,toLight)*aboveDetail*shore;
 water *= 1.0 + clamp(face*0.6,-0.18,0.24);
 reflected *= 1.0 + clamp(face*0.4,-0.1,0.15);
 reflectance = clamp(reflectance + max(face,0.0)*0.1,0.0,0.95);
 float tintWeight = absorption*(1.0-reflectance);
 float alpha = tintWeight + reflectance;
 vec3 color = (water*tintWeight + reflected*reflectance)/max(alpha,0.001);
 color = mix(color,astroColor,glint);
 alpha += (1.0-alpha)*glint;
 if (hasWaterReflection != 0 && hasWaterNormals != 0) {
  // Refraction uses GX's existing regional copy of the opaque scene.
  vec2 bend = clamp(slope*0.009,vec2(-0.008),vec2(0.008))*shore;
  vec3 bed = texture(waterBackground,screen+bend).rgb;
  vec3 dye = mix(vec3(1.0),mix(shallowTint, mix(shallowTint,deepTint,0.72),fade),skyLevel);
  vec3 clearBed = bed*dye*(1.0 + bottomLight*0.40 + grain*0.74);
  vec3 transmitted = mix(clearBed,deepTint,fade*mix(0.20,0.78,skyLevel));
  color = mix(transmitted,reflected,reflectance);
  color = mix(color,astroColor,glint);
  alpha = shore;
 } else if (hasWaterReflection != 0) {
  // No copy of the scene: the bed shows through the blend. The same terms as
  // above, the bed's share kept as what the water lets through.
  vec3 dye = mix(vec3(1.0),mix(shallowTint, mix(shallowTint,deepTint,0.72),fade),skyLevel);
  float gain = dot(dye,vec3(0.3333))*(1.0 + bottomLight*0.40 + grain*0.74);
  float murk = fade*mix(0.20,0.78,skyLevel);
  float keep = min((1.0-murk)*(1.0-reflectance)*(1.0-glint)*gain,1.0);
  vec3 shown = (deepTint*murk*(1.0-reflectance) + reflected*reflectance)*(1.0-glint) + astroColor*glint;
  keep = 1.0 - shore*(1.0-keep);
  alpha = 1.0 - keep;
  color = shown*shore/max(alpha,0.001);
 }
 // The ripple faces go on top of the finished blend, so they read over a clear
 // bed as well as over deep water. Alpha carries both the light and the shade.
 float crestLight = smoothstep(0.05,0.42,face)*0.17;
 float troughShade = smoothstep(0.05,0.42,-face)*0.15;
 vec3 skyShine = mix(reflected,astroColor,0.35)*1.25 + vec3(0.05,0.08,0.10)*skyLevel;
 color = mix(color,skyShine,crestLight/max(crestLight+alpha*(1.0-crestLight),0.001));
 alpha += (1.0-alpha)*crestLight;
 color *= 1.0 - troughShade*min(alpha/max(alpha + (1.0-alpha)*troughShade,0.001),1.0);
 alpha += (1.0-alpha)*troughShade;
 // Foam follows the nearby shoreline in short patches.
 float washDepth = depth + dot(swell,vec2(0.48,0.26))*swellFade;
 float wash = 1.0-smoothstep(0.045,0.25,abs(washDepth-0.28));
 float breaks = smoothstep(-0.09,0.17,first.x + second.y + swell.x*0.55);
 float foam = wash*breaks*shore*detail;
 vec3 foamColor = mix(vec3(0.85,0.93,0.95),reflected,0.24);
 color = mix(color,foamColor,foam*0.40*mix(0.38,1.0,skyLevel));
 alpha = max(alpha,foam*0.48*skyLevel);
 return vec4(clamp(color,0.0,1.0),alpha);
}
