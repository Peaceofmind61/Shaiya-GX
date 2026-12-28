package shaders

import _ "embed"

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o fullscreen.vert.spv fullscreen.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o glow.frag.spv glow.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o tone.frag.spv tone.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o ambient_occlusion.frag.spv ambient_occlusion.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o sun_rays.frag.spv sun_rays.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o night_lights.frag.spv night_lights.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o weather.frag.spv weather.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o fxaa.frag.spv fxaa.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o temporal.frag.spv temporal.frag

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -o distortion.frag.spv distortion.frag

//go:embed distortion.frag.spv
var DistortionFragmentSPIRV []byte

//go:embed fullscreen.vert.spv
var FullscreenVertexSPIRV []byte

//go:embed glow.frag.spv
var GlowFragmentSPIRV []byte

//go:embed tone.frag.spv
var ToneFragmentSPIRV []byte

//go:embed ambient_occlusion.frag.spv
var AmbientOcclusionFragmentSPIRV []byte

//go:embed sun_rays.frag.spv
var SunRaysFragmentSPIRV []byte

//go:embed night_lights.frag.spv
var NightLightsFragmentSPIRV []byte

//go:embed weather.frag.spv
var WeatherFragmentSPIRV []byte

//go:embed fxaa.frag.spv
var FXAAFragmentSPIRV []byte

//go:embed temporal.frag.spv
var TemporalFragmentSPIRV []byte

func BrightnessExponent(level int) float32 {
	factor := 1 + float32(min(4, max(0, level))-2)*.15
	return 1 / factor
}
