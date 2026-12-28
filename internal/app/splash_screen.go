package app

import "math"

// The animation laid over splash.png, in the picture's own pixels: the retro
// monitor's glass and the keyboard's row of lights.
const (
	crtX, crtY, crtW, crtH = 524, 268, 118, 134
	crtRow, crtRows        = 12, 11
	crtTyping              = 190 // pixels of code per second
)

// crtLine returns the indent and length of one line of the scrolling code; the
// same line always looks the same.
func crtLine(n int) (indent, length float32) {
	h := uint32(n+7) * 2654435761
	return float32(h>>28%3) * 10, 30 + float32(h>>12%60)
}

// drawSplashAnimation draws over the picture placed at (left, top) and scaled
// by k.
func (a *App) drawSplashAnimation(left, top, k float32, clock float64, alpha float32) {
	quad := func(x, y, w, h float32, c [4]float32) {
		c[3] *= alpha
		a.sprites.Draw(a.white, left+x*k, top+y*k, w*k, h*k, 0, 0, 1, 1, c)
	}
	flicker := float32(.92 + .08*math.Sin(clock*37))
	green := [4]float32{.30 * flicker, .95 * flicker, .55 * flicker, .9}

	// The code types itself, a few lines already there, and scrolls up.
	typed := float32(clock)*crtTyping + 4*80
	line := 0
	for _, length := crtLine(line); typed >= length; _, length = crtLine(line) {
		typed -= length
		line++
	}
	first := max(0, line-crtRows+1)
	for n := first; n <= line; n++ {
		indent, length := crtLine(n)
		if n == line {
			length = typed
		}
		y := float32(crtY + 2 + (n-first)*crtRow)
		// Words: runs of the line with gaps between them.
		for x := float32(0); x < length; x += 22 {
			quad(crtX+indent+x, y+3, min(17, length-x), 4, green)
		}
		if n == line && math.Mod(clock, .5) < .3 {
			quad(crtX+indent+length+2, y+1, 6, 8, green)
		}
	}
	// Scanlines and a slow bright band sweeping down the tube.
	for y := float32(0); y < crtH; y += 3 {
		quad(crtX, crtY+y, crtW, 1, [4]float32{0, 0, 0, .28})
	}
	band := float32(math.Mod(clock*70, crtH-10))
	quad(crtX, crtY+band, crtW, 10, [4]float32{.3, 1, .6, .07})

	// A wave of light runs along the keys.
	const keys = 22
	for i := range keys {
		t := float32(i) / (keys - 1)
		glow := float32(math.Pow(.5+.5*math.Sin(clock*5-float64(t)*7), 4))
		x, y := 222+296*t, 497-17*t
		quad(x-4, y-3, 11, 7, [4]float32{.1, .9, 1, .16 * glow})
		quad(x-1, y-1, 5, 3, [4]float32{.7, 1, 1, .75 * glow})
	}
}
