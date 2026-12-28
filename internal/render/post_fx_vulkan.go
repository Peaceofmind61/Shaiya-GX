package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"math"
)

func lightRect(c vulkan.NightLights, light vulkan.NightLight, width, height int32) (x, y, w, h int32, ok bool) {
	var v [3]float32
	for axis, basis := range [3][3]float32{c.Right, c.Up, c.Forward} {
		for i := range 3 {
			v[axis] += (light.Pos[i] - c.Eye[i]) * basis[i]
		}
	}
	r := light.Radius
	if v[2]+r <= c.Near {
		return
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
	for axis, size := range [2]int32{width, height} {
		px[0][axis] = int32(min(max((lo[axis]+1)/2, 0), 1) * float32(size))
		px[1][axis] = int32(math.Ceil(float64(min(max((hi[axis]+1)/2, 0), 1) * float32(size))))
	}
	if px[1][0] <= px[0][0] || px[1][1] <= px[0][1] {
		return
	}
	return px[0][0], px[0][1], px[1][0] - px[0][0], px[1][1] - px[0][1], true
}
