package world

import (
	"slices"
	"sync"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

// Duels follow CUser::PacketPVP 0x0047d0f0 and the PvP* routines:
//
//   - 0x2401 request (target id): the requester and the target are free
//     (no duel, no guild duel), on the zone, of the same country (any
//     country on maps 39 and 40); else 0x2402 result 2; a debuff on either
//     (PvPHaveDebuff) answers 0x2402 result 4. Otherwise both get 0x2401
//     (requester, target), the requester is state 1 and the target state 2
//     for 10 s (then 0x2402 result 3 to both, PvPChkLeaveByTime).
//   - 0x2402 answer (u8): 0 refuses (0x2402 result 0 to the requester); else
//     both go to state 5, the requester gets 0x2402 result 1 and both open
//     the wager window with 0x2407 (opponent, 0).
//   - The window (CExchangePvP): 0x240A adds bag/slot/count to one of 8
//     wager slots (not quest items, count up to the stack, no duplicates;
//     0x240A echo, 0x240D the item to the opponent), 0x240B removes one
//     (0x240B 1/2), 0x240C sets the gold (0x240C 1/2); every change cancels
//     the ready marks (0x2409 3, 1 to both). 0x2409 0 marks ready (0x2409
//     1/2, 0); when both are, ExchangePvP takes each wager out of its
//     owner's inventory (0x0213, 0x0206, 0x2408 0), the center is the
//     midpoint, state 3 for 5 s with 0x2403 (center x, z), then state 4
//     and 0x2404 (damage ledgers reset). 0x2409 1 cancels ready, 2 closes
//     the window (0x2408 2 / 3, both end).
//   - State 4: the two are hostile (IsTeam) and not team-usable for
//     anyone. 0x2406 gives up (GX: a defeat, the opponent wins); leaving the 40-unit
//     circle around the center 0x2406 1; another attacker or a mob hitting
//     either, or a death that is not the duel's, 0x2406 3; leaving the zone
//     0x2406 0 to the opponent. In all of these each wager drops back for
//     its owner (ItemDropPvP). In state 5 those events close the window
//     (0x2408 2 / 3) and in states 1-2 cancel the request (0x2402 3).
//     GX: disconnecting or logging out of a started duel is a defeat, and
//     wagers leave both inventories only with both sessions held.
//   - A death whose top damager is the opponent (PvPGetDeathType 4) is
//     PvPChkLoseDeath: both wagers drop for the winner, victories + 1 and
//     defeats + 1 (up to 0xFFFF), 0x2405 1 to the winner and 2 to the
//     loser; no exp, kill or item drop, and the death keeps the exp, the
//     item buffs (m_nVehicleStatus -1).
//
// The wager window starts with a fresh midpoint for its 40-unit check.

const (
	duelNone      = 0
	duelAsking    = 1
	duelAsked     = 2
	duelCountdown = 3
	duelFighting  = 4
	duelWindow    = 5

	duelRequestTime   = 10 * time.Second
	duelCountdownTime = 5 * time.Second
	duelRange         = 40
	duelWagerSlots    = 8
	duelCountCap      = 0xFFFF
)

type duelPick struct {
	Bag, Slot uint8
	Count     uint16
	Item      db.Item
}

// duelState is a user's CExchangePvP and PvP fields (guarded by duelMu).
type duelState struct {
	state     int
	opponent  uint32
	deadline  time.Time
	center    [2]float32 // kept after the duel, as the original
	picks     [duelWagerSlots]*duelPick
	money     uint32
	ready     bool
	held      []db.Item
	heldMoney uint32
	// Guild duel (CUser +0x54e4 opposing guild, +0x54e8 center, +0x54f8
	// enrolled, +0x54fc active).
	gOpp    uint32
	gCenter [2]float32
	gJoined bool
	gActive bool
}

var duelMu sync.Mutex

func duelPacket(op packet.Opcode, write func(*packet.Writer)) []byte {
	w := packet.New(op)
	if write != nil {
		write(w)
	}
	return w.MustFinish()
}

func duelResult(op packet.Opcode, result uint8, id uint32) []byte {
	return duelPacket(op, func(w *packet.Writer) { w.U8(result); w.U32(id) })
}

func duelByte(op packet.Opcode, v uint8) []byte {
	return duelPacket(op, func(w *packet.Writer) { w.U8(v) })
}

// pendingDuelEnd asks a session to finish PvPModeEnd's own part.
type pendingDuelEnd struct{ ledger, debuffs, stopAttack bool }

func (p *ConnectedPlayer) queueDuelEnd(e pendingDuelEnd) {
	p.mailMu.Lock()
	if len(p.duelEnds) >= maxPendingCombat {
		p.mailMu.Unlock()
		p.mailboxOverflow()
		return
	}
	p.duelEnds = append(p.duelEnds, e)
	p.mailMu.Unlock()
}

func (p *ConnectedPlayer) takeDuelEnds() []pendingDuelEnd {
	p.mailMu.Lock()
	defer p.mailMu.Unlock()
	e := p.duelEnds
	p.duelEnds = nil
	return e
}

// duelStateOf reads a user's duel state and opponent.
func duelStateOf(p *ConnectedPlayer) (int, uint32) {
	duelMu.Lock()
	defer duelMu.Unlock()
	return p.duel.state, p.duel.opponent
}

// duelFoes reports two users fighting each other (IsTeam's duel case).
func duelFoes(a, b *ConnectedPlayer) bool {
	duelMu.Lock()
	defer duelMu.Unlock()
	return a.duel.state == duelFighting && a.duel.opponent == b.CharacterID
}

// inActiveDuel is IsTeamUsable's state-4 check.
func inActiveDuel(p *ConnectedPlayer) bool {
	duelMu.Lock()
	defer duelMu.Unlock()
	return p.duel.state == duelFighting
}

// modeEnd is PvPModeEnd under duelMu (the debuffs and the ledger are
// cleared in the user's own session).
func (p *ConnectedPlayer) modeEndLocked() {
	p.gmDuel.Store(false)
	p.duel.state, p.duel.opponent, p.duel.deadline = duelNone, 0, time.Time{}
	p.duel.picks, p.duel.money, p.duel.ready = [duelWagerSlots]*duelPick{}, 0, false
	p.queueDuelEnd(pendingDuelEnd{ledger: true, debuffs: true, stopAttack: true})
}

// dropWagerLocked is ItemDropPvP: src's held wager lies at owner's feet,
// owned by owner alone.
func dropWagerLocked(src, owner *ConnectedPlayer) {
	held, money := src.duel.held, src.duel.heldMoney
	src.duel.held, src.duel.heldMoney = nil, 0
	if owner == nil || (len(held) == 0 && money == 0) {
		return
	}
	mapID := owner.MapID()
	x, z := owner.PositionXZ()
	place := func(mi MapItem) {
		mi.ID, mi.OwnerID, mi.NoParty, mi.DroppedAt = nextMapItemID(), owner.CharacterID, true, time.Now()
		mi.PosX, mi.PosZ = dropPosition(x, z)
		addMapItem(mapID, mi)
		dispatchItemEnter(mapID, &mi, "0x0401 duel wager drop")
	}
	if money > 0 {
		place(MapItem{Item: db.Item{Type: moneyItemType, Count: 1}, Money: money})
	}
	for _, it := range held {
		place(MapItem{Item: it})
	}
}

// endDuelLocked ends a duel for both with each wager back to its owner;
// msg builds what each side receives (nil sends nothing).
func endDuelLocked(a, b *ConnectedPlayer, toA, toB []byte, label string) {
	if b != nil {
		dropWagerLocked(b, b)
		b.modeEndLocked()
		if toB != nil {
			b.Send(toB, label)
		}
	}
	dropWagerLocked(a, a)
	a.modeEndLocked()
	if toA != nil {
		a.Send(toA, label)
	}
}

// duelLeave is the shared shape of PvPChkLeaveByAttack / ByDeath /
// ByZoneLeave for p; fightCode is the 0x2406 result, toSelf whether p
// also gets it.
func duelLeave(p *ConnectedPlayer, fightCode uint8, toSelf bool) {
	duelMu.Lock()
	defer duelMu.Unlock()
	st := p.duel.state
	if st == duelNone {
		return
	}
	o := FindPlayerByID(p.duel.opponent)
	if o == nil {
		return
	}
	switch st {
	case duelAsking, duelAsked:
		id := p.CharacterID
		if st == duelAsking {
			id = o.CharacterID
		}
		frame := duelResult(0x2402, 3, id)
		o.modeEndLocked()
		p.modeEndLocked()
		o.Send(frame, "0x2402 duel request cancelled")
		p.Send(frame, "0x2402 duel request cancelled")
	case duelCountdown, duelFighting:
		frame := duelResult(0x2406, fightCode, p.CharacterID)
		var self []byte
		if toSelf {
			self = frame
		}
		endDuelLocked(p, o, self, frame, "0x2406 duel ended")
	case duelWindow:
		o.modeEndLocked()
		p.modeEndLocked()
		p.Send(duelByte(0x2408, 2), "0x2408 duel window closed")
		o.Send(duelByte(0x2408, 3), "0x2408 duel window closed")
	}
}

// duelHitBy is PvPChkLeaveByAttack when attacker (0 for a mob) hits p.
func duelHitBy(p *ConnectedPlayer, attacker uint32) {
	if p == nil {
		return
	}
	st, opp := duelStateOf(p)
	if st == duelNone || (attacker != 0 && opp == attacker) {
		return
	}
	duelLeave(p, 3, true)
}

// handleDuel dispatches 0x2401-0x240C.
func (s *Session) handleDuel(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil || s.char == nil {
		return
	}
	switch op {
	case 0x2401:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.duelRequest(id)
		}
	case 0x2402:
		if len(p) >= 3 {
			s.duelAnswer(p[2] != 0)
		}
	case 0x2406:
		s.duelGiveUp()
	case 0x2409:
		if len(p) >= 3 {
			s.duelReady(p[2])
		}
	case 0x240A:
		if len(p) >= 6 {
			r := packet.NewReader(p)
			bag, slot, count, dest := r.U8(), r.U8(), r.Count(), r.U8()
			if r.Err() == nil {
				s.duelAddItem(bag, slot, count, dest)
			}
		}
	case 0x240B:
		if len(p) >= 3 {
			s.duelRemoveItem(p[2])
		}
	case 0x240C:
		if len(p) >= 6 {
			m, _ := packet.U32(p[2:])
			s.duelMoney(m)
		}
	}
}

