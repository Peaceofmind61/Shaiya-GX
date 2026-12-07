package app

import "github.com/Spelunkern/Shaiya-GX/internal/platform"

// promptPassThrough is the input left for the rest of the game while a
// request prompt is open (quest abandon, party, trade and duel requests). As
// in the original, those message boxes are not modal: they take only their
// own Enter and Escape and the pointer over their frame. Movement keys,
// hotkeys, chat, windows, the camera and world clicks keep working.
func promptPassThrough(in *platform.Input, overPrompt bool) *platform.Input {
	out := *in
	keys := make([]platform.Key, 0, len(in.Keys))
	for _, k := range in.Keys {
		if k != platform.KeyEnter && k != platform.KeyEscape {
			keys = append(keys, k)
		}
	}
	out.Keys = keys
	if overPrompt {
		out.Pressed, out.Clicked, out.MouseDown = false, false, false
		out.RightPressed, out.MiddlePressed, out.Wheel = false, false, 0
	}
	return &out
}
