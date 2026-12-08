package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// Starting a trade opens the inventory and puts the trade window at its left
// (or right when there is no room) at the same height (0x491506).
func TestTradeWindowOpensBesideInventory(t *testing.T) {
	a := inputApp()
	a.exchangeUI, _ = ui.NewExchangePanel(inputTextures{})
	const w, h = 1024, 768
	a.inventory.open = false
	a.placeExchangeBesideInventory(w, h)
	if !a.inventory.open {
		t.Fatal("the trade did not open the inventory")
	}
	ix, iy := a.inventoryUI.Origin(w, h)
	x, y := a.exchangeUI.Origin(w, h)
	want := ix - ui.ExchangeWidth
	if want < 0 {
		want = ix + ui.InventoryWidth
	}
	if x != want || y != min(iy, h-ui.ExchangeHeight) {
		t.Fatalf("trade window at (%d,%d), inventory at (%d,%d)", x, y, ix, iy)
	}
	// With no room on the left it goes to the inventory's right.
	a.inventoryUI.Position.Move(0, 100, w, h, ui.InventoryWidth, ui.InventoryHeight)
	a.placeExchangeBesideInventory(w, h)
	if x, _ := a.exchangeUI.Origin(w, h); x != ui.InventoryWidth {
		t.Fatal("trade window did not move to the inventory's right", x)
	}
}

// The trade window is a stacked window: it opens in front and a press brings
// it, or the window over it, to the front.
func TestTradeWindowJoinsTheWindowStack(t *testing.T) {
	a := inputApp()
	a.exchangeUI, _ = ui.NewExchangePanel(inputTextures{})
	const w, h = 1024, 768
	a.state.Exchange.Active = true
	a.placeExchangeBesideInventory(w, h)
	order := a.personalStack()
	if order[len(order)-1] != personalExchange {
		t.Fatal("the trade window did not open in front")
	}
	x, y := a.exchangeUI.Origin(w, h)
	if got := a.topPersonalAt(x+10, y+10, w, h); got != personalExchange {
		t.Fatal("the trade window is not hit as a stacked window", got)
	}
	a.focusPersonal(personalInventory)
	if order[len(order)-1] != personalInventory {
		t.Fatal("the inventory could not come in front of the trade window")
	}
	a.focusPersonal(personalExchange)
	if order[len(order)-1] != personalExchange {
		t.Fatal("the trade window could not come back to the front")
	}
}
