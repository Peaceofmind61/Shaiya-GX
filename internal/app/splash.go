package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// The opening picture, shown over the login screen as the original showed its
// own before it: four seconds that fade in on black, hold, and fade away to the
// login. Resting the pointer on the invitation holds it.
const (
	splashFadeIn  = .6
	splashHold    = 2.6
	splashFadeOut = .8

	splashTextID, splashInviteID = 12627, 12628
	// The project's invitation, as published in the README.
	splashInviteURL = "https://discord.gg/RnMrMPdBbY"
)

type splashView struct {
	art     *render.Texture
	elapsed float64
	clock   float64                  // runs on while the picture is held
	invite  struct{ x, y, w, h int } // where the invitation was last drawn
	hover   bool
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
	mx, my := in.MouseX, in.MouseY
	if scale := a.uiScale(a.physW, a.physH); a.physH > 0 && scale < 1 {
		mx, my = int(float64(mx)/scale), int(float64(my)/scale)
	}
	r := s.invite
	s.hover = mx >= r.x && mx < r.x+r.w && my >= r.y && my < r.y+r.h
	switch {
	case s.hover && in.Clicked:
		if err := platform.OpenURL(splashInviteURL); err != nil {
			clientlog.Warnf("open %s: %v", splashInviteURL, err)
		}
	case in.Clicked || in.RightPressed || len(in.Keys) > 0 || len(in.Chars) > 0:
		s.elapsed = max(s.elapsed, splashFadeIn+splashHold)
	}
	// Loading stalls must not eat the picture.
	s.clock += min(dt, .05)
	if !s.hover || s.elapsed < splashFadeIn || s.elapsed >= splashFadeIn+splashHold {
		s.elapsed += min(dt, .05)
	}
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
	f := a.splashFont
	const gap, line = 24, 34
	size := min(s.art.H, h-gap-2*line-32)
	k := float32(size) / float32(s.art.H)
	width := float32(s.art.W) * k
	x, y := (float32(w)-width)/2, (h-size-gap-2*line)/2
	a.sprites.Draw(s.art, x, float32(y), width, float32(size), 0, 0, 1, 1, [4]float32{1, 1, 1, content})
	a.drawSplashAnimation(x, float32(y), k, s.clock, content)
	y += size + gap
	text := ui.Tr(splashTextID)
	f.Draw(a.sprites, text, (w-f.Width(text))/2, y, [4]float32{.86, .84, .80, content}, 0)

	invite := ui.Tr(splashInviteID)
	linkW := f.Width(invite)
	s.invite.x, s.invite.y, s.invite.w, s.invite.h = (w-linkW)/2, y+line, linkW, line
	tint := [4]float32{.55, .65, 1, content}
	if s.hover {
		tint = [4]float32{.80, .86, 1, content}
	}
	f.Draw(a.sprites, invite, s.invite.x, s.invite.y, tint, 0)
	a.sprites.Draw(a.white, float32(s.invite.x), float32(s.invite.y+line-6), float32(linkW), 1, 0, 0, 1, 1, tint)
}
