package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
	"testing"
)

func TestExchangeGoldFieldReceivesClickThroughWindowDrag(t *testing.T) {
	a := inputApp()
	a.exchangeUI, _ = ui.NewExchangePanel(inputTextures{})
	a.exchangeMoney, _ = ui.NewExchangeMoney(inputTextures{})
	a.state.Exchange.Active = true
	a.exchange.active = true
	x, y := a.exchangeUI.Origin(1024, 768)
	a.worldControls(&platform.Input{MouseX: x + 95, MouseY: y + 417, Pressed: true, MouseDown: true}, 1024, 768)
	a.worldControls(&platform.Input{MouseX: x + 95, MouseY: y + 417, Clicked: true}, 1024, 768)
	if !a.exchange.moneyOpen {
		t.Fatal("gold field click did not open the editor")
	}
}

func TestExchangeItemInstanceRetainsIdentity(t *testing.T) {
	item := proto.ExchangeItem{Type: 1, TypeID: 3, Count: 2, Quality: 410, Gems: [6]uint8{4, 9}, Craft: "12345678901234567890"}
	got := exchangeItemInstance(item)
	if got.Type != item.Type || got.TypeID != item.TypeID || got.Count != item.Count || got.Quality != item.Quality || got.Gems != item.Gems || got.Craft != item.Craft {
		t.Fatalf("identity lost: %+v", got)
	}
}
