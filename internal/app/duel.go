package app

import (
	"fmt"
	"math"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

type duelView struct {
	requestSerial, resultSerial uint64
	inviteUntil, countdownUntil float64
	inviteText                  string
	quantity                    *exchangeQuantity
	moneyOpen, cancelSent       bool
	placed                      bool
	countdownShown              int   // last "the battle starts after" second printed
	outsideWarned               bool  // the leave-the-area warning was given
	requester                   bool  // self sent the request (0x71c3e0)
	gesture                     uint8 // victory/defeat motion owed after the battle (0x21fe5f0)
	mutation, slot              uint8
	deadline                    float64
}

func (a *App) confirmedDuel(p []byte) {
	if a.state == nil {
		return
	}
	d, v := &a.state.Duel, &a.duel
	switch proto.Op(p) {
	case proto.DuelRequest:
		if req, err := proto.DecodeDuelChallenge(p); err == nil {
			v.requester = req.Requester == a.state.SelfID
		}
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
		a.startDuelLight()
		v.countdownShown, v.outsideWarned = 6, false
		if v.requester { // 0x421c5a: "<t> accepted battle." for the requester only
			a.systemMessage(0, 5307, map[string]string{"t": a.duelEntityName(d.Opponent)})
		}
		v.countdownUntil = a.clock + 5
		v.quantity = nil
		v.moneyOpen = false
		v.mutation = 0
	case proto.DuelStart:
		if d.Phase == game.DuelFighting {
			if e := a.state.Entities[d.Opponent]; e != nil && e.Kind == game.KindUser {
				a.state.Target = d.Opponent
			}
			a.systemMessage(0, 5311, nil)       // "start battle!!" (0x421d88)
			a.playUISound("ui_challenge01.ogg") // native 0x421dcd: "start battle!!"
		}
	case proto.DuelAnswer:
		a.duelAnswerNotice(d.Result)
	case proto.DuelResult:
		a.playUISound("ui_challenge02.ogg") // native 0x422622: the battle is over
		a.duelResultNotice(d.Outcome)
	case proto.DuelEnd:
		a.playUISound("ui_challenge02.ogg")
		a.duelEndNotice(d.Result)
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
			name := a.msg.Format(12296, map[string]string{"v": fmt.Sprint(d.Opponent)})
			if e := a.state.Entities[d.Opponent]; e != nil && e.Shape != nil && e.Shape.Name != "" {
				name = e.Shape.Name
			}
			a.playUISound("ui_party001.ogg") // native 0x572e92 and friends: an incoming request
			// The original request reads "<name> requested battle to <self>."
			// with a second line counting the 10 seconds down.
			self := ""
			if a.state.Self.Shape != nil {
				self = a.state.Self.Shape.Name
			}
			v.inviteText = name + " requested battle to " + self + "."
			v.inviteUntil = a.clock + 10
			a.duelMessage.Open(duelInviteText(v.inviteText, v.inviteUntil-a.clock), true)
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
	a.duelMessage.Text = duelInviteText(v.inviteText, v.inviteUntil-a.clock)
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
	// The wager is a stacked window: only a window in front of it blocks.
	if top := a.topPersonalAt(in.MouseX, in.MouseY, w, h); a.fullMapAt(in.MouseX, in.MouseY, w, h) || top >= 0 && top != personalDuel {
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
		a.duel.placed = false
		return false
	}
	d, v := &a.state.Duel, &a.duel
	if !v.placed {
		// The wager is the trade window in duel mode, so it opens the same
		// way: beside the inventory and in front (0x491506).
		v.placed = true
		a.placeWagerBesideInventory(w, h)
	}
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
	if a.duelUI == nil || a.state == nil {
		return
	}
	d := &a.state.Duel
	if d.Phase == game.DuelCounting {
		seconds := max(0, int(math.Ceil(a.duel.countdownUntil-a.clock)))
		a.font.Draw(a.sprites, a.msg.Format(12298, map[string]string{"v": fmt.Sprint(seconds)}), w/2-60, 100, white, 160)
	}
}

// drawDuelWager draws the wager window in its place in the window stack.
func (a *App) drawDuelWager(w, h int) {
	if a.duelUI == nil || a.state == nil {
		return
	}
	d := &a.state.Duel
	if d.Phase != game.DuelWager {
		return
	}
	name := a.msg.Format(12296, map[string]string{"v": fmt.Sprint(d.Opponent)})
	if e := a.state.Entities[d.Opponent]; e != nil && e.Shape != nil && e.Shape.Name != "" {
		name = e.Shape.Name
	}
	ownName := ""
	if a.state.Self.Shape != nil {
		ownName = a.state.Self.Shape.Name
	}
	a.duelUI.Draw(a.sprites, a.font, w, h, name, ownName, d.OwnMoney, d.OtherMoney, d.OwnReady, d.OtherReady, false, false)
	x, y := a.duelUI.Origin(w, h)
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
				a.drawItemIcon(def, x+cx, y+cy, 32, white, &proto.InventoryItem{Type: it.Type, TypeID: it.TypeID, Gems: it.Gems})
			}
			if a.itemCount(it.Type, it.TypeID, it.Count) > 0 {
				text := fmt.Sprint(it.Count)
				a.font.Draw(a.sprites, text, x+cx+32-a.font.Width(text), y+cy+18, white, 32)
			}
		}
	}
}

