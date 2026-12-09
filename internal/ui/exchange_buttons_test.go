package ui

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"testing"
)

func TestTradeButtonsHaveSeparateActions(t *testing.T) {
	p, err := NewExchangePanel(marketTextures{})
	if err != nil {
		t.Fatal(err)
	}
	x, y := p.Origin(1024, 768)
	for _, tc := range []struct {
		x              int
		ready, confirm bool
	}{{30, true, false}, {112, false, true}} {
		p.UpdateTrade(&platform.Input{MouseX: x + tc.x, MouseY: y + 452, Pressed: true, MouseDown: true}, 1024, 768)
		ready, confirm, close := p.UpdateTrade(&platform.Input{MouseX: x + tc.x, MouseY: y + 452, Clicked: true}, 1024, 768)
		if ready != tc.ready || confirm != tc.confirm || close {
			t.Fatalf("button %d: %v %v %v", tc.x, ready, confirm, close)
		}
	}
	if p.confirm.UV[StateChecked] != p.confirm.UV[StateHover] || p.decision.UV[StateChecked] != p.decision.UV[StateHover] {
		t.Fatal("selected button does not use illuminated state")
	}
	if p.confirm.OffX != p.otherConfirm.OffX || p.decision.OffX != p.otherDecision.OffX || p.confirm.OffX+p.confirm.HitW >= p.decision.OffX {
		t.Fatal("buttons not paired or overlap")
	}
}

// Native buttons play the click sound on release (0x527582).
func TestButtonPlaysClickSound(t *testing.T) {
	played := 0
	ButtonSound = func() { played++ }
	defer func() { ButtonSound = nil }()
	b := Button{OffX: 0, OffY: 0, HitW: 10, HitH: 10}
	b.Update(&platform.Input{MouseX: 5, MouseY: 5, Pressed: true, MouseDown: true})
	if played != 0 {
		t.Fatal("the click sound played on press")
	}
	if !b.Update(&platform.Input{MouseX: 5, MouseY: 5, Clicked: true}) || played != 1 {
		t.Fatal("the click sound did not play on release", played)
	}
}
