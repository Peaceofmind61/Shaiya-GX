package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// Character rename after a name-change stone, as the native character select
// does it (0x46b020, 0x46b520, 0x46b730, draw 0x46a960):
//   - clicking a slot whose rename flag is set opens SysMsg 10090 with a name
//     field of 13 bytes centred at (w/2-72, h/2-36);
//   - OK validates the name (5039 short or leading space, 5040 bad letters)
//     and asks 10091 with <p> = the name; No goes back to the field;
//   - Yes sends 0x010E and waits: 1 renames the slot, 2 shows 5046 and 3
//     shows 5041, both returning to the field.
type renameStage int

const (
	renameIdle renameStage = iota
	renameInput
	renameConfirm
	renameWaiting
)

const renameMaxBytes = 13 // 0x532400(0xd, 0x5a, ...) outside the Korean locale

// seen is the character the dialog was last offered for, so a selection
// opens it once, as the native slot change does.
type characterRename struct {
	stage    renameStage
	id       uint32
	field    ui.TextField
	name     string
	deadline float64
	seen     uint32
}

func (a *App) openCharacterRename(ch *proto.CharacterSlot) {
	if ch == nil || !ch.RenamePending || a.rename.stage != renameIdle || a.account.op != 0 {
		return
	}
	a.rename = characterRename{id: ch.ID, seen: ch.ID, field: ui.TextField{Max: renameMaxBytes}}
	a.renameInput()
}

func (a *App) renameInput() {
	a.rename.stage, a.rename.field.Text = renameInput, ""
	a.renameMessage.Open(a.tr(10090), true)
}

// validRename mirrors 0x46b520 with the letter rule World enforces.
func validRename(name string) int {
	if proto.NameLength(name) < 3 || name[0] == ' ' {
		return 5039
	}
	if !proto.CharacterNameLetters(name) {
		return 5040
	}
	return 0
}

// updateCharacterRename owns the frame while a rename dialog is up.
func (a *App) updateCharacterRename(in *platform.Input, w, h int) bool {
	r := &a.rename
	switch r.stage {
	case renameIdle:
		return false
	case renameWaiting:
		if a.clock >= r.deadline {
			a.rename, a.chars.Busy = characterRename{}, false
			a.backToLoginID(12015)
		}
		return true
	case renameInput:
		r.field.Edit(in)
		switch a.renameMessage.Update(in, w, h) {
		case ui.MessageOK:
			if id := validRename(r.field.Text); id != 0 {
				a.accountMessage.Open(a.tr(id), false)
				a.renameInput()
				return true
			}
			r.name, r.stage = r.field.Text, renameConfirm
			a.renameMessage.Open(a.msg.Format(10091, map[string]string{"p": r.name}), true)
		case ui.MessageCancel:
			a.rename = characterRename{seen: r.id}
		}
	case renameConfirm:
		switch a.renameMessage.Update(in, w, h) {
		case ui.MessageOK:
			if a.world == nil || a.world.Send(proto.RenameCharacterPacket(r.id, r.name)) != nil {
				a.rename = characterRename{}
				a.backToLoginID(12001)
				return true
			}
			r.stage, r.deadline, a.chars.Busy = renameWaiting, a.clock+30, true
		case ui.MessageCancel:
			a.renameInput()
		}
	}
	return true
}

// confirmedRename handles the 0x010E result byte.
func (a *App) confirmedRename(p []byte) {
	r := &a.rename
	if proto.Op(p) != proto.RenameCharacter || r.stage != renameWaiting {
		return
	}
	result, err := proto.DecodeU8(p)
	if err != nil {
		return
	}
	a.chars.Busy = false
	switch result {
	case 1:
		for slot, ch := range a.state.Slots {
			if ch.ID == r.id {
				ch.Name, ch.RenamePending = r.name, false
				a.state.Slots[slot] = ch
			}
		}
		a.chars.SetChars(a.state.Slots)
		a.rename = characterRename{seen: r.id}
	case 2, 3:
		id := 5046
		if result == 3 {
			id = 5041
		}
		a.accountMessage.Open(a.tr(id), false)
		a.renameInput()
	}
}

func (a *App) drawCharacterRename(w, h int) {
	if a.rename.stage == renameIdle || a.accountMessage.Visible {
		return
	}
	a.renameMessage.Draw(a.sprites, a.font, w, h)
	if a.rename.stage == renameInput {
		a.font.Draw(a.sprites, a.rename.field.Text+"_", w/2-72, h/2-36, white, 0x5a)
	}
}

// offerCharacterRename follows 0x46b020: a slot click, or the selection the
// roster makes on arrival, opens the dialog for a flagged character.
func (a *App) offerCharacterRename() {
	sel := a.chars.Selected
	if sel < 0 || a.chars.Chars[sel] == nil {
		return
	}
	ch := a.chars.Chars[sel]
	if a.chars.SlotClicked == sel || ch.ID != a.rename.seen {
		a.rename.seen = ch.ID
		a.openCharacterRename(ch)
	}
}
