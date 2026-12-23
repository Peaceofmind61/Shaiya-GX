package app

import (
	"fmt"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

type duelView struct {
	requestSerial, resultSerial uint64
	inviteUntil, countdownUntil float64
	quantity                    *exchangeQuantity
	moneyOpen, cancelSent       bool
	mutation, slot              uint8
	deadline                    float64
	countdownSaid               int
	warned                      bool
	inviteText                  string        // the request line, 5325 (0x71c400)
	gesture                     uint8         // victory or defeat motion owed after the battle (0x21fe5f0)
	opponentName                string        // saved with the request (0x71c3e8)
	effect, guildEffect         *scene.Effect // the area marker, for the duel's length
}

func (a *App) confirmedDuel(p []byte) {
	if a.state == nil {
		return
	}
	d, v := &a.state.Duel, &a.duel
	a.duelAnnounce(proto.Op(p))
	switch proto.Op(p) {
	case proto.DuelWindow:
		if d.Phase == game.DuelWager {
			a.inventory.open = true
			a.inventory.bag = max(a.inventory.bag, 1)
			a.skills.open = false
			a.status.open = false
			if a.duelMessage != nil {
				a.duelMessage.Visible = false
			}
		}
	case proto.DuelCountdown:
		v.countdownUntil, v.countdownSaid = a.clock+5, 0
		v.effect = a.startDuelEffect("Effect/duel.EFT", d.CenterX, d.CenterZ)
		v.quantity = nil
		v.moneyOpen = false
		v.mutation = 0
	case proto.DuelStart:
		if d.Phase == game.DuelFighting {
			if e := a.state.Entities[d.Opponent]; e != nil && e.Kind == game.KindUser {
				a.state.Target = d.Opponent
			}
			a.playUISound("ui_challenge01.ogg") // native 0x421dcd: "start battle!!"
		}
	case proto.DuelResult:
		a.playUISound("ui_challenge02.ogg") // native 0x422622: the battle is over
	case proto.DuelEnd:
		a.playUISound("ui_challenge02.ogg")
	case proto.DuelWindowEnd:
		v.quantity = nil
		v.moneyOpen = false
		v.mutation = 0
		v.cancelSent = false
	case proto.DuelReady:
		if u, err := proto.DecodeExchangeUpdate(p); err == nil && (u.Kind == 1 || u.Kind == 3 && u.Value == 1) && v.mutation == 4 {
			v.mutation = 0
		}
	case proto.DuelAdd:
		if item, err := proto.DecodeExchangeOwnItem(p); err == nil && v.mutation == 1 && item.Destination == v.slot {
			v.mutation = 0
		}
	case proto.DuelRemove:
		if u, err := proto.DecodeExchangeUpdate(p); err == nil && u.Kind == 1 && v.mutation == 2 && u.Value == v.slot {
			v.mutation = 0
		}
	case proto.DuelMoney:
		if u, err := proto.DecodeExchangeMoney(p); err == nil && u.Kind == 1 && v.mutation == 3 {
			v.mutation = 0
		}
	}
}
func (a *App) duelCommand(text string) bool {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return false
	}
	command := strings.ToLower(fields[0])
	if command != "/duel" && command != "/forfeit" {
		return false
	}
	if command == "/forfeit" {
		if a.state.Duel.Phase == game.DuelFighting {
			if err := a.world.Send(proto.DuelGiveUpPacket()); err != nil {
				a.backToLoginID(12038)
			}
		}
		return true
	}
	e := a.state.Entities[a.state.Target]
	if len(fields) > 1 {
		name := strings.Join(fields[1:], " ")
		e = nil
		for _, p := range a.state.Entities {
			if p.Kind == game.KindUser && p.Shape != nil && strings.EqualFold(p.Shape.Name, name) {
				e = p
				break
			}
		}
	}
	if e == nil || e.Kind != game.KindUser || e.ID == a.state.SelfID || a.state.Duel.Phase != game.DuelNone || a.state.GuildDuel.Phase != game.DuelNone || a.state.Exchange.Active {
		a.questMessageID(12050)
		return true
	}
	if err := a.world.Send(proto.DuelRequestPacket(e.ID)); err != nil {
		a.backToLoginID(12039)
	}
	return true
}
func (a *App) updateDuelInvite(in *platform.Input, w, h int) bool {
	if a.duelMessage == nil || a.state == nil {
		return false
	}
	d, v := &a.state.Duel, &a.duel
	if d.RequestSerial != v.requestSerial {
		v.requestSerial = d.RequestSerial
		if d.Phase == game.DuelIncoming && a.clientSettings().RejectBattle {
			// Reject Battle (0x562a7e): declined at once with the "no" answer.
			if err := a.world.Send(proto.DuelAnswerPacket(false)); err != nil {
				a.backToLoginID(12040)
				return true
			}
			d.Phase = game.DuelNone
			return false
		}
		if d.Phase == game.DuelIncoming {
			name := a.playerName(d.Opponent)
			a.playUISound("ui_party001.ogg") // native 0x572e92 and friends: an incoming request
			// 0x5629ff keeps "<p> requested battle to <t>." (5325) at 0x71c400;
			// the dialog adds the seconds left below it each frame.
			v.inviteText = a.msg.Format(5325, map[string]string{"p": name, "t": a.playerName(a.state.SelfID)})
			v.inviteUntil = a.clock + 10
			a.duelMessage.Open(a.duelInviteText(), true)
		}
	}
	if d.ResultSerial != v.resultSerial {
		v.resultSerial = d.ResultSerial
		if d.Phase == game.DuelNone {
			a.duelMessage.Visible = false
		}
	}
	if !a.duelMessage.Visible {
		return false
	}
	if d.Phase != game.DuelIncoming || a.clock >= v.inviteUntil {
		a.duelMessage.Visible = false
		return false
	}
	a.duelMessage.Text = a.duelInviteText()
	result := a.duelMessage.Update(in, w, h)
	if result != ui.MessageNone {
		accept := result == ui.MessageOK
		if accept && (a.state.Exchange.Active || a.state.GuildDuel.Phase != game.DuelNone) {
			accept = false
			a.questMessageID(12051)
		}
		if err := a.world.Send(proto.DuelAnswerPacket(accept)); err != nil {
			a.backToLoginID(12040)
			return true
		}
		if !accept {
			d.Phase = game.DuelNone
		}
	}
	return true
}
func (a *App) duelCanEdit() bool {
	if a.state == nil {
		return false
	}
	d, v := &a.state.Duel, &a.duel
	if d.Phase != game.DuelWager || a.state.Exchange.Active || a.state.Self.Dead || v.mutation != 0 || v.cancelSent || a.inventory.pending || a.shop.pending || a.shop.quantity != nil {
		return false
	}
	if d.OwnReady {
		a.questMessageID(12052)
		return false
	}
	return true
}
func (a *App) sendDuelOffer(source [2]uint8, item proto.InventoryItem, slot uint8, count uint16) {
	if !a.duelCanEdit() || a.state.Inventory[source] != item || count == 0 || count > item.Count {
		return
	}
	if err := a.world.Send(proto.DuelAddPacket(source[0], source[1], count, slot)); err != nil {
		a.backToLoginID(12041)
		return
	}
	a.duel.mutation, a.duel.slot, a.duel.deadline = 1, slot, a.clock+10
}
func (a *App) updateDuelDrag(in *platform.Input, w, h int) bool {
	if a.duelUI == nil || a.state == nil || a.state.Duel.Phase != game.DuelWager || !a.inventory.dragging || !in.Clicked {
		return false
	}
	if top := a.topPersonalAt(in.MouseX, in.MouseY, w, h); a.fullMapAt(in.MouseX, in.MouseY, w, h) || top >= 0 && top != personalExchange {
		return false
	}
	x, y := a.duelUI.Origin(w, h)
	slot, hit := ui.TradeHit(in.MouseX-x, in.MouseY-y)
	if !hit {
		return false
	}
	source := a.inventory.source
	item, ok := a.state.Inventory[source]
	a.inventory.dragging, a.inventory.selected = false, false
	if !ok || source[0] == 0 || !a.duelCanEdit() {
		return true
	}
	if item.Type == 27 || item.Type == 28 || item.Type == 29 {
		a.questMessageID(12053)
		return true
	}
	if a.state.Duel.Own[slot].Item.Type != 0 {
		a.questMessageID(12054)
		return true
	}
	for _, offer := range a.state.Duel.Own {
		if offer.Item.Type != 0 && offer.Source == source {
			a.questMessageID(12055)
			return true
		}
	}
	if a.refuseBound(item, 1) {
		return true
	}
	if item.Count > 1 {
		a.duel.quantity = &exchangeQuantity{partner: a.state.Duel.Opponent, source: source, item: item, slot: uint8(slot)}
		a.quantityUI.Open(in.MouseX, in.MouseY, w, h, int(item.Count))
	} else {
		a.sendDuelOffer(source, item, uint8(slot), 1)
	}
	return true
}
func (a *App) updateDuelModal(in *platform.Input) {
	v := &a.duel
	if a.state == nil || a.state.Duel.Phase != game.DuelWager {
		v.quantity = nil
		v.moneyOpen = false
		return
	}
	if v.quantity != nil {
		q := v.quantity
		if a.state.Duel.Opponent != q.partner || a.state.Inventory[q.source] != q.item {
			v.quantity = nil
			return
		}
		n := a.quantityUI.Update(in)
		if n == 0 {
			return
		}
		v.quantity = nil
		if n > 0 {
			a.sendDuelOffer(q.source, q.item, q.slot, uint16(n))
		}
		return
	}
	if v.moneyOpen && a.exchangeMoney != nil {
		value, done, cancel := a.exchangeMoney.Update(in)
		if !done {
			return
		}
		v.moneyOpen = false
		if cancel || !a.duelCanEdit() {
			return
		}
		money := uint32(min(value, uint64(a.state.Details.Money)))
		if err := a.world.Send(proto.DuelMoneyPacket(money)); err != nil {
			a.backToLoginID(12042)
			return
		}
		v.mutation, v.deadline = 3, a.clock+10
	}
}
func (a *App) updateDuel(in *platform.Input, w, h int) bool {
	if a.duelUI == nil || a.state == nil || a.state.Duel.Phase != game.DuelWager {
		return false
	}
	d, v := &a.state.Duel, &a.duel
	confirm, close := a.duelUI.Update(in, w, h)
	if close || in.CloseOnEscape() {
		if !v.cancelSent {
			if err := a.world.Send(proto.DuelReadyPacket(2)); err != nil {
				a.backToLoginID(12043)
				return true
			}
			v.cancelSent = true
		}
		return true
	}
	x, y := a.duelUI.Origin(w, h)
	if in.RightPressed {
		if slot, hit := ui.TradeHit(in.MouseX-x, in.MouseY-y); hit && d.Own[slot].Item.Type != 0 {
			if !a.duelCanEdit() {
				return true
			}
			if err := a.world.Send(proto.DuelRemovePacket(uint8(slot))); err != nil {
				a.backToLoginID(12044)
				return true
			}
			v.mutation, v.slot, v.deadline = 2, uint8(slot), a.clock+10
			return true
		}
	}
	if in.Clicked && in.MouseX >= x+55 && in.MouseX < x+182 && in.MouseY >= y+412 && in.MouseY < y+434 && a.exchangeMoney != nil {
		if a.duelCanEdit() {
			v.moneyOpen = true
			a.exchangeMoney.Open(w, h, d.OwnMoney)
		}
		return true
	}
	if confirm && v.mutation == 0 && !v.cancelSent {
		ready := uint8(0)
		if d.OwnReady {
			ready = 1
		}
		if err := a.world.Send(proto.DuelReadyPacket(ready)); err != nil {
			a.backToLoginID(12045)
			return true
		}
		v.mutation, v.deadline = 4, a.clock+10
		return true
	}
	return panelPointer(in, x, y, ui.ExchangeWidth, ui.ExchangeHeight)
}
func (a *App) drawDuel(w, h int) {
	if a.duelUI == nil || a.state == nil || a.state.Duel.Phase != game.DuelWager {
		return
	}
	d := &a.state.Duel
	name := a.playerName(d.Opponent)
	ownName := ""
	if a.state.Self.Shape != nil {
		ownName = a.state.Self.Shape.Name
	}
	a.duelUI.Draw(a.sprites, a.font, w, h, name, ownName, d.OwnMoney, d.OtherMoney, d.OwnReady, d.OtherReady, false, false)
	x, y := a.duelUI.Origin(w, h)
	a.clearTooltipUnderPanel(x, y, ui.ExchangeWidth, ui.ExchangeHeight)
	hoverAllowed := !a.inventory.dragging && a.duel.quantity == nil && !a.duel.moneyOpen
	if top := a.topPersonalAt(a.lastMouseX, a.lastMouseY, w, h); top >= 0 && top != personalExchange {
		hoverAllowed = false
	}
	for side := 0; side < 2; side++ {
		for i := 0; i < proto.ExchangeSlots; i++ {
			it := d.Other[i]
			if side == 0 {
				it = d.Own[i].Item
			}
			if it.Type == 0 || it.Count == 0 {
				continue
			}
			cx, cy, _ := ui.TradeCell(side, i)
			if def := a.itemsItem(it.Type, it.TypeID); def != nil {
				instance := exchangeItemInstance(it)
				a.drawItemIcon(def, x+cx, y+cy, 32, white, &instance)
				if hoverAllowed && a.lastMouseX >= x+cx && a.lastMouseX < x+cx+32 && a.lastMouseY >= y+cy && a.lastMouseY < y+cy+32 {
					a.drawItemDetails(def, &instance, it.Count, x+cx, y+cy, w, h, "")
				}
			}
			if a.itemCount(it.Type, it.TypeID, it.Count) > 0 {
				text := fmt.Sprint(it.Count)
				a.font.Draw(a.sprites, text, x+cx+32-a.font.Width(text), y+cy+18, white, 32)
			}
		}
	}
}

// duelInviteText is the request dialog of 0x528f58: "%s\n%d%s" with the
// request line, the whole seconds left (truncated, _ftol) and SysMsg 10003.
// The table loader trims the row, so the space before it is put back here.
func (a *App) duelInviteText() string {
	left := int(max(0, a.duel.inviteUntil-a.clock))
	return fmt.Sprintf("%s\n%d %s", a.duel.inviteText, left, a.msg.Lookup(10003))
}

// duelOpponent reports the player being fought, whose name shows red.
func (a *App) duelOpponent(id uint32) bool {
	d := a.state.Duel
	return d.Phase == game.DuelFighting && d.Opponent == id
}
