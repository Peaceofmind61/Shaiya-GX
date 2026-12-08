package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

type exchangeMove struct {
	slot     uint8
	x, y     int
	dragging bool
}

type exchangeQuantity struct {
	partner uint32
	source  [2]uint8
	item    proto.InventoryItem
	slot    uint8
}

func (a *App) confirmedExchange(p []byte) {
	if a.state == nil {
		return
	}
	x, v := &a.state.Exchange, &a.exchange
	switch proto.Op(p) {
	case proto.ExchangeReady, proto.ExchangeConfirm:
		if revision, ok := proto.ExchangeUpdateRevision(p); ok && revision < x.Revision {
			return
		}
		if update, err := proto.DecodeExchangeUpdate(p); err == nil && (update.Kind == 3 || update.Kind == 1) {
			if v.pending && v.desired && update.Kind == 1 && (proto.Op(p) == proto.ExchangeReady && v.pendingKind == 1 && update.Value != 0 || proto.Op(p) == proto.ExchangeConfirm && v.pendingKind == 2 && update.Value == 0) {
				a.questMessageID(12410)
			}
			if proto.Op(p) == proto.ExchangeReady && v.pendingKind == 1 || proto.Op(p) == proto.ExchangeConfirm && v.pendingKind == 2 || update.Kind == 3 && update.Value != 0 {
				v.pending = false
			}
		}
	case proto.ExchangeStart:
		if x.Active {
			v.active = false
			a.inventory.open = true
			a.inventory.bag = max(a.inventory.bag, 1)
			a.skills.open = false
			a.status.open = false
		}
	case proto.ExchangeEnd:
		v.active = false
		v.quantity, v.moveNext, v.move = nil, nil, nil
		v.moneyOpen = false
		v.mutation = 0
		v.cancelSent = false
	case proto.ExchangeAdd:
		if offer, err := proto.DecodeExchangeOwnItem(p); err == nil && v.mutation == 1 && offer.Destination == v.slot {
			v.mutation = 0
		}
	case proto.ExchangeRemove, proto.ExchangeAddDest:
		var slot uint8
		valid := false
		if proto.Op(p) == proto.ExchangeRemove {
			if u, err := proto.DecodeExchangeUpdate(p); err == nil && u.Kind == 1 {
				slot, valid = u.Value, true
			}
		} else if n, _, err := proto.DecodeExchangePartnerItem(p); err == nil {
			slot, valid = n, true
		}
		if valid && slot < proto.ExchangeSlots && v.mutation == 2 && slot == v.slot && !x.PendingRemove[slot] {
			v.mutation = 0
			if q := v.moveNext; q != nil {
				v.moveNext = nil
				item, ok := a.state.Inventory[q.source]
				if ok && item.Type == q.item.Type && item.TypeID == q.item.TypeID && item.Count >= q.item.Count {
					a.sendExchangeOffer(q.source, item, q.slot, q.item.Count)
				}
			}
		}
	case proto.ExchangeAddMoney:
		if money, err := proto.DecodeExchangeMoney(p); err == nil && v.mutation == 3 && money.Kind == 1 {
			v.mutation = 0
		}
	}
	if x.Desync && x.Active && !v.cancelSent {
		v.cancelSent = true
		v.mutation = 0
		a.questMessageID(12076)
		if err := a.world.Send(proto.ExchangeReadyPacket(2)); err != nil {
			a.backToLoginID(12073)
		}
	}
}
func (a *App) exchangeCanEdit() bool {
	x, v := &a.state.Exchange, &a.exchange
	if !x.Active || a.state.Duel.Phase != game.DuelNone || a.state.Self.Dead || v.mutation != 0 || v.pending || v.cancelSent || a.inventory.pending || a.shop.pending || a.shop.quantity != nil {
		return false
	}
	if x.OwnReady || x.OwnConfirmed {
		a.questMessageID(12077)
		return false
	}
	return true
}
func (a *App) sendExchangeOffer(source [2]uint8, item proto.InventoryItem, slot uint8, count uint16) {
	if !a.exchangeCanEdit() || a.state.Inventory[source] != item || count == 0 || count > item.Count {
		return
	}
	if err := a.world.Send(proto.ExchangeAddPacket(source[0], source[1], count, slot)); err != nil {
		a.backToLoginID(12074)
		return
	}
	a.exchange.mutation, a.exchange.slot, a.exchange.deadline = 1, slot, a.clock+10
}
func (a *App) updateExchangeDrag(in *platform.Input, w, h int) bool {
	if m := a.exchange.move; m != nil {
		if absInt(in.MouseX-m.x) >= 4 || absInt(in.MouseY-m.y) >= 4 {
			m.dragging = true
		}
		if !in.Clicked && in.MouseDown {
			return true
		}
		a.exchange.move = nil
		if !in.Clicked || !m.dragging || !a.state.Exchange.Active {
			return true
		}
		x, y := a.exchangeUI.Origin(w, h)
		dest, hit := ui.TradeHit(in.MouseX-x, in.MouseY-y)
		if !a.exchangeCanEdit() {
			return true
		}
		returnToBag := false
		if !hit && a.inventory.open && a.inventoryUI != nil {
			ix, iy := a.inventoryUI.Origin(w, h)
			_, returnToBag = ui.InventoryHit(in.MouseX-ix, in.MouseY-iy, a.inventory.bag)
		}
		if !hit && !returnToBag || hit && (dest == int(m.slot) || a.state.Exchange.Own[dest].Item.Type != 0) {
			return true
		}
		offer := a.state.Exchange.Own[m.slot]
		item, ok := a.state.Inventory[offer.Source]
		if !ok || offer.Item.Count == 0 || offer.Item.Count > item.Count {
			return true
		}
		if err := a.world.Send(proto.ExchangeRemovePacket(m.slot)); err != nil {
			a.backToLoginID(12065)
			return true
		}
		a.state.MarkExchangeRemove(m.slot)
		// Preserve the full inventory snapshot for validation when the removal arrives.
		original := a.state.Inventory[offer.Source]
		if !returnToBag {
			a.exchange.moveNext = &exchangeQuantity{partner: a.state.Exchange.PartnerID, source: offer.Source, item: original, slot: uint8(dest)}
			a.exchange.moveNext.item.Count = offer.Item.Count
		}
		a.exchange.mutation, a.exchange.slot, a.exchange.deadline = 2, m.slot, a.clock+10
		return true
	}
	if a.exchangeUI == nil || a.state == nil || !a.state.Exchange.Active || !a.inventory.dragging || !in.Clicked {
		return false
	}
	// The wager is drawn below the stack; the trade window is part of it, so
	// only a window in front of it blocks the drop.
	if top := a.topPersonalAt(in.MouseX, in.MouseY, w, h); a.fullMapAt(in.MouseX, in.MouseY, w, h) || top >= 0 && top != personalExchange {
		return false
	}
	x, y := a.exchangeUI.Origin(w, h)
	slot, hit := ui.TradeHit(in.MouseX-x, in.MouseY-y)
	if !hit {
		return false
	}
	source := a.inventory.source
	item, ok := a.state.Inventory[source]
	a.inventory.dragging, a.inventory.selected = false, false
	if !ok || source[0] == 0 || !a.exchangeCanEdit() {
		return true
	}
	if item.Type == 27 || item.Type == 28 || item.Type == 29 {
		a.localizedNotice(1, 231, nil)
		return true
	}
	if a.state.Exchange.Own[slot].Item.Type != 0 {
		a.questMessageID(12078)
		return true
	}
	for _, offer := range a.state.Exchange.Own {
		if offer.Item.Type != 0 && offer.Source == source {
			a.questMessageID(12079)
			return true
		}
	}
	if item.Count > 1 {
		a.exchange.quantity = &exchangeQuantity{partner: a.state.Exchange.PartnerID, source: source, item: item, slot: uint8(slot)}
		a.quantityUI.Open(in.MouseX, in.MouseY, w, h, int(item.Count))
	} else {
		a.sendExchangeOffer(source, item, uint8(slot), 1)
	}
	return true
}
func (a *App) updateExchangeModal(in *platform.Input) {
	v := &a.exchange
	if a.state == nil || !a.state.Exchange.Active {
		v.quantity = nil
		v.moneyOpen = false
		return
	}
	if v.quantity != nil {
		q := v.quantity
		if a.state.Exchange.PartnerID != q.partner || a.state.Inventory[q.source] != q.item {
			v.quantity = nil
			return
		}
		count := a.quantityUI.Update(in)
		if count == 0 {
			return
		}
		v.quantity = nil
		if count > 0 {
			a.sendExchangeOffer(q.source, q.item, q.slot, uint16(count))
		}
		return
	}
	if v.moneyOpen && a.exchangeMoney != nil {
		money, done, cancel := a.exchangeMoney.Update(in)
		if !done {
			return
		}
		v.moneyOpen = false
		if cancel || !a.exchangeCanEdit() {
			return
		}
		amount := uint32(min(money, uint64(a.state.Details.Money)))
		if err := a.world.Send(proto.ExchangeMoneyPacket(amount)); err != nil {
			a.backToLoginID(12075)
			return
		}
		v.mutation, v.deadline = 3, a.clock+10
	}
}
