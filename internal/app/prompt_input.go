package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
	"slices"
)

// promptPassThrough is the input left for the rest of the game while a
// request prompt is open (quest abandon, party, trade and duel requests). As
// in the original, those message boxes are not modal: they take only their
// own Enter and Escape and the pointer over their frame. Movement keys,
// hotkeys, chat, windows, the camera and world clicks keep working.
func (a *App) promptInput(in *platform.Input) *platform.Input {
	if !a.chatOpen {
		return in
	}
	out := *in
	out.Keys = nil
	return &out
}

func (a *App) promptPassThrough(in *platform.Input, prompt *ui.Message, over bool) *platform.Input {
	out := *in
	if !a.chatOpen {
		out.Keys = slices.DeleteFunc(slices.Clone(in.Keys), func(k platform.Key) bool {
			return k == platform.KeyEnter || k == platform.KeyEscape
		})
	}
	if in.Pressed && over {
		a.promptMouseOwner = prompt
	}
	owned := a.promptMouseOwner == prompt
	if over || owned {
		out.Pressed, out.Clicked, out.MouseDown = false, false, false
		out.RightPressed, out.MiddlePressed, out.Wheel = false, false, 0
	}
	if owned && (in.Clicked || !in.MouseDown) {
		a.promptMouseOwner = nil
	}
	return &out
}
