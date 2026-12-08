package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// Request prompts are not modal: they keep only Enter, Escape and the pointer
// over their frame; everything else still reaches the game.
func TestRequestPromptLeavesTheGameFree(t *testing.T) {
	in := &platform.Input{Down: "W", Keys: []platform.Key{platform.KeySpace, platform.KeyEnter, platform.KeyEscape},
		RightDown: true, Wheel: -120, Pressed: true, MouseDown: true, Clicked: true}
	a := &App{}
	prompt := &ui.Message{}
	out := a.promptPassThrough(in, prompt, false)
	if out.Down != "W" || !out.HasKey(platform.KeySpace) || !out.RightDown || out.Wheel != -120 || !out.Pressed || !out.Clicked {
		t.Fatalf("the prompt froze the game: %+v", out)
	}
	if out.HasKey(platform.KeyEnter) || out.HasKey(platform.KeyEscape) {
		t.Fatal("the prompt's Enter or Escape reached the game")
	}
	over := a.promptPassThrough(in, prompt, true)
	if over.Pressed || over.Clicked || over.MouseDown || over.Wheel != 0 || over.Down != "W" || !over.RightDown {
		t.Fatalf("a click on the prompt reached the game, or movement stopped: %+v", over)
	}
}

func TestPromptOwnsDragAndChatKeys(t *testing.T) {
	a := &App{chatOpen: true}
	prompt := &ui.Message{}
	in := &platform.Input{Pressed: true, MouseDown: true, Keys: []platform.Key{platform.KeyEnter}}
	if a.promptInput(in).HasKey(platform.KeyEnter) {
		t.Fatal("chat Enter reached the prompt")
	}
	out := a.promptPassThrough(in, prompt, true)
	if out.Pressed || !out.HasKey(platform.KeyEnter) {
		t.Fatal("prompt stole chat Enter or leaked the press")
	}
	out = a.promptPassThrough(&platform.Input{MouseDown: true, MouseX: 900}, prompt, false)
	if out.MouseDown {
		t.Fatal("drag escaped the prompt")
	}
	out = a.promptPassThrough(&platform.Input{Clicked: true, MouseX: 900}, prompt, false)
	if out.Clicked || a.promptMouseOwner != nil {
		t.Fatal("release escaped the prompt")
	}
}
