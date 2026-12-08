package ui

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

// The memo icon opens an empty box under the pointer; a click off the box
// stores the memo, as Enter does (0x4eea03).
func TestSocialMemoIconOpensAndClickAwayStores(t *testing.T) {
	p, err := NewSocialPanel(marketTextures{})
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, _ = p.Update(&platform.Input{MouseX: 258, MouseY: 114 + 23, Pressed: true, MouseDown: true}, 0, 0, 2, 3, 0, false)
	if p.OpenMemo != 1 {
		t.Fatal("the block list memo icon did not open row 1", p.OpenMemo)
	}
	p.StartMemo(7)
	_, _, action, _ := p.Update(&platform.Input{MouseX: 258, MouseY: 114 + 23, Chars: []rune("note")}, 0, 0, 2, 3, 0, false)
	if action == 3 || p.Memo.Text != "note" || p.Name.Text != "" {
		t.Fatal("memo typing did not reach the memo box", action, p.Memo.Text)
	}
	_, _, action, _ = p.Update(&platform.Input{MouseX: 100, MouseY: 300, Pressed: true, MouseDown: true}, 0, 0, 2, 3, 0, false)
	if action != 3 {
		t.Fatal("a click off the memo box did not store it", action)
	}
}

func TestLastMemoIconDoesNotStartWindowDrag(t *testing.T) {
	p, err := NewSocialPanel(marketTextures{})
	if err != nil {
		t.Fatal(err)
	}
	if !p.ControlAt(1, 258, socialMemoY+14*23+15) {
		t.Fatal("bottom of the last memo icon is not a control")
	}
}