func (s *Session) duelRequest(target uint32) {
	me, ch := s.player, s.char
	t := FindPlayerByID(target)
	if t != nil && !me.canSee(t) {
		return
	}
	// A GM nobody can hit or see would duel a player with an unfair advantage;
	// between GMs the /char and /attack switches do not matter.
	gmPair := t != nil && me.IsAdmin && t.IsAdmin
	if !gmPair && s.gmUntargetable() {
		s.gmReply("GM: use /char off and /attack off before dueling.")
		return
	}
	// PacketPVP 0x2401: nothing from a mounted requester (m_nVehicleStatus,
	// casting included); an exchange also blocks a request in GX.
	if me.vehicleState().State != proto.VehicleOff || tradeFor(me.CharacterID) != nil {
		return
	}
	duelMu.Lock()
	defer duelMu.Unlock()
	if me.duel.state != duelNone || me.guildDuelState() != 0 {
		return
	}
	mapOK := realMap(ch.MapID) == 39 || realMap(ch.MapID) == 40
	if t == nil || t == me || t.gone() || me.gone() || t.MapID() != ch.MapID || t.duel.state != duelNone || t.guildDuelState() != 0 ||
		!gmPair && t.immune.Load() || t.vehicleState().State != proto.VehicleOff || tradeFor(target) != nil ||
		(t.Faction() != s.faction && !mapOK) {
		s.send(duelResult(0x2402, 2, target), "0x2402 duel refused")
		return
	}
	if t.debuffed.Load() || me.debuffed.Load() {
		s.send(duelResult(0x2402, 4, target), "0x2402 duel refused (debuff)")
		return
	}
	deadline := time.Now().Add(duelRequestTime)
	me.duel.state, me.duel.opponent, me.duel.deadline = duelAsking, target, deadline
	t.duel.state, t.duel.opponent, t.duel.deadline = duelAsked, ch.ID, deadline
	frame := duelPacket(0x2401, func(w *packet.Writer) { w.U32(ch.ID); w.U32(target) })
	s.send(frame, "0x2401 duel request")
	t.Send(frame, "0x2401 duel request")
}

