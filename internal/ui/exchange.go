package ui

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

const ExchangeWidth, ExchangeHeight = 200, 489

type ExchangePanel struct {
	Position                                              WindowPosition
	frame                                                 *render.Texture
	confirm, otherConfirm, decision, otherDecision, close Button
	duel                                                  bool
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
	p.confirm = Button{Tex: ld.get("change_decision_button.png"), OffX: 67, OffY: 210, DrawW: 128, DrawH: 32, HitW: 65, HitH: 26, UV: [5]UV{{0, 0, .25, 1}, {.25, 0, .5, 1}, {.5, 0, .75, 1}, {.5, 0, .75, 1}, {.75, 0, 1, 1}}}
	if !p.duel {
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
	if p.duel {
		// The wager is the trade window in duel mode (0x868dd4 == 0xf): no
		// Confirm step, one OK button under the own wager at (66, 446) and
		// the partner's OK state at (66, 210) (0x511504, 0x511b0b).
		// change_submit_button holds four columns; the last one is the lit
		// state drawn while that side is ready.
		p.confirm = Button{Tex: ld.get("change_submit_button.png"), OffX: 66, OffY: 446, DrawW: 128, DrawH: 32, HitW: 65, HitH: 27,
			UV: [5]UV{{0, 0, .25, 1}, {.25, 0, .5, 1}, {.5, 0, .75, 1}, {.75, 0, 1, 1}, {0, 0, .25, 1}}}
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
	return 22 + (index%4)*40, 91 + (index/4)*40 + side*237, true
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
	// Trade and wager alike: the partner on top, the player below (0x511700).
	f.Draw(s, name, x+100-f.Width(name)/2, y+62, white, 160)
	f.Draw(s, ownName, x+100-f.Width(ownName)/2, y+299, white, 160)
	f.Draw(s, GoldText(otherMoney), x+90, y+179, goldTint(otherMoney), 90)
	f.Draw(s, GoldText(ownMoney), x+90, y+416, goldTint(ownMoney), 90)
	p.otherConfirm.OriginX, p.otherConfirm.OriginY = x, y
	p.otherConfirm.Toggle, p.otherConfirm.Checked = true, otherReady
	p.otherConfirm.Draw(s)
	p.confirm.Toggle, p.confirm.Checked = true, ready
	if !p.duel {
		p.otherDecision.OriginX, p.otherDecision.OriginY = x, y
		p.otherDecision.Toggle, p.otherDecision.Checked = true, otherConfirmed
		p.otherDecision.Draw(s)
		p.decision.OriginX, p.decision.OriginY = x, y
		p.decision.Toggle, p.decision.Checked = true, confirmed
		p.decision.Draw(s)
	}

	p.confirm.OriginX, p.confirm.OriginY = x, y
	p.close.OriginX, p.close.OriginY = x, y
	p.confirm.Draw(s)
	p.close.Draw(s)
}
