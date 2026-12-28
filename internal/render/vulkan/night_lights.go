package vulkan

import (
	"encoding/binary"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render/shaders"
	vk "github.com/bbredesen/go-vk"
)

// NightLight is one point of coloured light.
type NightLight struct {
	Pos    [3]float32
	Radius float32
	Color  [3]float32 // already scaled by the hour
}

// NightLights is what the light pass needs for a frame.
type NightLights struct {
	Right, Up, Forward, Eye [3]float32 // camera basis and position
	TanHalfY, Near, Far     float32
	Lights                  []NightLight
}

// SetNightLights lights the 3D scene around the given points. The slice must
// stay untouched until the frame has been recorded.
func (f *Frame) SetNightLights(l NightLights) { f.lights = l }

func (p *postEffects) initLights() (err error) {
	t := p.target
	d := t.device
	p.lightOutput, err = d.newAttachment(vk.Extent3D{Width: t.width, Height: t.height, Depth: 1}, colorFormat,
		vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT|vk.IMAGE_USAGE_TRANSFER_SRC_BIT|vk.IMAGE_USAGE_TRANSFER_DST_BIT, vk.IMAGE_ASPECT_COLOR_BIT)
	if err == nil {
		half := vk.Extent3D{Width: (t.width + 1) / 2, Height: (t.height + 1) / 2, Depth: 1}
		p.lightLayer, err = d.newAttachment(half, colorFormat,
			vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT|vk.IMAGE_USAGE_SAMPLED_BIT, vk.IMAGE_ASPECT_COLOR_BIT)
	}
	if err == nil {
		p.lightScreen, err = d.newScreenPassPush(2, 3, 96)
	}
	if err == nil {
		p.lightFilter, err = p.lightScreen.pipeline(shaders.NightLightsFragmentSPIRV, colorFormat, vk.FORMAT_UNDEFINED, true)
	}
	// The first pass writes the image the second reads, so its set holds the
	// scene in that place.
	for i, third := range []vk.ImageView{t.color.view, p.lightLayer.view} {
		if err != nil {
			break
		}
		p.lightInput[i], err = p.lightScreen.newInput(t.color.view)
		if err != nil {
			break
		}
		for binding, view := range []vk.ImageView{t.depth.view, third} {
			vk.UpdateDescriptorSets(d.logical, []vk.WriteDescriptorSet{{
				DstSet: p.lightInput[i], DstBinding: uint32(binding + 1), DescriptorType: vk.DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER,
				PImageInfo: []vk.DescriptorImageInfo{{
					Sampler: p.lightScreen.sampler, ImageView: view, ImageLayout: depthSample.layout,
				}},
			}}, nil)
		}
	}
	return err
}

// lightRect is the part of a width x height target a light can reach.
func lightRect(c NightLights, light NightLight, width, height uint32) (vk.Rect2D, bool) {
	var v [3]float32
	for axis, basis := range [3][3]float32{c.Right, c.Up, c.Forward} {
		for i := range 3 {
			v[axis] += (light.Pos[i] - c.Eye[i]) * basis[i]
		}
	}
	r := light.Radius
	if v[2]+r <= c.Near {
		return vk.Rect2D{}, false
	}
	lo, hi := [2]float32{-1, -1}, [2]float32{1, 1}
	if z0 := v[2] - r; z0 > c.Near {
		tan := [2]float32{c.TanHalfY * float32(width) / float32(height), c.TanHalfY}
		for axis := range 2 {
			a, b := v[axis]-r, v[axis]+r
			lo[axis] = min(a/z0, a/(v[2]+r)) / tan[axis]
			hi[axis] = max(b/z0, b/(v[2]+r)) / tan[axis]
		}
	}
	var px [2][2]int32
	for axis, size := range [2]uint32{width, height} {
		px[0][axis] = int32(min(max((lo[axis]+1)/2, 0), 1) * float32(size))
		px[1][axis] = int32(math.Ceil(float64(min(max((hi[axis]+1)/2, 0), 1) * float32(size))))
	}
	if px[1][0] <= px[0][0] || px[1][1] <= px[0][1] {
		return vk.Rect2D{}, false
	}
	return vk.Rect2D{
		Offset: vk.Offset2D{X: px[0][0], Y: px[0][1]},
		Extent: vk.Extent2D{Width: uint32(px[1][0] - px[0][0]), Height: uint32(px[1][1] - px[0][1])},
	}, true
}