func (s *Session) duelAnswer(accept bool) {
	me := s.player
	duelMu.Lock()
	defer duelMu.Unlock()
	if me.duel.state != duelAsked {
		return
	}
	r := FindPlayerByID(me.duel.opponent)
	if r == nil {
		return
	}
	if !accept {
		r.duel.state, r.duel.opponent, r.duel.deadline = duelNone, 0, time.Time{}
		me.duel.state, me.duel.opponent, me.duel.deadline = duelNone, 0, time.Time{}
		r.Send(duelResult(0x2402, 0, me.CharacterID), "0x2402 duel refused")
		return
	}
	x, z := r.PositionXZ()
	center := [2]float32{(s.char.PosX + x) / 2, (s.char.PosZ + z) / 2}
	for _, p := range []*ConnectedPlayer{me, r} {
		p.duel.state, p.duel.deadline, p.duel.center = duelWindow, time.Time{}, center
		p.duel.picks, p.duel.money, p.duel.ready = [duelWagerSlots]*duelPick{}, 0, false
	}
	r.Send(duelResult(0x2402, 1, me.CharacterID), "0x2402 duel accepted")
	open := func(peer uint32) []byte {
		return duelPacket(0x2407, func(w *packet.Writer) { w.U32(peer); w.U8(0) })
	}
	me.Send(open(r.CharacterID), "0x2407 duel window")
	r.Send(open(me.CharacterID), "0x2407 duel window")
}

