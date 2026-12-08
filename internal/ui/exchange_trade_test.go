package ui

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

// The trade window keeps the player's offer and buttons at the bottom
// (Confirm at 28,446 and OK at 105,446); the duel wager keeps its layout.
func TestTradeOwnSideAndButtons(t *testing.T) {
	p, err := NewExchangePanel(marketTextures{})
	if err != nil {
		t.Fatal(err)
	}
	const w, h = 1024, 768
	x, y := p.Origin(w, h)
	click := func(bx, by int) (bool, bool) {
		p.UpdateTrade(&platform.Input{MouseX: x + bx, MouseY: y + by, Pressed: true, MouseDown: true}, w, h)
		confirm, ok, _ := p.UpdateTrade(&platform.Input{MouseX: x + bx, MouseY: y + by, Clicked: true}, w, h)
		return confirm, ok
	}
	if confirm, ok := click(38, 456); !confirm || ok {
		t.Fatal("Confirm at (28,446) did not answer alone", confirm, ok)
	}
	if confirm, ok := click(115, 456); confirm || !ok {
		t.Fatal("OK at (105,446) did not answer alone", confirm, ok)
	}
	if confirm, ok := click(80, 215); confirm || ok {
		t.Fatal("the partner's state row answered a click")
	}
	cx, cy, _ := ExchangeCell(1, 0)
	if slot, hit := p.Hit(cx+1, cy+1); !hit || slot != 0 || p.OwnSide() != 1 || p.OwnMoneyY() != 412 {
		t.Fatal("the own offer is not the bottom row")
	}
	if _, hit := p.Hit(cx+1, cy+1-237); hit {
		t.Fatal("the partner's row accepted the own offer")
	}
	d, err := NewDuelPanel(marketTextures{})
	if err != nil {
		t.Fatal(err)
	}
	if d.OwnSide() != 0 || d.OwnMoneyY() != 175 {
		t.Fatal("the duel wager layout changed")
	}
}
