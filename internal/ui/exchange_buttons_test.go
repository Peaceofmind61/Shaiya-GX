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