// duelGiveUp concedes the fight: the opponent wins it as if they had killed
// this user (the original only cancelled the duel).
func (s *Session) duelGiveUp() {
	me := s.player
	duelMu.Lock()
	opponent := me.duel.opponent
	fighting := me.duel.state == duelFighting
	duelMu.Unlock()
	if !fighting {
		return
	}
	s.duelLose(FindPlayerByID(opponent))
}

// windowPeerLocked returns the opponent while both are in the window.
func (s *Session) windowPeerLocked() *ConnectedPlayer {
	me := s.player
	if me.duel.state != duelWindow {
		return nil
	}
	o := FindPlayerByID(me.duel.opponent)
	if o == nil || o.duel.state != duelWindow {
		return nil
	}
	return o
}

// cancelReadyLocked is ExchangeCancleReadyPvP.
func cancelReadyLocked(a, b *ConnectedPlayer) {
	if !a.duel.ready && !b.duel.ready {
		return
	}
	a.duel.ready, b.duel.ready = false, false
	frame := duelPacket(0x2409, func(w *packet.Writer) { w.U8(3); w.U8(1) })
	a.Send(frame, "0x2409 duel ready cancelled")
	b.Send(frame, "0x2409 duel ready cancelled")
}

func (s *Session) duelReady(action uint8) {
	me := s.player
	duelMu.Lock()
	defer duelMu.Unlock()
	o := s.windowPeerLocked()
	if o == nil {
		return
	}
	switch action {
	case 0:
		me.duel.ready = true
		s.send(duelPacket(0x2409, func(w *packet.Writer) { w.U8(1); w.U8(0) }), "0x2409 duel ready")
		o.Send(duelPacket(0x2409, func(w *packet.Writer) { w.U8(2); w.U8(0) }), "0x2409 duel ready")
		s.tryStartDuelLocked(o)
	case 1:
		cancelReadyLocked(me, o)
	case 2:
		s.send(duelByte(0x2408, 2), "0x2408 duel window closed")
		o.Send(duelByte(0x2408, 3), "0x2408 duel window closed")
		o.modeEndLocked()
		me.modeEndLocked()
	}
}

