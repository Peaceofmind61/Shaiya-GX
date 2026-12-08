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
