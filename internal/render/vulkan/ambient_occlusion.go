package vulkan

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render/shaders"
	vk "github.com/bbredesen/go-vk"
)

var depthSample = colorAccess{vk.IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL, vk.PIPELINE_STAGE_2_FRAGMENT_SHADER_BIT, vk.ACCESS_2_SHADER_SAMPLED_READ_BIT}

// SetAmbientOcclusion shades the 3D scene before the interface is drawn. near
// and fovY describe the frame's camera, which turns depth back into positions; a
// zero near plane turns the pass off.
func (f *Frame) SetAmbientOcclusion(near, fovY float32) {
	f.occlusionNear, f.occlusionTan = near, float32(math.Tan(float64(fovY)/2))
}

func (p *postEffects) initOcclusion() (err error) {
	t := p.target
	d := t.device
	size := vk.Extent3D{Width: t.width, Height: t.height, Depth: 1}
	p.occlusionOutput, err = d.newAttachment(size, colorFormat,
		vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT|vk.IMAGE_USAGE_TRANSFER_SRC_BIT, vk.IMAGE_ASPECT_COLOR_BIT)
	if err == nil {
		half := vk.Extent3D{Width: (t.width + 1) / 2, Height: (t.height + 1) / 2, Depth: 1}
		p.occlusion, err = d.newAttachment(half, colorFormat,
			vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT|vk.IMAGE_USAGE_SAMPLED_BIT, vk.IMAGE_ASPECT_COLOR_BIT)
	}
	if err == nil {
		p.occlusionScreen, err = d.newScreenPassBindings(2, 3)
	}
	if err == nil {
		p.occlusionFilter, err = p.occlusionScreen.pipeline(shaders.AmbientOcclusionFragmentSPIRV, colorFormat, vk.FORMAT_UNDEFINED, false)
	}
	// The occlusion pass writes the image the second set reads, so the first
	// set holds the scene in that place.
	for i, third := range []vk.ImageView{t.color.view, p.occlusion.view} {
		if err != nil {
			break
		}
		p.occlusionInput[i], err = p.occlusionScreen.newInput(t.color.view)
		if err != nil {
			break
		}
		for binding, view := range []vk.ImageView{t.depth.view, third} {
			vk.UpdateDescriptorSets(d.logical, []vk.WriteDescriptorSet{{
				DstSet: p.occlusionInput[i], DstBinding: uint32(binding + 1), DescriptorType: vk.DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER,
				PImageInfo: []vk.DescriptorImageInfo{{
					Sampler: p.occlusionScreen.sampler, ImageView: view, ImageLayout: depthSample.layout,
				}},
			}}, nil)
		}
	}
	return err
}

func (p *postEffects) ambientOcclusion(cmd vk.CommandBuffer, near, tanHalf float32) {
	t := p.target
	vk.CmdEndRendering(cmd)
	transitionColor(cmd, t.color.image, colorTarget, colorSample)
	transitionDepth(cmd, t.depth.image, depthTarget, depthSample)
	for mode, out := range []attachment{p.occlusion, p.occlusionOutput} {
		transitionColor(cmd, out.image, colorUndefined, colorTarget)
		w, h := t.width, t.height
		if mode == 0 {
			w, h = (w+1)/2, (h+1)/2
		}
		beginColor(cmd, out.view, w, h)
		p.occlusionScreen.draw(cmd, p.occlusionFilter, p.occlusionInput[mode], w, h,
			[3]uint32{math.Float32bits(near), math.Float32bits(tanHalf), uint32(mode)})
		vk.CmdEndRendering(cmd)
		if mode == 0 {
			transitionColor(cmd, p.occlusion.image, colorTarget, colorSample)
		}
	}
	transitionDepth(cmd, t.depth.image, depthSample, depthTarget)
	copyPostColor(cmd, t, p.occlusionOutput)
	t.resume(cmd)
}
