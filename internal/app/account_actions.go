package app

import (
	"log"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

type accountAction struct {
	op       proto.Opcode
	id       uint32
	deadline float64
	confirm  proto.CharacterSlot
}

func (a *App) accountText(id int, fallback string) string {
	if text := a.msg.Get(id); text != "" {
		return text
	}
	return fallback
}

func (a *App) sendAccountAction(op proto.Opcode, id uint32) {
	if a.world == nil || a.account.op != 0 {
		return
	}
	packet := proto.SelectCharacterPacket(id)
	switch op {
	case proto.DeleteCharacter:
		packet = proto.DeleteCharacterPacket(id)
	case proto.RestoreCharacter:
		packet = proto.RestoreCharacterPacket(id)
	}
	if err := a.world.Send(packet); err != nil {
		a.backToLoginID(12001)
		return
	}
	a.account.op, a.account.id, a.account.deadline = op, id, a.clock+10
	a.chars.Busy = true
}

// The modal owns the entire frame, including its closing release/Enter.
func (a *App) updateAccountMessage(in *platform.Input, w, h int) bool {
	if a.accountMessage == nil || !a.accountMessage.Visible {
		return false
	}
	result := a.accountMessage.Update(in, w, h)
	if result == ui.MessageNone {
		return true
	}
	if a.factionAsk {
		a.factionAsk = false
		if result == ui.MessageOK {
			a.returnToFactionSelect()
		}
		return true
	}
	defer a.offerFactionSelect()
	target := a.account.confirm
	a.account.confirm = proto.CharacterSlot{}
	if result == ui.MessageOK && target.ID != 0 {
		for _, ch := range a.state.Slots {
			if ch.ID == target.ID && ch.PendingDelete == target.PendingDelete {
				op := proto.DeleteCharacter
				if ch.PendingDelete {
					op = proto.RestoreCharacter
				}
				a.sendAccountAction(op, ch.ID)
				break
			}
		}
	}
	return true
}

// offerFactionSelect follows 0x46bb2f: closing a character window message with
// no live character (none, or all waiting for deletion) asks whether to go
// back to the country selection (message 10098).
func (a *App) offerFactionSelect() {
	if a.state == nil || a.state.Phase != game.PhaseCharSelect || a.creating || a.account.op != 0 || a.accountMessage.Visible {
		return
	}
	for _, ch := range a.state.Slots {
		if !ch.PendingDelete {
			return
		}
	}
	a.factionAsk = true
	a.accountMessage.Open(a.tr(10098), true)
}

// returnToFactionSelect follows 0x46bf76: the roster is emptied and the
// country screen opens; the server learns of it when a country is chosen.
func (a *App) returnToFactionSelect() {
	clear(a.state.Slots)
	a.chars.ResetSelection()
	a.actor = nil
	a.state.Phase = game.PhaseFaction
}

func (a *App) confirmCharacterRemoval(ch proto.CharacterSlot) {
	a.account.confirm = ch
	id, fallback := 5064, "Do you really want to delete this character?"
	if ch.PendingDelete {
		id, fallback = 10093, "Do you want to restore this character?"
	}
	a.accountMessage.Open(a.accountText(id, fallback), true)
}

func (a *App) confirmedAccount(p []byte) {
	op := proto.Op(p)
	if op == proto.CreateCharacter && a.creating {
		result, err := proto.DecodeU8(p)
		if err != nil {
			return // State.Apply already reports malformed packets.
		}
		a.create.Busy = false
		if result == 0 {
			// The roster is built again with no slot selected (0x46cf8c sets
			// it to -1) until a slot is clicked.
			a.creating, a.actor = false, nil
			a.chars.ClearSelection()
		} else {
			a.accountMessage.Open(a.tr(5046), false)
		}
		return
	}
	if op != a.account.op || a.account.op == 0 {
		return
	}
	r, err := proto.DecodeIDResult(p)
	if err != nil {
		return
	}
	if r.ID != a.account.id {
		log.Printf("character response %04x: id %d, expected %d", op, r.ID, a.account.id)
		return
	}
	a.account, a.chars.Busy = accountAction{}, false
	if r.Result != 0 {
		a.accountMessage.Open(a.tr(12002), false)
		return
	}
	if op == proto.DeleteCharacter {
		// 0x46bcea..0x46bd87: the preview is dropped and nothing stays selected.
		if a.chars != nil {
			a.chars.ClearSelection()
		}
		a.actor = nil
		a.accountMessage.Open(a.tr(10092), false)
	} else if op == proto.RestoreCharacter {
		a.accountMessage.Open(a.tr(10094), false)
	}
}

// offerCharacterRestore follows 0x46b020 (0x46b111..0x46b186): clicking a
// character waiting for deletion opens the restore confirmation (message
// 10093) at once; OK sends the restore request.
func (a *App) offerCharacterRestore() {
	sel := a.chars.SlotClicked
	if sel < 0 || sel >= len(a.chars.Chars) || a.chars.Chars[sel] == nil {
		return
	}
	ch := a.chars.Chars[sel]
	if !ch.PendingDelete || a.account.op != 0 || a.accountMessage.Visible {
		return
	}
	a.confirmCharacterRemoval(*ch)
}
