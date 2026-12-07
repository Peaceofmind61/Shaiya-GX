package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

// Request prompts are not modal: they keep only Enter, Escape and the pointer
// over their frame; everything else still reaches the game.
func TestRequestPromptLeavesTheGameFree(t *testing.T) {
	in := &platform.Input{Down: "W", Keys: []platform.Key{platform.KeySpace, platform.KeyEnter, platform.KeyEscape},
		RightDown: true, Wheel: -120, Pressed: true, MouseDown: true, Clicked: true}
	out := promptPassThrough(in, false)
	if out.Down != "W" || !out.HasKey(platform.KeySpace) || !out.RightDown || out.Wheel != -120 || !out.Pressed || !out.Clicked {
		t.Fatalf("the prompt froze the game: %+v", out)
	}
	if out.HasKey(platform.KeyEnter) || out.HasKey(platform.KeyEscape) {
		t.Fatal("the prompt's Enter or Escape reached the game")
	}
	over := promptPassThrough(in, true)
	if over.Pressed || over.Clicked || over.MouseDown || over.Wheel != 0 || over.Down != "W" || !over.RightDown {
		t.Fatalf("a click on the prompt reached the game, or movement stopped: %+v", over)
	}
}