func (s *Session) duelAddItem(bag, slot uint8, count uint16, wslot uint8) {
	me := s.player
	duelMu.Lock()
	defer duelMu.Unlock()
	o := s.windowPeerLocked()
	if o == nil || count == 0 || wslot >= duelWagerSlots || me.duel.picks[wslot] != nil ||
		bag < InventoryFirstBag || bag > InventoryLastBag || slot >= InventorySlotCount {
		return
	}
	i := findItem(s.items, bag, slot)
	if i < 0 {
		return
	}
	it := s.items[i]
	if realType(it.Type) == 27 || itemBound(it) != 0 || it.Count < count {
		return
	}
	for _, pk := range me.duel.picks {
		if pk != nil && pk.Bag == bag && pk.Slot == slot {
			return
		}
	}
	cancelReadyLocked(me, o)
	me.duel.picks[wslot] = &duelPick{Bag: bag, Slot: slot, Count: count, Item: it}
	s.send(duelPacket(0x240A, func(w *packet.Writer) { w.U8(bag); w.U8(slot); w.Count(count); w.U8(wslot) }), "0x240A duel wager item")
	o.Send(duelPacket(0x240D, func(w *packet.Writer) {
		w.U8(wslot)
		writeOffered(w, &offeredItem{Item: it, Count: count})
	}), "0x240D duel wager item (opponent)")
}

func (s *Session) duelRemoveItem(wslot uint8) {
	me := s.player
	duelMu.Lock()
	defer duelMu.Unlock()
	o := s.windowPeerLocked()
	if o == nil || wslot >= duelWagerSlots || me.duel.picks[wslot] == nil {
		return
	}
	cancelReadyLocked(me, o)
	me.duel.picks[wslot] = nil
	s.send(duelPacket(0x240B, func(w *packet.Writer) { w.U8(1); w.U8(wslot) }), "0x240B duel wager removed")
	o.Send(duelPacket(0x240B, func(w *packet.Writer) { w.U8(2); w.U8(wslot) }), "0x240B duel wager removed")
}

func (s *Session) duelMoney(m uint32) {
	me := s.player
	duelMu.Lock()
	defer duelMu.Unlock()
	o := s.windowPeerLocked()
	if o == nil {
		return
	}
	m = min(m, s.char.Money) // as an exchange offer
	cancelReadyLocked(me, o)
	me.duel.money = m
	s.send(duelPacket(0x240C, func(w *packet.Writer) { w.U8(1); w.U32(m) }), "0x240C duel wager gold")
	o.Send(duelPacket(0x240C, func(w *packet.Writer) { w.U8(2); w.U32(m) }), "0x240C duel wager gold")
}

// wagerHolds reports that the picked item is still the one in its slot.
func wagerHolds(items []db.Item, pk *duelPick) bool {
	i := findItem(items, pk.Bag, pk.Slot)
	if i < 0 {
		return false
	}
	it, was := items[i], pk.Item
	return it.UID == was.UID && it.Type == was.Type && it.TypeID == was.TypeID && it.Quality == was.Quality &&
		it.Gems == was.Gems && it.CraftName == was.CraftName && it.Count >= pk.Count
}

// pruneWagerLocked is CUser::ExchangeItemRemove: a wagered item that was
// moved, dropped, stored, spent or altered leaves the window, so the other
// side never accepts one thing and receives another. False if any left.
func pruneWagerLocked(p, o *ConnectedPlayer, items []db.Item) bool {
	kept := true
	for i, pk := range p.duel.picks {
		if pk == nil || wagerHolds(items, pk) {
			continue
		}
		kept = false
		cancelReadyLocked(p, o)
		p.duel.picks[i] = nil
		p.Send(duelPacket(0x240B, func(w *packet.Writer) { w.U8(1); w.U8(uint8(i)) }), "0x240B duel wager removed")
		o.Send(duelPacket(0x240B, func(w *packet.Writer) { w.U8(2); w.U8(uint8(i)) }), "0x240B duel wager removed")
	}
	return kept
}

