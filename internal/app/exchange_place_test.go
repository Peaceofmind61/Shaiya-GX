package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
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

func TestTradePlacementRunsEvenWhenAnotherDialogCapturesInput(t *testing.T) {
	a := inputApp()
	a.exchangeUI, _ = ui.NewExchangePanel(inputTextures{})
	a.socialInviteUI, _ = ui.NewMessage(inputTextures{})
	a.socialInviteUI.Open("Invitation", true)
	a.state.Exchange.Active = true
	a.worldControls(&platform.Input{}, 1024, 768)
	if !a.inventory.open || !a.exchange.active || a.personalStack()[stackedWindows-1] != personalExchange {
		t.Fatal("trade placement was blocked by another dialog")
	}
}

func TestTradePlacementUsesSideWithMoreSpace(t *testing.T) {
	a := inputApp()
	a.exchangeUI, _ = ui.NewExchangePanel(inputTextures{})
	const w, h = 600, 768
	for _, tc := range []struct{ inventoryX, wantX int }{{180, 0}, {80, 336}} {
		a.inventoryUI.Position.Move(tc.inventoryX, 100, w, h, ui.InventoryWidth, ui.InventoryHeight)
		a.placeExchangeBesideInventory(w, h)
		if x, _ := a.exchangeUI.Origin(w, h); x != tc.wantX {
			t.Fatalf("inventory at %d: trade at %d, want %d", tc.inventoryX, x, tc.wantX)
		}
	}
}

func TestTradeDragRespectsFrontWindow(t *testing.T) {
	for _, blocked := range []bool{false, true} {
		a := inputApp()
		a.exchangeUI, _ = ui.NewExchangePanel(inputTextures{})
		a.state.Exchange.Active = true
		a.syncExchangePlacement(1024, 768)
		key := [2]uint8{1, 0}
		a.state.Inventory[key] = proto.InventoryItem{Type: 25, TypeID: 4, Count: 5}
		ix, iy := a.inventoryUI.Origin(1024, 768)
		sx, sy, _, _ := ui.InventoryCell(1, 0)
		ex, ey := a.exchangeUI.Origin(1024, 768)
		dx, dy, _ := ui.ExchangeCell(0, 0)
		if blocked {
			a.status.open = true
			a.statusUI.Position.Move(ex, ey, 1024, 768, ui.StatusWidth, ui.StatusHeight)
			a.raisePersonal(personalStatus)
		}
		a.worldControls(&platform.Input{MouseX: ix + sx + 1, MouseY: iy + sy + 1, Pressed: true, MouseDown: true}, 1024, 768)
		a.worldControls(&platform.Input{MouseX: ex + dx + 1, MouseY: ey + dy + 1, Clicked: true}, 1024, 768)
		if (a.exchange.quantity != nil) == blocked {
			t.Fatalf("blocked=%t: quantity dialog present=%t", blocked, a.exchange.quantity != nil)
		}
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