// placeWagerBesideInventory opens the inventory in front and puts the wager
// window at its left, or at its right when there is no room (0x491506).
func (a *App) placeWagerBesideInventory(w, h int) {
	if a.inventoryUI == nil || a.duelUI == nil {
		return
	}
	a.raisePersonal(personalInventory)
	a.raisePersonal(personalDuel)
	ix, iy := a.inventoryUI.Origin(w, h)
	x := ix - ui.ExchangeWidth
	if x < 0 && w-(ix+ui.InventoryWidth) > ix {
		x = ix + ui.InventoryWidth
	}
	a.duelUI.Position.Move(x, iy, w, h, ui.ExchangeWidth, ui.ExchangeHeight)
}

// duelInviteText adds the countdown line of the battle request.
func duelInviteText(text string, left float64) string {
	return fmt.Sprintf("%s\n%dseconds left.", text, max(0, int(math.Ceil(left))))
}

func (a *App) duelEntityName(id uint32) string {
	if a.state.Entities != nil {
		if e := a.state.Entities[id]; e != nil && e.Shape != nil {
			return e.Shape.Name
		}
	}
	return ""
}

func (a *App) duelSelfName() string {
	if a.state.Self.Shape != nil {
		return a.state.Self.Shape.Name
	}
	return ""
}

// duelAnswerNotice reports a refused or failed battle request (0x2402,
// handler 0x565010): 0 refused, 2 unavailable, 3 no answer in time (shown to
// the requester), 4 a debuff. Each plays ui_error001.
func (a *App) duelAnswerNotice(r proto.DuelResponse) {
	p := map[string]string{"p": a.duelEntityName(r.Player)}
	id := 0
	switch r.Result {
	case 0:
		id = 5326
	case 2:
		id = 5327
	case 3:
		if r.Player != a.state.SelfID {
			id = 5328 // the battle is canceled as the opponent didn't respond
		}
	case 4:
		id = 5334
	}
	if id != 0 {
		a.systemMessage(7, id, p)
		a.playUISound("ui_error001.ogg")
	}
}

// duelResultNotice names the winner (0x2405 -> 0x4226b0): 1 the player, 2
// the opponent, 3 a draw.
func (a *App) duelResultNotice(outcome uint8) {
	switch outcome {
	case 1:
		a.systemMessage(7, 5310, map[string]string{"p": a.duelSelfName()})
		a.duel.gesture = duelVictory // 0x422759
	case 2:
		a.systemMessage(7, 5310, map[string]string{"p": a.duelEntityName(a.state.Duel.Opponent)})
	case 3:
		a.systemMessage(7, 5312, nil)
	}
}

// duelEndNotice explains a cancelled or abandoned battle (0x2406, handler
// 0x562b40): 0 the opponent left the zone, 1 someone left the allowed area,
// 2 someone gave up, 3 other interference.
func (a *App) duelEndNotice(r proto.DuelResponse) {
	opponent := a.duelEntityName(a.state.Duel.Opponent)
	switch r.Result {
	case 0:
		a.systemMessage(7, 5313, map[string]string{"p": opponent})
	case 1:
		if r.Player == a.state.SelfID {
			a.systemMessage(7, 5314, nil) // you left the allowed battle area
		} else {
			a.systemMessage(7, 5336, map[string]string{"p": opponent})
		}
	case 2:
		if r.Player == a.state.SelfID {
			a.systemMessage(7, 5310, map[string]string{"p": opponent})
			a.duel.gesture = duelDefeat // 0x562bd9
		} else {
			a.systemMessage(7, 5315, map[string]string{"p": opponent})
			a.systemMessage(7, 5310, map[string]string{"p": a.duelSelfName()})
			a.duel.gesture = duelVictory // 0x562c28
		}
	case 3:
		a.systemMessage(7, 5329, nil)
	}
}

// tickDuelNotices prints the countdown each second (5308, 0x421ba5) and warns
// once when the player strays more than 35 units from the centre during the
// countdown or the fight (5309, 0x421d0d).
func (a *App) tickDuelNotices() {
	if a.state == nil || a.wv == nil {
		return
	}
	d, v := &a.state.Duel, &a.duel
	a.playDuelGesture()
	if d.Phase == game.DuelCounting {
		left := int(max(0, v.countdownUntil+1-a.clock))
		if left < v.countdownShown {
			v.countdownShown = left
			a.systemMessage(0, 5308, map[string]string{"v": fmt.Sprint(left)})
		}
	}
	if d.Phase != game.DuelCounting && d.Phase != game.DuelFighting {
		return
	}
	dx, dz := a.wv.pos[0]-d.CenterX, a.wv.pos[2]-d.CenterZ
	if math.Hypot(float64(dx), float64(dz)) > 35 {
		if !v.outsideWarned {
			v.outsideWarned = true
			a.systemMessage(7, 5309, nil)
		}
	} else {
		v.outsideWarned = false
	}
}

// The battle's end leaves a motion pending (0x21fe5f0: 6 won, 0xd gave up).
// The idle handler 0x441dc9 sends it as 0x0506 with motion pending+0x6e, so
// the winner plays /victory and the one who gave up /defeat. It waits for an
// idle frame and is dropped without a message when the character cannot act.
const (
	duelVictory uint8 = 6 + 0x6e
	duelDefeat  uint8 = 0xd + 0x6e
)

func (a *App) playDuelGesture() {
	v := &a.duel
	if v.gesture == 0 || a.world == nil || a.wv == nil {
		return
	}
	if a.wv.moving || a.wv.self != nil && a.wv.self.PlayingAction(11) {
		return // not idle yet
	}
	motion := v.gesture
	v.gesture = 0
	s := &a.state.Self
	if s.Dead || s.Mounted || s.Sitting || a.wv.sitPending {
		return
	}
	if a.world.Send(proto.MotionPacket(motion)) != nil {
		a.backToLoginID(12094)
	}
}
