package app

import (
	"fmt"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

type exchangeView struct {
	inviteSerial, answerSerial, endSerial uint64
	pending, desired                      bool
	pendingKind                           uint8
	quantity, moveNext                    *exchangeQuantity
	move                                  *exchangeMove
	moneyOpen, cancelSent                 bool
	active                                bool
	mutation, slot                        uint8
	deadline                              float64
}

func (a *App) exchangeCommand(text string) bool {
	fields := strings.Fields(text)
	if len(fields) == 0 || !strings.EqualFold(fields[0], "/trade") {
		return false
	}
	e := a.state.Entities[a.state.Target]
	if len(fields) > 1 {
		name := strings.Join(fields[1:], " ")
		e = nil
		for _, candidate := range a.state.Entities {
			if candidate.Kind == game.KindUser && candidate.Shape != nil && strings.EqualFold(candidate.Shape.Name, name) {
				e = candidate
				break
			}
		}
	}
	if e == nil || e.Kind != game.KindUser || e.ID == a.state.SelfID || a.state.Exchange.Active || a.state.Duel.Phase != game.DuelNone || a.state.GuildDuel.Phase != game.DuelNone {
		a.questMessageID(12068)
		return true
	}
	if err := a.world.Send(proto.ExchangeRequestPacket(e.ID)); err != nil {
		a.backToLoginID(12062)
	}
	return true
}
func (a *App) updateExchangeInvite(in *platform.Input, w, h int) bool {
	if a.exchangeInvite == nil || a.state == nil {
		return false
	}
	x := &a.state.Exchange
	v := &a.exchange
	if x.InviteSerial != v.inviteSerial {
		v.inviteSerial = x.InviteSerial
		if x.InviteID != 0 && !x.Active && a.clientSettings().RejectTrade {
			// Reject Trade (0x56c920): declined at once and silently.
			if err := a.world.Send(proto.ExchangeAnswerPacket(false)); err != nil {
				a.backToLoginID(12063)
			}
			return false
		}
		if x.InviteID != 0 && !x.Active {
			name := a.msg.Format(12296, map[string]string{"v": fmt.Sprint(x.InviteID)})
			if e := a.state.Entities[x.InviteID]; e != nil && e.Shape != nil && e.Shape.Name != "" {
				name = e.Shape.Name
			}
			a.playUISound("ui_party001.ogg") // native 0x572e92 and friends: an incoming request
			a.exchangeInvite.Open(name+" requests a trade. Accept?", true)
		}
	}
	if x.AnswerSerial != v.answerSerial {
		v.answerSerial = x.AnswerSerial
		if x.Answer != 0 {
			a.localizedNotice(1, 321, nil)
		}
	}
	if x.Active {
		a.exchangeInvite.Visible = false
	}
	if !a.exchangeInvite.Visible {
		return false
	}
	result := a.exchangeInvite.Update(in, w, h)
	if result != ui.MessageNone {
		accept := result == ui.MessageOK
		if accept && (a.state.Duel.Phase != game.DuelNone || a.state.GuildDuel.Phase != game.DuelNone) {
			accept = false
			a.questMessageID(12069)
		}
		if err := a.world.Send(proto.ExchangeAnswerPacket(accept)); err != nil {
			a.backToLoginID(12063)
		}
	}
	return true
}
func (a *App) updateExchange(in *platform.Input, w, h int) bool {
	if a.exchangeUI == nil || a.state == nil {
		return false
	}
	v := &a.exchange
	x := &a.state.Exchange
	if v.endSerial != x.EndSerial {
		v.endSerial = x.EndSerial
		v.pending = false
		if x.EndSerial > 0 {
			if x.EndResult >= 4 && x.EndResult <= 7 {
				ids := [...]int{241, 242, 468, 469}
				a.systemMessage(3, ids[x.EndResult-4], nil)
			} else if x.EndResult == 3 {
				a.systemMessage(3, 240, nil)
			} else if x.EndResult == 0 {
				if a.msg.Get(211) != "" {
					a.systemMessage(3, 211, nil)
				} else {
					a.questMessageID(12070)
				}
			} else {
				if a.msg.Get(212) != "" {
					a.systemMessage(3, 212, nil)
				} else {
					a.questMessageID(12071)
				}
			}
		}
	}
	if !x.Active {
		v.pending, v.active = false, false
		return false
	}
	if v.pending && (v.pendingKind == 1 && x.OwnReady == v.desired || v.pendingKind == 2 && x.OwnConfirmed == v.desired) {
		v.pending = false
	}
	readyClick, confirmClick, close := a.exchangeUI.UpdateTrade(in, w, h)
	if close || in.CloseOnEscape() {
		if err := a.world.Send(proto.ExchangeReadyPacket(2)); err != nil {
			a.backToLoginID(12064)
		}
		return true
	}
	x0, y0 := a.exchangeUI.Origin(w, h)
	if in.Pressed {
		if slot, hit := ui.TradeHit(in.MouseX-x0, in.MouseY-y0); hit && x.Own[slot].Item.Type != 0 && a.exchangeCanEdit() {
			v.move = &exchangeMove{slot: uint8(slot), x: in.MouseX, y: in.MouseY}
			return true
		}
	}
	if in.RightPressed {
		if slot, hit := ui.TradeHit(in.MouseX-x0, in.MouseY-y0); hit && x.Own[slot].Item.Type != 0 {
			if !a.exchangeCanEdit() {
				return true
			}
			if err := a.world.Send(proto.ExchangeRemovePacket(uint8(slot))); err != nil {
				a.backToLoginID(12065)
				return true
			}
			a.state.MarkExchangeRemove(uint8(slot))
			v.mutation, v.slot, v.deadline = 2, uint8(slot), a.clock+10
			return true
		}
	}
	if in.Clicked && in.MouseX >= x0+55 && in.MouseX < x0+182 && in.MouseY >= y0+412 && in.MouseY < y0+434 && a.exchangeMoney != nil {
		if a.exchangeCanEdit() {
			v.moneyOpen = true
			a.exchangeMoney.Open(w, h, x.OwnMoney)
		}
		return true
	}
	if !v.pending && v.mutation == 0 && !v.cancelSent {
		if readyClick {
			desired := !x.OwnReady
			value := uint8(1)
			if desired {
				value = 0
			}
			packet := proto.ExchangeReadyPacket(value)
			if desired {
				proof, ok := a.state.ExchangeProof()
				if !ok {
					a.questMessageID(12409)
					return true
				}
				packet = proto.ExchangeReadyProofPacket(value, proof)
			}
			if err := a.world.Send(packet); err != nil {
				a.backToLoginID(12066)
				return true
			}
			v.pending, v.desired, v.pendingKind = true, desired, 1
			return true
		}
		if confirmClick && (x.OwnConfirmed || x.OwnReady) {
			desired := !x.OwnConfirmed
			packet := proto.ExchangeConfirmPacket(desired)
			if desired {
				proof, ok := a.state.ExchangeProof()
				if !ok {
					a.questMessageID(12409)
					return true
				}
				packet = proto.ExchangeConfirmProofPacket(desired, proof)
			}
			if err := a.world.Send(packet); err != nil {
				a.backToLoginID(12067)
				return true
			}
			v.pending, v.desired, v.pendingKind = true, desired, 2
			return true
		}
	}

	return panelPointer(in, x0, y0, ui.ExchangeWidth, ui.ExchangeHeight)
}

func (a *App) syncExchangePlacement(w, h int) {
	if a.state == nil || a.exchangeUI == nil || a.inventoryUI == nil {
		return
	}
	if !a.state.Exchange.Active {
		a.exchange.active = false
		return
	}
	if !a.exchange.active {
		a.exchange.active = true
		a.placeExchangeBesideInventory(w, h)
	}
}
func (a *App) drawExchange(w, h int) {
	if a.exchangeUI == nil || !a.state.Exchange.Active {
		return
	}
	x := &a.state.Exchange
	name := a.msg.Format(12296, map[string]string{"v": fmt.Sprint(x.PartnerID)})
	if e := a.state.Entities[x.PartnerID]; e != nil && e.Shape != nil && e.Shape.Name != "" {
		name = e.Shape.Name
	}
	ownName := ""
	if a.state.Self.Shape != nil {
		ownName = a.state.Self.Shape.Name
	}
	a.exchangeUI.Draw(a.sprites, a.font, w, h, name, ownName, x.OwnMoney, x.OtherMoney, x.OwnReady, x.OtherReady, x.OwnConfirmed, x.OtherConfirmed)
	px, py := a.exchangeUI.Origin(w, h)
	a.clearTooltipUnderPanel(px, py, ui.ExchangeWidth, ui.ExchangeHeight)
	hoverAllowed := a.exchange.move == nil && !a.inventory.dragging && a.exchange.quantity == nil && !a.exchange.moneyOpen
	if top := a.topPersonalAt(a.lastMouseX, a.lastMouseY, w, h); top >= 0 && top != personalExchange {
		hoverAllowed = false
	}
	for side := 0; side < 2; side++ {
		for i := 0; i < proto.ExchangeSlots; i++ {
			it := x.Other[i]
			if side == 0 {
				it = x.Own[i].Item
			}
			if it.Type == 0 || it.Count == 0 {
				continue
			}
			cx, cy, _ := ui.TradeCell(side, i)
			if d := a.itemsItem(it.Type, it.TypeID); d != nil {
				instance := exchangeItemInstance(it)
				a.drawItemIcon(d, px+cx, py+cy, 32, white, &instance)
				if hoverAllowed && a.lastMouseX >= px+cx && a.lastMouseX < px+cx+32 && a.lastMouseY >= py+cy && a.lastMouseY < py+cy+32 {
					a.drawItemDetails(d, &instance, it.Count, px+cx, py+cy, w, h, "")
				}
			}
			if a.itemCount(it.Type, it.TypeID, it.Count) > 0 {
				text := fmt.Sprint(it.Count)
				a.font.Draw(a.sprites, text, px+cx+32-a.font.Width(text), py+cy+18, white, 32)
			}
		}
	}
	if m := a.exchange.move; m != nil && m.dragging {
		offer := x.Own[m.slot].Item
		if d := a.itemsItem(offer.Type, offer.TypeID); d != nil {
			a.drawItemIcon(d, a.lastMouseX-16, a.lastMouseY-16, 32, white, &proto.InventoryItem{Type: offer.Type, TypeID: offer.TypeID, Gems: offer.Gems})
		}
	}
}

func exchangeItemInstance(it proto.ExchangeItem) proto.InventoryItem {
	return proto.InventoryItem{Type: it.Type, TypeID: it.TypeID, Count: it.Count, Quality: it.Quality, Gems: it.Gems, Craft: it.Craft}
}

// placeExchangeBesideInventory opens the inventory in front and puts the
// trade window at its left, or at its right when there is no room, at the
// inventory's height (0x491506..0x491563).
func (a *App) placeExchangeBesideInventory(w, h int) {
	if a.inventoryUI == nil || a.exchangeUI == nil {
		return
	}
	if !a.inventory.open {
		a.inventory.open = true
		a.inventory.servicePosition = ui.WindowPosition{}
	}
	a.raisePersonal(personalInventory)
	a.raisePersonal(personalExchange)
	ix, iy := a.inventoryUI.Origin(w, h)
	x := ix - ui.ExchangeWidth
	if x < 0 && w-(ix+ui.InventoryWidth) > ix {
		x = ix + ui.InventoryWidth
	}
	a.exchangeUI.Position.Move(x, iy, w, h, ui.ExchangeWidth, ui.ExchangeHeight)
}
