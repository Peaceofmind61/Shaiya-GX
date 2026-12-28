package ui

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

const ExchangeWidth, ExchangeHeight = 200, 489

type ExchangePanel struct {
	Position                                              WindowPosition
	frame                                                 *render.Texture
	confirm, otherConfirm, decision, otherDecision, close Button
	duel                                                  bool
	versus                                                *render.Texture
	// TitleFont draws the duel title at the size of the frame's own one.
	TitleFont *Font
}

func NewExchangePanel(t Textures) (*ExchangePanel, error) {
	return newExchangePanel(t, "change.png")
}
func NewDuelPanel(t Textures) (*ExchangePanel, error) {
	p, err := newExchangePanel(t, "change.png")
	if err != nil {
		return nil, err
	}
	ld := &loader{t: t}
	p.duel, p.versus = true, ld.get("duel_vs.png")
	// The duel has one stage: a single ready button for each side.
	p.confirm.OffX = 67
	p.otherConfirm.OffX = 67
	return p, ld.err
}
func newExchangePanel(t Textures, frame string) (*ExchangePanel, error) {
	ld := &loader{t: t}
	p := &ExchangePanel{frame: ld.get(frame)}
	p.confirm = Button{Tex: ld.get("change_decision_button.png"), OffX: 67, OffY: 210, DrawW: 128, DrawH: 32, HitW: 65, HitH: 26, UV: [5]UV{{0, 0, .25, 1}, {.25, 0, .5, 1}, {.5, 0, .75, 1}, {.5, 0, .75, 1}, {.75, 0, 1, 1}}}
	{
		p.decision = p.confirm
		p.decision.OffX, p.decision.OffY = 108, 447
		p.decision.UV[StateChecked] = p.decision.UV[StateHover]
		p.otherDecision = p.decision
		p.otherDecision.OffY = 210
		p.confirm = Button{Tex: ld.get("ok_button.png"), OffX: 26, OffY: 447, DrawW: 128, DrawH: 32, HitW: 65, HitH: 25, UV: FourRowUV}
		p.confirm.UV[StateChecked] = p.confirm.UV[StateHover]
		p.otherConfirm = p.confirm
		p.otherConfirm.OffY = 210
	}
	p.close = nativeClose(ld.get("talk1_close_button.png"), 174, 5)
	return p, ld.err
}
func (p *ExchangePanel) Origin(w, h int) (int, int) {
	return p.Position.Origin(w, h, ExchangeWidth, ExchangeHeight, 32, min(82, max(0, h-ExchangeHeight)))
}
func ExchangeCell(side, index int) (int, int, bool) {
	if side < 0 || side > 1 || index < 0 || index >= 8 {
		return 0, 0, false
	}
	// Centred in the frame's own cells (change.png): columns 38.4 px apart,
	// rows 38 px apart, each half of the window 237 px below the other.
	return [4]int{25, 63, 102, 140}[index%4], 92 + (index/4)*38 + side*237, true
}
func TradeCell(side, index int) (int, int, bool) {
	return ExchangeCell(1-side, index)
}
func TradeHit(x, y int) (int, bool) {
	return ExchangeHit(x, y-237)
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
	x, y := p.Origin(w, h)
	p.confirm.OriginX, p.confirm.OriginY = x, y
	p.close.OriginX, p.close.OriginY = x, y
	return p.confirm.Update(in), p.close.Update(in)
}
func (p *ExchangePanel) UpdateTrade(in *platform.Input, w, h int) (ready, confirm, close bool) {
	x, y := p.Origin(w, h)
	p.confirm.OriginX, p.confirm.OriginY = x, y
	p.decision.OriginX, p.decision.OriginY = x, y
	p.close.OriginX, p.close.OriginY = x, y
	return p.confirm.Update(in), p.decision.Update(in), p.close.Update(in)
}
func (p *ExchangePanel) Draw(s render.QuadDrawer, f *Font, w, h int, name, ownName string, ownMoney, otherMoney uint32, ready, otherReady, confirmed, otherConfirmed bool) {
	x, y := p.Origin(w, h)
	s.Draw(p.frame, float32(x), float32(y), ExchangeWidth, ExchangeHeight, 0, 0, 200.0/256, 489.0/512, white)
	if p.duel {
		p.drawVersus(s, x, y)
		title, tf := Tr(12411), f
		if p.TitleFont != nil {
			tf = p.TitleFont
		}
		// Replace the frame's "Trade" with a plain stretch of its own bar.
		for px := 80; px < 128; px += 12 {
			s.Draw(p.frame, float32(x+px), float32(y+8), 12, 17, 64.0/256, 8.0/512, 76.0/256, 25.0/512, white)
		}
		tx, ty := x+104-tf.Width(title)/2, y+7
		tf.DrawOutlined(s, title, tx, ty, white)
		tf.Draw(s, title, tx+1, ty, white, 0)
	}
	f.Draw(s, name, x+100-f.Width(name)/2, y+62, white, 160)
	f.Draw(s, ownName, x+100-f.Width(ownName)/2, y+299, white, 160)
	f.Draw(s, GoldText(otherMoney), x+90, y+179, goldTint(otherMoney), 90)
	f.Draw(s, GoldText(ownMoney), x+90, y+416, goldTint(ownMoney), 90)
	p.otherConfirm.OriginX, p.otherConfirm.OriginY = x, y
	p.otherConfirm.Toggle, p.otherConfirm.Checked = true, otherReady
	p.otherConfirm.Draw(s)
	if !p.duel {
		p.otherDecision.OriginX, p.otherDecision.OriginY = x, y
		p.otherDecision.Toggle, p.otherDecision.Checked = true, otherConfirmed
		p.otherDecision.Draw(s)
		p.decision.OriginX, p.decision.OriginY = x, y
		p.decision.Toggle, p.decision.Checked = true, confirmed
		p.decision.Draw(s)
	}
	p.confirm.Toggle, p.confirm.Checked = true, ready

	p.confirm.OriginX, p.confirm.OriginY = x, y
	p.close.OriginX, p.close.OriginY = x, y
	p.confirm.Draw(s)
	p.close.Draw(s)
}

// drawVersus draws the VS badge as a disc, one row at a time, in the frame's
// round icon at the top left.
func (p *ExchangePanel) drawVersus(s render.QuadDrawer, x, y int) {
	const srcX, srcY, srcR, cx, cy, r = 32.5, 32.0, 32.0, 29, 30, 22
	for row := -r; row < r; row++ {
		dy := float64(row) + .5
		half := float32(math.Sqrt(float64(r*r) - dy*dy))
		scale := float32(srcR) / float32(r)
		s.Draw(p.versus, float32(x+cx)-half, float32(y+cy+row), 2*half, 1,
			(srcX-half*scale)/66, (srcY+float32(row)*scale)/64,
			(srcX+half*scale)/66, (srcY+float32(row+1)*scale)/64, white)
	}
}
