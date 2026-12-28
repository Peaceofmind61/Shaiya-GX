package glshaders

import _ "embed"

//go:embed fullscreen.vert
var FullscreenVertex string

//go:embed glow.frag
var GlowFragment string

//go:embed tone.frag
var ToneFragment string

//go:embed fxaa.frag
var FXAAFragment string

//go:embed temporal.frag
var TemporalFragment string

func BrightnessExponent(level int) float32 {
	factor := 1 + float32(min(4, max(0, level))-2)*.15
	return 1 / factor
}

// The screen-space GX Effects share their sources with the Vulkan renderer;
// keep these copies identical to ../shaders (see sync_test.go in this folder).

//go:embed ambient_occlusion.frag
var AmbientOcclusionFragment string

//go:embed weather.frag
var WeatherFragment string

//go:embed sun_rays.frag
var SunRaysFragment string

//go:embed night_lights.frag
var NightLightsFragment string

//go:embed sun_shadow.frag
var SunShadowFragment string
