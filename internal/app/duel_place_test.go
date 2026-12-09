package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// The duel wager is the trade window in duel mode: it opens beside the
// inventory, in front, and stacks with the other windows (0x491506).
func TestDuelWagerOpensBesideInventoryInFront(t *testing.T) {
	a := inputApp()
	a.duelUI, _ = ui.NewDuelPanel(inputTextures{})
	const w, h = 1024, 768
	a.state.Duel.Phase = game.DuelWager
	a.placeWagerBesideInventory(w, h)
	ix, iy := a.inventoryUI.Origin(w, h)
	x, y := a.duelUI.Origin(w, h)
	if x != max(0, ix-ui.ExchangeWidth) && x != ix+ui.InventoryWidth || y != min(iy, h-ui.ExchangeHeight) {
		t.Fatalf("wager at (%d,%d), inventory at (%d,%d)", x, y, ix, iy)
	}
	order := a.personalStack()
	if order[len(order)-1] != personalDuel {
		t.Fatal("the wager did not open in front")
	}
	if got := a.topPersonalAt(x+10, y+10, w, h); got != personalDuel {
		t.Fatal("the wager is not hit as a stacked window", got)
	}
	a.focusPersonal(personalInventory)
	if order[len(order)-1] != personalInventory {
		t.Fatal("the inventory could not come in front of the wager")
	}
}

// The wager has one OK button under the own wager at (66, 446) (0x511504).
func TestDuelWagerOKButton(t *testing.T) {
	p, _ := ui.NewDuelPanel(inputTextures{})
	const w, h = 1024, 768
	x, y := p.Origin(w, h)
	p.Update(&platform.Input{MouseX: x + 76, MouseY: y + 457, Pressed: true, MouseDown: true}, w, h)
	if ok, _ := p.Update(&platform.Input{MouseX: x + 76, MouseY: y + 457, Clicked: true}, w, h); !ok {
		t.Fatal("the wager OK at (66,446) did not answer")
	}
	p.Update(&platform.Input{MouseX: x + 76, MouseY: y + 215, Pressed: true, MouseDown: true}, w, h)
	if ok, _ := p.Update(&platform.Input{MouseX: x + 76, MouseY: y + 215, Clicked: true}, w, h); ok {
		t.Fatal("the partner's OK state answered a click")
	}
}

// The duel light lasts for the countdown and the fight only.
func TestDuelLightEndsWithTheDuel(t *testing.T) {
	a := inputApp()
	a.state.Duel.Phase = game.DuelNone
	a.updateDuelLight(.1)
	if a.wv.duelEffect != nil {
		t.Fatal("a duel light appeared without a duel")
	}
}

// The battle request counts its 10 seconds down on a second line.
func TestDuelInviteCountsDown(t *testing.T) {
	if got := duelInviteText("A requested battle to B.", 7.2); got != "A requested battle to B.\n8seconds left." {
		t.Fatalf("%q", got)
	}
	if got := duelInviteText("x", -1); got != "x\n0seconds left." {
		t.Fatalf("%q", got)
	}
}