func (p *postEffects) nightLights(cmd vk.CommandBuffer, c NightLights) {
	t := p.target
	vk.CmdEndRendering(cmd)
	transitionColor(cmd, t.color.image, colorTarget, colorSample)
	transitionDepth(cmd, t.depth.image, depthTarget, depthSample)

	var data [96]byte
	push := func(values [24]float32) {
		for i, v := range values {
			binary.NativeEndian.PutUint32(data[i*4:], math.Float32bits(v))
		}
		vk.CmdPushConstants(cmd, p.lightScreen.layout, vk.SHADER_STAGE_FRAGMENT_BIT, 0, data[:])
	}
	values := func(l NightLight, mode float32) [24]float32 {
		return [24]float32{
			c.Right[0], c.Right[1], c.Right[2], c.TanHalfY * float32(t.width) / float32(t.height),
			c.Up[0], c.Up[1], c.Up[2], c.TanHalfY,
			c.Forward[0], c.Forward[1], c.Forward[2], c.Near,
			c.Eye[0], c.Eye[1], c.Eye[2], c.Far,
			l.Pos[0], l.Pos[1], l.Pos[2], l.Radius,
			l.Color[0], l.Color[1], l.Color[2], mode,
		}
	}
	begin := func(view vk.ImageView, width, height uint32, load vk.AttachmentLoadOp, set vk.DescriptorSet) {
		vk.CmdBeginRendering(cmd, &vk.RenderingInfo{
			RenderArea: vk.Rect2D{Extent: vk.Extent2D{Width: width, Height: height}}, LayerCount: 1,
			PColorAttachments: []vk.RenderingAttachmentInfo{{
				ImageView: view, ImageLayout: vk.IMAGE_LAYOUT_COLOR_ATTACHMENT_OPTIMAL,
				LoadOp: load, StoreOp: vk.ATTACHMENT_STORE_OP_STORE,
			}},
		})
		viewport(cmd, width, height)
		vk.CmdBindPipeline(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, p.lightFilter)
		vk.CmdBindDescriptorSets(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, p.lightScreen.layout, 0, []vk.DescriptorSet{set}, nil)
	}

	// The lights add up in a cleared half resolution buffer.
	width, height := (t.width+1)/2, (t.height+1)/2
	transitionColor(cmd, p.lightLayer.image, colorUndefined, colorTarget)
	begin(p.lightLayer.view, width, height, vk.ATTACHMENT_LOAD_OP_CLEAR, p.lightInput[0])
	for _, l := range c.Lights {
		if rect, ok := lightRect(c, l, width, height); ok {
			vk.CmdSetScissor(cmd, 0, []vk.Rect2D{rect})
			push(values(l, 0))
			vk.CmdDraw(cmd, 3, 1, 0, 0)
		}
	}
	vk.CmdEndRendering(cmd)
	transitionColor(cmd, p.lightLayer.image, colorTarget, colorSample)

	// Over a copy of the scene, which keeps its alpha.
	transitionColor(cmd, t.color.image, colorSample, colorCopySrc)
	transitionColor(cmd, p.lightOutput.image, colorUndefined, colorCopyDst)
	layers := vk.ImageSubresourceLayers{AspectMask: vk.IMAGE_ASPECT_COLOR_BIT, LayerCount: 1}
	vk.CmdCopyImage(cmd, t.color.image, colorCopySrc.layout, p.lightOutput.image, colorCopyDst.layout, []vk.ImageCopy{{
		SrcSubresource: layers, DstSubresource: layers,
		Extent: vk.Extent3D{Width: t.width, Height: t.height, Depth: 1},
	}})
	transitionColor(cmd, t.color.image, colorCopySrc, colorSample)
	transitionColor(cmd, p.lightOutput.image, colorCopyDst, colorTarget)
	begin(p.lightOutput.view, t.width, t.height, vk.ATTACHMENT_LOAD_OP_LOAD, p.lightInput[1])
	push(values(NightLight{}, 1))
	vk.CmdDraw(cmd, 3, 1, 0, 0)
	vk.CmdEndRendering(cmd)

	transitionDepth(cmd, t.depth.image, depthSample, depthTarget)
	copyPostColor(cmd, t, p.lightOutput)
	t.resume(cmd)
}
