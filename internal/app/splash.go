package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// The opening picture, shown over the login screen as the original showed its
// own before it: it fades in on black, holds, and fades away to the login.
const (
	splashFadeIn  = .6
	splashHold    = 2.4
	splashFadeOut = .8
	splashTextID  = 12627
)

type splashView struct {
	art     *render.Texture
	elapsed float64
}

// ShowSplash starts the opening picture; data without it goes straight to the
// login.
func (a *App) ShowSplash() {
	a.splash = splashView{art: a.assets.Texture("interface/splash.png")}
}

// updateSplash advances the picture and reports whether it still covers the
// screen, taking the input. A click or a key skips to the fade.
func (a *App) updateSplash(in *platform.Input, dt float64) bool {
	s := &a.splash
	if s.art == nil {
		return false
	}
	if in.Clicked || in.RightPressed || len(in.Keys) > 0 || len(in.Chars) > 0 {
		s.elapsed = max(s.elapsed, splashFadeIn+splashHold)
	}
	// Loading stalls must not eat the picture.
	s.elapsed += min(dt, .05)
	if s.elapsed >= splashFadeIn+splashHold+splashFadeOut {
		s.art = nil
	}
	return s.art != nil
}

// splashAlpha returns the opacity of the black screen and of what is on it.
func splashAlpha(elapsed float64) (screen, content float32) {
	switch {
	case elapsed < splashFadeIn:
		return 1, float32(elapsed / splashFadeIn)
	case elapsed < splashFadeIn+splashHold:
		return 1, 1
	}
	left := float32(max(0, 1-(elapsed-splashFadeIn-splashHold)/splashFadeOut))
	return left, left
}

func (a *App) drawSplash(w, h int) {
	s := &a.splash
	if s.art == nil {
		return
	}
	screen, content := splashAlpha(s.elapsed)
	a.sprites.Draw(a.white, 0, 0, float32(w), float32(h), 0, 0, 1, 1, [4]float32{0, 0, 0, screen})
	const gap, line = 24, 16
	size := min(s.art.W, h-gap-line-32)
	x, y := (w-size)/2, (h-size-gap-line)/2
	a.sprites.Draw(s.art, float32(x), float32(y), float32(size), float32(size), 0, 0, 1, 1, [4]float32{1, 1, 1, content})
	text := ui.Tr(splashTextID)
	a.font.Draw(a.sprites, text, (w-a.font.Width(text))/2, y+size+gap, [4]float32{.86, .84, .80, content}, 0)
}