// duelSyncWager runs after every client request while the window is open.
func (s *Session) duelSyncWager() {
	if s.player == nil {
		return
	}
	duelMu.Lock()
	defer duelMu.Unlock()
	if o := s.windowPeerLocked(); o != nil {
		pruneWagerLocked(s.player, o, s.items)
	}
}

// closesDuelWindow lists the requests whose handlers call
// CUser::CancleActionExc: moving, picking up or dropping an item (0x0204-6),
// using or repairing one (0x050A, 0x0554, 0x0557, 0x0559), the NPC shop
// (0x0702/3), gems (0x0801-8), quests (0x09xx) and the personal shop
// (0x23xx). The market's own request is refused during any duel.
func closesDuelWindow(op packet.Opcode) bool {
	switch op {
	case 0x0204, 0x0205, 0x0206, 0x050A, 0x0554, 0x0557, 0x0559, 0x0702, 0x0703:
		return true
	}
	return op >= 0x0801 && op <= 0x0808 || op>>8 == 0x09 || op>>8 == 0x23
}

func (s *Session) duelCloseWindow() {
	if s.player == nil {
		return
	}
	duelMu.Lock()
	defer duelMu.Unlock()
	if o := s.windowPeerLocked(); o != nil {
		s.send(duelByte(0x2408, 2), "0x2408 duel window closed (action)")
		o.Send(duelByte(0x2408, 3), "0x2408 duel window closed (action)")
		o.modeEndLocked()
		s.player.modeEndLocked()
	}
}

// wagerPlan is ExchangePvP over one inventory, computed without touching it.
type wagerPlan struct {
	items, held []db.Item
	packets     [][]byte
	gold        uint32
}

// planWager takes the gold (up to what the owner has) and each picked item;
// a partial stack becomes a new item without quality or gems.
func planWager(d *duelState, items []db.Item, money uint32) wagerPlan {
	plan := wagerPlan{items: slices.Clone(items), gold: min(d.money, money)}
	for _, pk := range d.picks {
		if pk == nil {
			continue
		}
		i := findItem(plan.items, pk.Bag, pk.Slot)
		if i < 0 {
			continue
		}
		it := &plan.items[i]
		def := db.MustDefs().Item(it.Type, it.TypeID)
		if (def != nil && def.Count == 1 && it.Count == 1) || pk.Count == it.Count {
			held := *it
			held.UID, held.Bag, held.Slot = 0, 0, 0
			plan.held = append(plan.held, held)
			plan.packets = append(plan.packets, buildRemoveItem(it, true))
			plan.items = append(plan.items[:i], plan.items[i+1:]...)
			continue
		}
		if pk.Count > it.Count {
			continue
		}
		it.Count -= pk.Count
		plan.held = append(plan.held, db.Item{Type: it.Type, TypeID: it.TypeID, Count: pk.Count, MakeTime: time.Now(), MakeType: "T"})
		plan.packets = append(plan.packets, buildRemoveItem(it, false))
	}
	return plan
}

func (p wagerPlan) change(charID uint32, before []db.Item) db.WagerChange {
	return db.WagerChange{CharID: charID, Before: before, After: p.items, Gold: p.gold}
}

func (d *duelState) hold(p wagerPlan) {
	d.held, d.heldMoney = p.held, p.gold
	d.picks = [duelWagerSlots]*duelPick{}
}

// Wager rule: inventories only change with both sessions held, so neither one
// ever works on a stale copy. Anything doubtful leaves the duel unstarted, and
// once it has started, walking out costs the wager: losing items is preferred
// over any chance of copying them.

// gone reports a user whose client is no longer connected.
func (p *ConnectedPlayer) gone() bool {
	return p.owner != nil && p.owner.out != nil && p.owner.out.disconnected.Load()
}

