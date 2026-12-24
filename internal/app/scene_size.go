package app

// antialiasSamples is the single GX antialiasing mode: MSAA 4x, or the
// highest count below it that the GPU supports for the scene formats.
const antialiasSamples = 4

func sceneSampleCount(supported []int) int {
	samples := 0
	for _, n := range supported {
		if n <= antialiasSamples {
			samples = max(samples, n)
		}
	}
	return samples
}
