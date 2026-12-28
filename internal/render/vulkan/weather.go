package vulkan

import (
	"encoding/binary"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render/shaders"
	vk "github.com/bbredesen/go-vk"
)

// Weather is the frame's rain or snow, laid out as the shader reads it: the
// camera basis and eye, then what falls, what has settled and the fog. Kind is
// 0 for clear, 1 for rain and 2 for snow. Near is the camera's near plane.
type Weather struct {
	Right     [3]float32
	TanHalf   float32
	Up        [3]float32
	Near      float32
	Forward   [3]float32
	Seconds   float32
	Eye       [3]float32
	Kind      float32
	Falling   float32
	Settled   float32
	Lightning float32
	keepMark  float32
	Haze      [3]float32
	HazeEnd   float32
	Far       float32    // the camera far plane
	Fog       float32    // volumetric fog amount; zero is off
	FogStart  float32    // distance from the eye where it begins
	FogRamp   float32    // further distance over which it eases in
	Sun       [3]float32 // towards the sun, for the light the fog scatters
}

const weatherBytes = 8 * 16

// SetWeather draws weather over the frame's 3D scene, before the interface.
var depthSample = colorAccess{vk.IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL, vk.PIPELINE_STAGE_2_FRAGMENT_SHADER_BIT, vk.ACCESS_2_SHADER_SAMPLED_READ_BIT}

func (f *Frame) SetWeather(w Weather) { f.weather = w }

func (f *Frame) weatherOn() bool { return f.weather.Kind > 0 || f.weather.Fog > 0 }

func (p *postEffects) initWeather() (err error) {
	t := p.target
	d := t.device
	p.weatherOutput, err = d.newAttachment(vk.Extent3D{Width: t.width, Height: t.height, Depth: 1}, colorFormat,
		vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT|vk.IMAGE_USAGE_TRANSFER_SRC_BIT, vk.IMAGE_ASPECT_COLOR_BIT)
	if err == nil {
		half := vk.Extent3D{Width: (t.width + 1) / 2, Height: (t.height + 1) / 2, Depth: 1}
		p.weatherLayer, err = d.newAttachment(half, colorFormat,
			vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT|vk.IMAGE_USAGE_SAMPLED_BIT, vk.IMAGE_ASPECT_COLOR_BIT)
	}
	if err == nil {
		p.weatherScreen, err = d.newScreenPassPush(2, 3, weatherBytes)
	}
	if err == nil {
		p.weatherFilter, err = p.weatherScreen.pipeline(shaders.WeatherFragmentSPIRV, colorFormat, vk.FORMAT_UNDEFINED, false)
	}
	// As with occlusion, the first pass writes the image the second reads, so
	// its set holds the scene in that place.
	for i, third := range []vk.ImageView{t.color.view, p.weatherLayer.view} {
		if err != nil {
			break
		}
		p.weatherInput[i], err = p.weatherScreen.newInput(t.color.view)
		if err != nil {
			break
		}
		for binding, view := range []vk.ImageView{t.depth.view, third} {
			vk.UpdateDescriptorSets(d.logical, []vk.WriteDescriptorSet{{
				DstSet: p.weatherInput[i], DstBinding: uint32(binding + 1), DescriptorType: vk.DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER,
				PImageInfo: []vk.DescriptorImageInfo{{
					Sampler: p.weatherScreen.sampler, ImageView: view, ImageLayout: depthSample.layout,
				}},
			}}, nil)
		}
	}
	return err
}

func (p *postEffects) weather(cmd vk.CommandBuffer, w Weather) {
	t := p.target
	var data [weatherBytes]byte
	values := [32]float32{
		w.Right[0], w.Right[1], w.Right[2], w.TanHalf,
		w.Up[0], w.Up[1], w.Up[2], w.Near,
		w.Forward[0], w.Forward[1], w.Forward[2], w.Seconds,
		w.Eye[0], w.Eye[1], w.Eye[2], w.Kind,
		w.Falling, w.Settled, w.Lightning, w.keepMark,
		w.Haze[0], w.Haze[1], w.Haze[2], w.HazeEnd,
		w.Far, 0, w.FogRamp, w.Fog,
		w.Sun[0], w.Sun[1], w.Sun[2], w.FogStart,
	}
	for i, v := range values {
		binary.NativeEndian.PutUint32(data[i*4:], math.Float32bits(v))
	}
	vk.CmdEndRendering(cmd)
	transitionColor(cmd, t.color.image, colorTarget, colorSample)
	transitionDepth(cmd, t.depth.image, depthTarget, depthSample)
	for mode, out := range []attachment{p.weatherLayer, p.weatherOutput} {
		width, height := t.width, t.height
		if mode == 0 {
			width, height = (width+1)/2, (height+1)/2
		}
		binary.NativeEndian.PutUint32(data[25*4:], math.Float32bits(float32(mode)))
		transitionColor(cmd, out.image, colorUndefined, colorTarget)
		beginColor(cmd, out.view, width, height)
		viewport(cmd, width, height)
		vk.CmdBindPipeline(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, p.weatherFilter)
		vk.CmdBindDescriptorSets(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, p.weatherScreen.layout, 0, []vk.DescriptorSet{p.weatherInput[mode]}, nil)
		vk.CmdPushConstants(cmd, p.weatherScreen.layout, vk.SHADER_STAGE_FRAGMENT_BIT, 0, data[:])
		vk.CmdDraw(cmd, 3, 1, 0, 0)
		vk.CmdEndRendering(cmd)
		if mode == 0 {
			transitionColor(cmd, out.image, colorTarget, colorSample)
		}
	}
	transitionDepth(cmd, t.depth.image, depthSample, depthTarget)
	copyPostColor(cmd, t, p.weatherOutput)
	t.resume(cmd)
}
