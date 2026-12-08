package ui

import (
	"fmt"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

const ExchangeWidth, ExchangeHeight = 200, 489

type ExchangePanel struct {
	Position           WindowPosition
	frame              *render.Texture
	confirm, ok, close Button
	decision, submit   *render.Texture
	duel               bool
}

func NewExchangePanel(t Textures) (*ExchangePanel, error) {
	return newExchangePanel(t, "change.png")
}
func NewDuelPanel(t Textures) (*ExchangePanel, error) {
	return newExchangePanel(t, "1on1_battle.png")
}
func newExchangePanel(t Textures, frame string) (*ExchangePanel, error) {
	ld := &loader{t: t}
	p := &ExchangePanel{frame: ld.get(frame), duel: frame == "1on1_battle.png"}
	states := [5]UV{{0, 0, .25, 1}, {.25, 0, .5, 1}, {.5, 0, .75, 1}, {.5, 0, .75, 1}, {.75, 0, 1, 1}}
	p.decision = ld.get("change_decision_button.png")
	if p.duel {
		p.confirm = Button{Tex: p.decision, OffX: 67, OffY: 210, DrawW: 128, DrawH: 32, HitW: 65, HitH: 26, UV: states}
	} else {
		// Trade (0x511400..0x511580): the own Confirm and OK buttons sit
		// under the own offer; the partner's states are drawn above.
		p.submit = ld.get("change_submit_button.png")
		p.confirm = Button{Tex: p.decision, OffX: 28, OffY: 446, DrawW: 128, DrawH: 32, HitW: 65, HitH: 27, UV: states}
		p.ok = Button{Tex: p.submit, OffX: 105, OffY: 446, DrawW: 128, DrawH: 32, HitW: 65, HitH: 27, UV: states}
	}
	p.close = nativeClose(ld.get("talk1_close_button.png"), 174, 5)
	return p, ld.err
}

// OwnSide is the cell row holding the player's own offer: the bottom one in
// the trade window (0x56cd35 fills it, drawn at +330), the top one for the
// duel wager.
func (p *ExchangePanel) OwnSide() int {
	if p.duel {
		return 0
	}
	return 1
}

// Hit returns the own offer cell under a point relative to the window.
func (p *ExchangePanel) Hit(x, y int) (int, bool) {
	for i := 0; i < 8; i++ {
		cx, cy, _ := ExchangeCell(p.OwnSide(), i)
		if x >= cx && x < cx+32 && y >= cy && y < cy+32 {
			return i, true
		}
	}
	return 0, false
}

// OwnMoneyY is the top of the own money field.
func (p *ExchangePanel) OwnMoneyY() int {
	if p.duel {
		return 175
	}
	return 175 + 237
}
func (p *ExchangePanel) Origin(w, h int) (int, int) {
	return p.Position.Origin(w, h, ExchangeWidth, ExchangeHeight, 32, min(82, max(0, h-ExchangeHeight)))
}
func ExchangeCell(side, index int) (int, int, bool) {
	if side < 0 || side > 1 || index < 0 || index >= 8 {
		return 0, 0, false
	}
	return 22 + (index%4)*40, 91 + (index/4)*40 + side*237, true
}
func ExchangeHit(x, y int) (int, bool) {
	for i := 0; i < 8; i++ {
		cx, cy, _ := ExchangeCell(0, i)
		if x >= cx && x < cx+32 && y >= cy && y < cy+32 {
			return i, true
		}
	}
	return 0, false
}
func (p *ExchangePanel) Update(in *platform.Input, w, h int) (confirm, close bool) {
	confirm, _, close = p.UpdateTrade(in, w, h)
	return
}

// UpdateTrade reports presses of the own Confirm and OK buttons.
func (p *ExchangePanel) UpdateTrade(in *platform.Input, w, h int) (confirm, ok, close bool) {
	x, y := p.Origin(w, h)
	p.confirm.OriginX, p.confirm.OriginY = x, y
	p.ok.OriginX, p.ok.OriginY = x, y
	p.close.OriginX, p.close.OriginY = x, y
	confirm = p.confirm.Update(in)
	if p.ok.Tex != nil {
		ok = p.ok.Update(in)
	}
	return confirm, ok, p.close.Update(in)
}

// TradeLights are the four confirmation states of a trade (0x86de04..10).
type TradeLights struct {
	OwnConfirmed, OwnReady, OtherConfirmed, OtherReady bool
}

// DrawTrade draws the trade window as 0x511700 does: the partner's name,
// money and offer on top with their Confirm and OK states at y 210, the
// player's own below with the live buttons at y 446. A set state shows the
// last quarter of the button sheet.
func (p *ExchangePanel) DrawTrade(s render.QuadDrawer, f *Font, w, h int, partner, self string, ownMoney, otherMoney uint32, lights TradeLights) {
	x, y := p.Origin(w, h)
	s.Draw(p.frame, float32(x), float32(y), ExchangeWidth, ExchangeHeight, 0, 0, 200.0/256, 489.0/512, white)
	f.Draw(s, partner, x+98-f.Width(partner)/2, y+58, white, 180)
	f.Draw(s, self, x+98-f.Width(self)/2, y+295, white, 180)
	f.Draw(s, fmt.Sprint(otherMoney), x+90, y+179, white, 90)
	f.Draw(s, fmt.Sprint(ownMoney), x+90, y+416, white, 90)
	light := func(tex *render.Texture, bx, by int, on bool) {
		if tex == nil {
			return
		}
		u := float32(0)
		if on {
			u = .75
		}
		s.Draw(tex, float32(x+bx), float32(y+by), 128, 32, u, 0, u+.25, 1, white)
	}
	light(p.decision, 28, 210, lights.OtherConfirmed)
	light(p.submit, 105, 210, lights.OtherReady)
	p.confirm.OriginX, p.confirm.OriginY = x, y
	p.ok.OriginX, p.ok.OriginY = x, y
	p.close.OriginX, p.close.OriginY = x, y
	p.confirm.Draw(s)
	p.ok.Draw(s)
	if lights.OwnConfirmed {
		light(p.decision, 28, 446, true)
	}
	if lights.OwnReady {
		light(p.submit, 105, 446, true)
	}
	p.close.Draw(s)
}
func (p *ExchangePanel) Draw(s render.QuadDrawer, f *Font, w, h int, name string, ownMoney, otherMoney uint32, ready, otherReady bool) {
	x, y := p.Origin(w, h)
	s.Draw(p.frame, float32(x), float32(y), ExchangeWidth, ExchangeHeight, 0, 0, 200.0/256, 489.0/512, white)
	if p.duel {
		f.Draw(s, name, x+45, y+294, white, 120)
	} else {
		f.Draw(s, name, x+20, y+299, white, 160)
	}
	f.Draw(s, fmt.Sprint(ownMoney), x+90, y+179, white, 90)
	f.Draw(s, fmt.Sprint(otherMoney), x+90, y+416, white, 90)
	if ready {
		f.Draw(s, Tr(12286), x+72, y+242, white, 64)
	}
	if otherReady {
		f.Draw(s, Tr(12286), x+72, y+448, white, 64)
	}
	p.confirm.OriginX, p.confirm.OriginY = x, y
	p.close.OriginX, p.close.OriginY = x, y
	p.confirm.Draw(s)
	p.close.Draw(s)
}