// tryStartDuelLocked takes both wagers once both sides are ready. It holds the
// opponent's session while doing so; when that session is busy it returns and
// tickDuel tries again.
func (s *Session) tryStartDuelLocked(o *ConnectedPlayer) {
	me := s.player
	if !me.duel.ready || !o.duel.ready {
		return
	}
	other := o.owner
	if other == nil || other == s || !other.stateMu.TryLock() {
		return
	}
	defer other.stateMu.Unlock()
	if other.player != o || other.char == nil || other.dead || s.dead ||
		other.persistenceFailed || s.persistenceFailed || o.gone() || me.gone() {
		cancelReadyLocked(me, o)
		return
	}
	mineOK := pruneWagerLocked(me, o, s.items)
	if theirsOK := pruneWagerLocked(o, me, other.items); !mineOK || !theirsOK {
		return
	}
	mine := planWager(&me.duel, s.items, s.char.Money)
	theirs := planWager(&o.duel, other.items, other.char.Money)
	if err := db.CommitWagers(mine.change(s.char.ID, s.items), theirs.change(other.char.ID, other.items)); err != nil {
		s.logErr("duel wager transaction", err)
		cancelReadyLocked(me, o)
		return
	}
	s.takeWager(mine)
	other.takeWager(theirs)
	ox, oz := o.PositionXZ()
	center := [2]float32{(s.char.PosX + ox) / 2, (s.char.PosZ + oz) / 2}
	deadline := time.Now().Add(duelCountdownTime)
	for _, p := range []*ConnectedPlayer{me, o} {
		p.duel.state, p.duel.center, p.duel.deadline = duelCountdown, center, deadline
		p.gmDuel.Store(me.IsAdmin && o.IsAdmin)
	}
	frame := duelPacket(0x2403, func(w *packet.Writer) { w.F32(center[0]); w.F32(center[1]) })
	me.Send(frame, "0x2403 duel countdown")
	o.Send(frame, "0x2403 duel countdown")
}

// takeWager applies a committed wager to this session, whose lock is held.
func (s *Session) takeWager(p wagerPlan) {
	s.player.duel.hold(p)
	s.items = p.items
	s.char.Money -= p.gold
	if p.gold > 0 {
		s.syncPlayer()
		s.player.Send(buildSetMoney(s.char.Money), "0x0213 duel wager gold")
	}
	for _, frame := range p.packets {
		s.player.Send(frame, "0x0206 duel wager item")
	}
	s.player.UpdateItems(s.items)
	s.player.Send(duelByte(0x2408, 0), "0x2408 duel window done")
}

// duelForfeit ends a started duel as this user's defeat and cancels anything
// earlier. Disconnecting or logging out never gives a wager back.
func (s *Session) duelForfeit() {
	if s.player == nil || s.char == nil {
		return
	}
	state, opponent := duelStateOf(s.player)
	if (state == duelCountdown || state == duelFighting) && s.duelLose(FindPlayerByID(opponent)) {
		return
	}
	duelLeave(s.player, 0, false)
}

// tickDuel is PvPChkLeaveByTime and the session's part of PvPModeEnd.
func (s *Session) tickDuel() {
	me := s.player
	if me == nil || s.char == nil {
		return
	}
	debuffed := false
	for _, b := range s.buffs {
		if b.Effect == typeEffectDebuff {
			debuffed = true
		}
	}
	me.debuffed.Store(debuffed)
	me.immune.Store(s.invulnerable()) // a GM duel starts or ends
	for _, e := range me.takeDuelEnds() {
		if e.debuffs {
			s.removeEffects(func(b *ActiveBuff) bool { return b.Effect == typeEffectDebuff }, "(duel end)")
		}
		if e.ledger {
			s.damageLedger = nil
		}
		if e.stopAttack && s.autoAttackUser {
			s.autoAttack = false
		}
	}
	duelMu.Lock()
	defer duelMu.Unlock()
	if o := s.windowPeerLocked(); o != nil {
		s.tryStartDuelLocked(o)
	}
	d := &me.duel
	if d.state == duelNone || d.deadline.IsZero() || time.Now().Before(d.deadline) {
		return
	}
	o := FindPlayerByID(d.opponent)
	if o == nil {
		return
	}
	switch d.state {
	case duelAsking, duelAsked:
		id := me.CharacterID
		if d.state == duelAsking {
			id = o.CharacterID
		}
		frame := duelResult(0x2402, 3, id)
		o.modeEndLocked()
		me.modeEndLocked()
		o.Send(frame, "0x2402 duel request expired")
		me.Send(frame, "0x2402 duel request expired")
	case duelCountdown:
		for _, p := range []*ConnectedPlayer{me, o} {
			p.duel.state, p.duel.deadline = duelFighting, time.Time{}
			p.queueDuelEnd(pendingDuelEnd{ledger: true})
			p.Send(duelPacket(0x2404, nil), "0x2404 duel start")
		}
	}
}

