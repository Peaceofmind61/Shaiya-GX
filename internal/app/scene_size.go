package app

// antialiasSamples is the single GX antialiasing mode: MSAA 4x, or the
// highest count below it that the GPU supports for the scene formats.
const antialiasSamples = 4

// renderScales are the 3D resolution scales of Details: 0 low, 1 medium,
// 2 high (full resolution).
var renderScales = [3]float64{.5, .75, 1}

func sceneSampleCount(supported []int) int {
	samples := 0
	for _, n := range supported {
		if n <= antialiasSamples {
			samples = max(samples, n)
		}
	}
	return samples
}

func scaledSize(w, h, details int) (int, int) {
	scale := renderScales[min(max(details, 0), len(renderScales)-1)]
	return max(1, int(float64(w)*scale+.5)), max(1, int(float64(h)*scale+.5))
}
