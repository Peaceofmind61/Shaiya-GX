package vulkan

import (
	"encoding/binary"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render/shaders"
	vk "github.com/bbredesen/go-vk"
)

// SunRays places the light shafts of a frame.
type SunRays struct {
	X, Y     float32    // the sun on the screen, 0..1; it may lie outside
	Color    [3]float32 // light
	Strength float32    // zero is off
}

// SetSunRays draws shafts of light over the 3D scene before the interface.
func (f *Frame) SetSunRays(r SunRays) { f.rays = r }

func (p *postEffects) initRays() (err error) {
	t := p.target
	d := t.device
	p.raysOutput, err = d.newAttachment(vk.Extent3D{Width: t.width, Height: t.height, Depth: 1}, colorFormat,
		vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT|vk.IMAGE_USAGE_TRANSFER_SRC_BIT, vk.IMAGE_ASPECT_COLOR_BIT)
	if err == nil {
		small := vk.Extent3D{Width: (t.width + 3) / 4, Height: (t.height + 3) / 4, Depth: 1}
		p.rays, err = d.newAttachment(small, colorFormat,
			vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT|vk.IMAGE_USAGE_SAMPLED_BIT, vk.IMAGE_ASPECT_COLOR_BIT)
	}
	if err == nil {
		p.raysScreen, err = d.newScreenPassPush(2, 3, 32)
	}
	if err == nil {
		p.raysFilter, err = p.raysScreen.pipeline(shaders.SunRaysFragmentSPIRV, colorFormat, vk.FORMAT_UNDEFINED, false)
	}
	// As with occlusion, the first pass writes the image the second reads, so
	// its set holds the scene in that place.
	for i, third := range []vk.ImageView{t.color.view, p.rays.view} {
		if err != nil {
			break
		}
		p.raysInput[i], err = p.raysScreen.newInput(t.color.view)
		if err != nil {
			break
		}
		for binding, view := range []vk.ImageView{t.depth.view, third} {
			vk.UpdateDescriptorSets(d.logical, []vk.WriteDescriptorSet{{
				DstSet: p.raysInput[i], DstBinding: uint32(binding + 1), DescriptorType: vk.DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER,
				PImageInfo: []vk.DescriptorImageInfo{{
					Sampler: p.raysScreen.sampler, ImageView: view, ImageLayout: depthSample.layout,
				}},
			}}, nil)
		}
	}
	return err
}

func (p *postEffects) sunRays(cmd vk.CommandBuffer, r SunRays) {
	t := p.target
	vk.CmdEndRendering(cmd)
	transitionColor(cmd, t.color.image, colorTarget, colorSample)
	transitionDepth(cmd, t.depth.image, depthTarget, depthSample)
	var data [32]byte
	for i, v := range [8]float32{r.X, r.Y, r.Strength, 0, r.Color[0], r.Color[1], r.Color[2], float32(t.width) / float32(t.height)} {
		binary.NativeEndian.PutUint32(data[i*4:], math.Float32bits(v))
	}
	for mode, out := range []attachment{p.rays, p.raysOutput} {
		width, height := t.width, t.height
		if mode == 0 {
			width, height = (width+3)/4, (height+3)/4
		}
		binary.NativeEndian.PutUint32(data[3*4:], math.Float32bits(float32(mode)))
		transitionColor(cmd, out.image, colorUndefined, colorTarget)
		beginColor(cmd, out.view, width, height)
		viewport(cmd, width, height)
		vk.CmdBindPipeline(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, p.raysFilter)
		vk.CmdBindDescriptorSets(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, p.raysScreen.layout, 0, []vk.DescriptorSet{p.raysInput[mode]}, nil)
		vk.CmdPushConstants(cmd, p.raysScreen.layout, vk.SHADER_STAGE_FRAGMENT_BIT, 0, data[:])
		vk.CmdDraw(cmd, 3, 1, 0, 0)
		vk.CmdEndRendering(cmd)
		if mode == 0 {
			transitionColor(cmd, out.image, colorTarget, colorSample)
		}
	}
	transitionDepth(cmd, t.depth.image, depthSample, depthTarget)
	copyPostColor(cmd, t, p.raysOutput)
	t.resume(cmd)
}
