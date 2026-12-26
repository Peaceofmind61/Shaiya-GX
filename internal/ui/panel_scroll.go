package ui

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// The 0x52c430 scrollbar: 13x19 arrow hit areas and a thumb that shrinks with
// the rows out of view (0x52ad90).
type panelScroll struct {
	texture      *render.Texture
	x, y, height int
	arrows       [2]Button
	dragging     bool
	grab         int
}

func newPanelScroll(texture *render.Texture, x, y, height int) panelScroll {
	p := panelScroll{texture: texture, x: x, y: y, height: height}
	for i := range p.arrows {
		p.arrows[i] = scrollbarArrow(texture, i)
		p.arrows[i].OffX, p.arrows[i].OffY = x, y+i*(height-scrollbarArrowHitH)
	}
	return p
}

const (
	scrollbarHitW      = 13
	scrollbarArrowHitH = 19
	scrollbarCapH      = 4
	scrollbarRowStep   = 4 // track pixels the thumb loses per hidden row

	// With nothing to scroll the whole bar stays, faded (0x52b947).
	scrollbarIdleAlpha = .6
)

func scrollbarArrow(texture *render.Texture, direction int) Button {
	b := Button{Tex: texture, DrawW: 16, DrawH: 32, HitW: scrollbarHitW, HitH: scrollbarArrowHitH}
	// Columns: normal, hover, pressed. A disabled arrow keeps the normal one.
	for state, col := range [...]int{0, 1, 2, 1, 0} {
		b.UV[state] = UV{float32(col) / 8, float32(direction) / 2, float32(col+1) / 8, float32(direction+1) / 2}
	}
	return b
}

// scrollThumbHeight follows 0x52ad90: the track less four pixels per hidden
// row, never under a fifth of it. The chat names a pixel minimum instead and
// drops the thumb when its track cannot hold that.
func scrollThumbHeight(track, hidden, minimum int) int {
	track = max(0, track)
	if hidden <= 0 {
		return track
	}
	h := track - hidden*scrollbarRowStep
	if minimum > 0 {
		if h = max(h, minimum); h > track {
			return 0
		}
		return h
	}
	return max(h, int(float32(track)*.2))
}

// drawScrollbarThumb stacks the atlas cap, its stretched row and its base.
func drawScrollbarThumb(s render.QuadDrawer, texture *render.Texture, x, y, height int, tint [4]float32) {
	const (
		u     = 48.0 / 128
		baseU = 64.0 / 128
		width = scrollbarHitW / 128.0
		capV  = scrollbarCapH / 64.0
		bodyV = 32.5 / 64
	)
	top := min(scrollbarCapH, height/2)
	base := min(scrollbarCapH, height-top)
	quad := func(y, h int, u, v0, v1 float32) {
		if h > 0 {
			s.Draw(texture, float32(x), float32(y), scrollbarHitW, float32(h), u, v0, u+width, v1, tint)
		}
	}
	quad(y, top, u, 0, capV)
	quad(y+top, height-top-base, u, bodyV, bodyV)
	quad(y+height-base, base, baseU, 0, capV)
}

func drawScrollbarArrow(s render.QuadDrawer, b *Button, tint [4]float32) {
	if b.Tex == nil {
		return
	}
	state := b.state
	if b.Disabled {
		state = StateDisabled
		tint[3] *= scrollbarIdleAlpha
	}
	uv := b.UV[state]
	s.Draw(b.Tex, float32(b.X()), float32(b.Y()), float32(b.DrawW), float32(b.DrawH), uv.U0, uv.V0, uv.U1, uv.V1, tint)
}

// track is the run between the two arrows.
func (p *panelScroll) track() int { return max(0, p.height-2*scrollbarArrowHitH) }

func (p *panelScroll) Update(in *platform.Input, x, y, count, visible, offset int) int {
	last := max(0, count-visible)
	offset = max(0, min(last, offset))
	for i := range p.arrows {
		b := &p.arrows[i]
		b.OriginX, b.OriginY = x, y
		b.Disabled = last == 0
		if b.Update(in) {
			offset = max(0, min(last, offset+2*i-1))
		}
	}
	track := p.track()
	height := scrollThumbHeight(track, last, 0)
	travel := max(1, track-height)
	top := y + p.y + scrollbarArrowHitH
	thumb := top
	if last > 0 {
		thumb += offset * travel / last
	}
	if in.Pressed && last > 0 && in.MouseX >= x+p.x && in.MouseX < x+p.x+scrollbarHitW && in.MouseY >= top && in.MouseY < top+track {
		p.dragging = true
		p.grab = height / 2
		if in.MouseY >= thumb && in.MouseY < thumb+height {
			p.grab = in.MouseY - thumb
		}
	}
	if p.dragging && (in.MouseDown || in.Pressed) {
		offset = max(0, min(last, (in.MouseY-top-p.grab)*last/travel))
	}
	if !in.MouseDown && !in.Pressed {
		p.dragging = false
	}
	return offset
}
func (p *panelScroll) Draw(s render.QuadDrawer, x, y, count, visible, offset int) {
	for i := range p.arrows {
		b := &p.arrows[i]
		b.OriginX, b.OriginY = x, y
		b.Disabled = count <= visible
		drawScrollbarArrow(s, b, white)
	}
	if p.texture != nil {
		drawPanelThumb(s, p.texture, x+p.x, y+p.y+scrollbarArrowHitH, p.track(), count-visible, offset)
	}
}

// drawPanelThumb places the thumb in the track starting at top.
func drawPanelThumb(s render.QuadDrawer, texture *render.Texture, x, top, track, hidden, offset int) {
	height := scrollThumbHeight(track, hidden, 0)
	tint := white
	if hidden <= 0 {
		tint[3] = scrollbarIdleAlpha
	} else {
		top += max(0, min(hidden, offset)) * (track - height) / hidden
	}
	drawScrollbarThumb(s, texture, x, top, height, tint)
}