// duelCheckMove is PvPChkLeaveByMove after this user moved.
func (s *Session) duelCheckMove() {
	me := s.player
	if me == nil {
		return
	}
	s.guildDuelCheckMove()
	duelMu.Lock()
	defer duelMu.Unlock()
	d := me.duel
	if DistanceXZ(d.center[0], d.center[1], s.char.PosX, s.char.PosZ) <= duelRange {
		return
	}
	switch d.state {
	case duelCountdown, duelFighting:
		frame := duelResult(0x2406, 1, me.CharacterID)
		endDuelLocked(me, FindPlayerByID(me.duel.opponent), frame, frame, "0x2406 duel left")
	case duelWindow:
		if o := FindPlayerByID(me.duel.opponent); o != nil {
			o.modeEndLocked()
			o.Send(duelByte(0x2408, 3), "0x2408 duel window closed (moved)")
		}
		me.modeEndLocked()
		s.send(duelByte(0x2408, 2), "0x2408 duel window closed (moved)")
	}
}

// duelDeath is PvPGetDeathType 4 + PvPChkLoseDeath for this (dead) user
// killed by winner; false when the death is not the duel's.
func (s *Session) duelDeath(winner *ConnectedPlayer) bool {
	if s.player == nil || winner == nil || !duelFoes(s.player, winner) || !s.duelLose(winner) {
		return false
	}
	s.duelDeathMark = true
	return true
}

// duelLose ends this user's fight with winner as a defeat.
func (s *Session) duelLose(winner *ConnectedPlayer) bool {
	me := s.player
	if me == nil || winner == nil {
		return false
	}
	duelMu.Lock()
	defer duelMu.Unlock()
	if me.duel.state != duelFighting && me.duel.state != duelCountdown || me.duel.opponent != winner.CharacterID {
		return false
	}
	dropWagerLocked(winner, winner)
	dropWagerLocked(me, winner)
	for _, p := range []*ConnectedPlayer{me, winner} {
		p.duel.state, p.duel.opponent, p.duel.deadline = duelNone, 0, time.Time{}
		p.gmDuel.Store(false)
		p.queueDuelEnd(pendingDuelEnd{ledger: true, debuffs: true, stopAttack: true})
	}
	if s.char.Defeats < duelCountCap {
		s.char.Defeats++
	}
	s.persist()
	s.send(buildKillCountUpdate(3, s.char.Defeats), "0x020E duel defeats")
	winner.queueDuelWin()
	winner.Send(duelByte(0x2405, 1), "0x2405 duel won")
	s.send(duelByte(0x2405, 2), "0x2405 duel lost")
	s.log.Printf("GX Server World duel lost character_id=%d winner_id=%d", s.char.ID, winner.CharacterID)
	return true
}

func (p *ConnectedPlayer) queueDuelWin() {
	p.mailMu.Lock()
	p.duelWins = min(p.duelWins+1, duelCountCap)
	p.mailMu.Unlock()
}

func (p *ConnectedPlayer) takeDuelWins() int {
	p.mailMu.Lock()
	defer p.mailMu.Unlock()
	n := p.duelWins
	p.duelWins = 0
	return n
}

// applyDuelWins books victories in the winner's session.
func (s *Session) applyDuelWins() {
	if s.player == nil || s.char == nil {
		return
	}
	n := s.player.takeDuelWins()
	if n == 0 {
		return
	}

	s.char.Victories = min(satAdd(s.char.Victories, uint32(n)), duelCountCap)
	s.persist()
	s.send(buildKillCountUpdate(2, s.char.Victories), "0x020E duel victories")
}

// guildDuelState is CUser +0x54e4 (non-zero in a guild duel), under duelMu.
func (p *ConnectedPlayer) guildDuelState() uint32 { return p.duel.gOpp }
