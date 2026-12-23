package world

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/binary"
	"fmt"
	"sync"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/logx"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

// Player-to-player trade (0x0A01-0x0A0A). The session that completes the
// trade commits both inventories and balances under both session state locks.

const tradeSlots = 8

// ps_game CUser movement cancels an active exchange beyond 10 planar units.
const tradeRange = 10

type offeredItem struct {
	Item  db.Item
	Count uint16
}

type tradeOffer struct {
	items     [tradeSlots]*offeredItem
	money     uint32
	ready     bool
	confirmed bool
}

type tradeSession struct {
	mu       sync.Mutex
	a, b     uint32
	offerA   tradeOffer
	offerB   tradeOffer
	token    [proto.ExchangeTokenSize]byte
	revision uint64
}

func (t *tradeSession) offer(id uint32) *tradeOffer {
	switch id {
	case t.a:
		return &t.offerA
	case t.b:
		return &t.offerB
	}
	return nil
}

func (t *tradeSession) partner(id uint32) uint32 {
	if id == t.a {
		return t.b
	}
	return t.a
}

func (t *tradeSession) unready() {
	t.offerA.ready, t.offerA.confirmed, t.offerB.ready, t.offerB.confirmed = false, false, false, false
}

var (
	tradeMu       sync.Mutex
	tradeRequests = map[uint32]uint32{} // requester -> target
	tradeSessions = map[uint32]*tradeSession{}
)

func tradeWithToken(frame []byte, token [proto.ExchangeTokenSize]byte, revision uint64) []byte {
	frame = append(frame, token[:]...)
	frame = binary.LittleEndian.AppendUint64(frame, revision)
	binary.LittleEndian.PutUint16(frame[:2], uint16(len(frame)))
	return frame
}

// proof and validProof are called with t.mu held, binding the check and state update.
func (t *tradeSession) proof() [proto.ExchangeProofSize]byte {
	snapshot := func(o *tradeOffer) proto.ExchangeSnapshot {
		result := proto.ExchangeSnapshot{Money: o.money}
		for i, it := range o.items {
			if it != nil {
				result.Items[i] = proto.ExchangeItem{Type: it.Item.Type, TypeID: it.Item.TypeID, Count: it.Count, Quality: it.Item.Quality, Gems: it.Item.Gems, Craft: it.Item.CraftName}
			}
		}
		return result
	}
	return proto.ExchangeProof(t.token, t.a, t.b, snapshot(&t.offerA), snapshot(&t.offerB))
}
func (t *tradeSession) validProof(proof []byte) bool {
	if len(proof) != proto.ExchangeProofSize {
		return false
	}
	expected := t.proof()
	return subtle.ConstantTimeCompare(proof, expected[:]) == 1
}

func tradeFor(id uint32) *tradeSession {
	tradeMu.Lock()
	defer tradeMu.Unlock()
	return tradeSessions[id]
}

func endTrade(t *tradeSession) bool {
	tradeMu.Lock()
	defer tradeMu.Unlock()
	if tradeSessions[t.a] != t || tradeSessions[t.b] != t {
		return false
	}
	delete(tradeSessions, t.a)
	delete(tradeSessions, t.b)
	return true
}

func tradePacket(op packet.Opcode, b ...byte) []byte {
	w := packet.New(op)
	w.Bytes(b)
	return w.MustFinish()
}

func buildTradeReady(kind uint8, canceled bool) []byte {
	return tradePacket(packet.ExchangeReady, kind, boolByte(canceled))
}

func buildTradeConfirm(kind uint8, confirmed bool) []byte {
	return tradePacket(packet.ExchangeConfirm, kind, boolByte(confirmed))
}

func boolByte(v bool) byte {
	if v {
		return 1
	}
	return 0
}

func sendTradeCancel(p *ConnectedPlayer) {
	p.Send(buildTradeReady(3, true), "0x0A05 exchange cancel")
	p.Send(buildTradeConfirm(1, false), "0x0A0A exchange cancel confirm (self)")
	p.Send(buildTradeConfirm(2, false), "0x0A0A exchange cancel confirm (partner)")
	p.Send(tradePacket(packet.ExchangeEnd, 1), "0x0A04 exchange end (canceled)")
}

func broadcastUnready(token [proto.ExchangeTokenSize]byte, revision uint64, players ...*ConnectedPlayer) {
	for _, p := range players {
		if p == nil {
			continue
		}
		p.Send(tradeWithToken(buildTradeReady(3, true), token, revision), "0x0A05 exchange offer changed")
		p.Send(tradeWithToken(buildTradeConfirm(1, false), token, revision), "0x0A0A exchange unconfirm 1")
		p.Send(tradeWithToken(buildTradeConfirm(2, false), token, revision), "0x0A0A exchange unconfirm 2")
	}
}

// tradeCancelForDisconnect drops pending requests and cancels any trade.
func tradeCancelForDisconnect(id uint32, log *logx.Logger) {
	tradeMu.Lock()
	delete(tradeRequests, id)
	for r, t := range tradeRequests {
		if t == id {
			delete(tradeRequests, r)
		}
	}
	t := tradeSessions[id]
	tradeMu.Unlock()
	if t == nil {
		return
	}
	partner := t.partner(id)
	if !endTrade(t) {
		return
	}
	if p := FindPlayerByID(partner); p != nil {
		sendTradeCancel(p)
	}
}

func buildTradeStart(partner uint32, token [proto.ExchangeTokenSize]byte, revision uint64) []byte {
	w := packet.New(packet.ExchangeStart)
	w.U32(partner)
	w.U8(0)
	w.Bytes(token[:])
	w.U64(revision)
	return w.MustFinish()
}

func tradePeersEligible(a, b *ConnectedPlayer) bool {
	return a != b && a.canSee(b) && b.canSee(a) && a.MapID() == b.MapID() && (a.Faction() == b.Faction() || a.MapID() == 42)
}

func tradeInRange(a, b *ConnectedPlayer) bool {
	ax, az := a.PositionXZ()
	bx, bz := b.PositionXZ()
	return DistanceXZ(ax, az, bx, bz) <= tradeRange
}

func cancelDistantTrade(me *ConnectedPlayer) {
	if me == nil {
		return
	}
	t := tradeFor(me.CharacterID)
	if t == nil {
		return
	}
	partner := FindPlayerByID(t.partner(me.CharacterID))
	if partner == nil || tradeInRange(me, partner) || !endTrade(t) {
		return
	}
	me.Send(tradePacket(packet.ExchangeEnd, 2), "0x0A04 exchange distance (moving player)")
	partner.Send(tradePacket(packet.ExchangeEnd, 3), "0x0A04 exchange distance (partner)")
}

func startTrade(a, b *ConnectedPlayer) {
	if !tradePeersEligible(a, b) || !tradeInRange(a, b) {
		a.Send(tradePacket(packet.ExchangeAnswer, 1), "0x0A02 exchange out of range")
		return
	}
	t := &tradeSession{a: a.CharacterID, b: b.CharacterID, revision: 1}
	if _, err := rand.Read(t.token[:]); err != nil {
		a.Send(tradePacket(packet.ExchangeAnswer, 1), "exchange secure token unavailable")
		return
	}
	initialToken := t.token
	tradeMu.Lock()
	if tradeSessions[t.a] != nil || tradeSessions[t.b] != nil ||
		FindPlayerByID(t.a) != a || FindPlayerByID(t.b) != b {
		tradeMu.Unlock()
		return
	}
	// Publish both start packets before either participant can mutate this pair.
	t.mu.Lock()
	tradeSessions[t.a], tradeSessions[t.b] = t, t
	tradeMu.Unlock()
	accepted := tradePacket(packet.ExchangeAnswer, 0)
	a.Send(accepted, "0x0A02 exchange accepted")
	b.Send(accepted, "0x0A02 exchange accepted")
	a.Send(buildTradeStart(b.CharacterID, initialToken, 1), "0x0A03 exchange start")
	b.Send(buildTradeStart(a.CharacterID, initialToken, 1), "0x0A03 exchange start")
	t.mu.Unlock()
}

// handleTradeRequest (0x0A01): target character id. Two crossing requests
// start the trade directly.
func (s *Session) handleTradeRequest(target uint32) {
	me := s.player
	if me == nil || target == me.CharacterID || tradeFor(me.CharacterID) != nil {
		return
	}
	// CUser::PacketExchange 0x0A01: a user of the same zone and country
	// that is not trading.
	other := FindPlayerByID(target)
	if st, _ := duelStateOf(me); st == duelWindow {
		return
	}
	if other == nil || !tradePeersEligible(me, other) || tradeFor(target) != nil {
		return
	}
	if st, _ := duelStateOf(other); st == duelWindow {
		return
	}
	if !tradeInRange(me, other) {
		me.Send(tradePacket(packet.ExchangeAnswer, 1), "0x0A02 exchange out of range")
		return
	}
	tradeMu.Lock()
	reciprocal := tradeRequests[target] == me.CharacterID
	if reciprocal {
		delete(tradeRequests, target)
		delete(tradeRequests, me.CharacterID)
	} else {
		// A legacy answer carries no requester ID. Keep at most one
		// outstanding invitation per recipient so it has a single meaning.
		for _, recipient := range tradeRequests {
			if recipient == target {
				tradeMu.Unlock()
				me.Send(tradePacket(packet.ExchangeAnswer, 1), "0x0A02 exchange invitation pending")
				return
			}
		}
		tradeRequests[me.CharacterID] = target
	}
	tradeMu.Unlock()
	if reciprocal {
		startTrade(me, other)
		return
	}
	w := packet.New(packet.ExchangeRequest)
	w.U32(me.CharacterID)
	other.Send(w.MustFinish(), "0x0A01 exchange request")
}

// handleTradeAnswer (0x0A02): the byte is "declined" (0 accepts).
func (s *Session) handleTradeAnswer(accepted bool) {
	me := s.player
	if me == nil {
		return
	}
	tradeMu.Lock()
	var requester uint32
	for r, t := range tradeRequests {
		if t == me.CharacterID {
			requester = r
			break
		}
	}
	delete(tradeRequests, requester)
	tradeMu.Unlock()
	if requester == 0 {
		return
	}
	other := FindPlayerByID(requester)
	if other == nil {
		return
	}
	if !accepted {
		other.Send(tradePacket(packet.ExchangeAnswer, 1), "0x0A02 exchange rejected")
		return
	}
	startTrade(other, me)
}

func writeOffered(w *packet.Writer, o *offeredItem) {
	if o == nil {
		w.Bytes(make([]byte, 2))
		w.Count(0)
		w.U16(0)
		w.Bytes(make([]byte, 6))
		w.FixedString("", 21)
		return
	}
	w.U8(o.Item.Type)
	w.U8(o.Item.TypeID)
	w.Count(o.Count)
	w.U16(o.Item.Quality)
	w.Bytes(o.Item.Gems[:])
	w.FixedString(o.Item.CraftName, 21)
}

func buildTradeAddDest(slot uint8, o *offeredItem) []byte {
	w := packet.New(packet.ExchangeAddDest)
	w.U8(slot)
	writeOffered(w, o)
	return w.MustFinish()
}

// mutateOffer applies fn to this player's offer, unreadies both sides and
// returns the partner (nil if offline).
func (s *Session) mutateOffer(fn func(*tradeOffer)) (*tradeSession, *ConnectedPlayer, [proto.ExchangeTokenSize]byte, uint64, bool) {
	var token [proto.ExchangeTokenSize]byte
	if _, err := rand.Read(token[:]); err != nil {
		return nil, nil, token, 0, false
	}
	me := s.player
	if me == nil {
		return nil, nil, token, 0, false
	}
	t := tradeFor(me.CharacterID)
	if t == nil {
		return nil, nil, token, 0, false
	}
	t.mu.Lock()
	if t.revision == ^uint64(0) {
		t.mu.Unlock()
		return nil, nil, token, 0, false
	}
	t.unready()
	fn(t.offer(me.CharacterID))
	t.token = token
	t.revision++
	revision := t.revision
	partnerID := t.partner(me.CharacterID)
	t.mu.Unlock()
	partner := FindPlayerByID(partnerID)
	broadcastUnready(token, revision, me, partner)
	return t, partner, token, revision, true
}

// handleTradeAdd (0x0A06): bag, slot, count, trade slot.
func (s *Session) handleTradeAdd(bag, slot uint8, count uint16, dest uint8) {
	if dest >= tradeSlots || bag == 0 || !isValidItemPosition(bag, slot) {
		return
	}
	i := findItem(s.items, bag, slot)
	if i < 0 {
		return
	}
	// 0x0A06: count 1..stack, not a quest item (real type 27), not offered
	// twice.
	it := s.items[i]
	if count == 0 || count > it.Count || realType(it.Type) == 27 || itemBound(it) != 0 {
		return
	}
	if t := tradeFor(s.char.ID); t != nil {
		t.mu.Lock()
		duplicate := false
		if off := t.offer(s.char.ID); off != nil {
			for _, x := range off.items {
				if x != nil && x.Item.UID == it.UID {
					duplicate = true
					break
				}
			}
		}
		t.mu.Unlock()
		if duplicate {
			return
		}
	}
	n := count
	o := &offeredItem{Item: it, Count: n}
	_, partner, token, revision, ok := s.mutateOffer(func(off *tradeOffer) { off.items[dest] = o })
	if !ok {
		return
	}
	w := packet.New(packet.ExchangeAdd)
	w.U8(bag)
	w.U8(slot)
	w.Count(n)
	w.U8(dest)
	s.send(tradeWithToken(w.MustFinish(), token, revision), "0x0A06 exchange add (self)")
	if partner != nil {
		partner.Send(tradeWithToken(buildTradeAddDest(dest, o), token, revision), "0x0A09 exchange add dest")
	}
}

func (s *Session) handleTradeRemove(dest uint8) {
	if dest >= tradeSlots {
		return
	}
	_, partner, token, revision, ok := s.mutateOffer(func(off *tradeOffer) { off.items[dest] = nil })
	if !ok {
		return
	}
	s.send(tradeWithToken(tradePacket(packet.ExchangeRemove, 1, dest), token, revision), "0x0A07 exchange remove (self)")
	if partner != nil {
		partner.Send(tradeWithToken(tradePacket(packet.ExchangeRemove, 2, dest), token, revision), "0x0A07 exchange remove (partner)")
	}
}

func buildTradeMoney(kind uint8, money uint32) []byte {
	w := packet.New(packet.ExchangeAddMoney)
	w.U8(kind)
	w.U32(money)
	return w.MustFinish()
}

func (s *Session) handleTradeMoney(requested uint32) {
	if s.char == nil {
		return
	}
	offered := min(requested, s.char.Money)
	_, partner, token, revision, ok := s.mutateOffer(func(off *tradeOffer) { off.money = offered })
	if !ok {
		return
	}
	s.send(tradeWithToken(buildTradeMoney(1, offered), token, revision), "0x0A08 exchange add money (self)")
	if partner != nil {
		partner.Send(tradeWithToken(buildTradeMoney(2, offered), token, revision), "0x0A08 exchange add money (partner)")
	}
}

// handleTradeReady (0x0A05): 0 ready, 1 unready, 2+ cancel.
func (s *Session) handleTradeReady(v uint8, proof []byte) {
	me := s.player
	if me == nil {
		return
	}
	t := tradeFor(me.CharacterID)
	if t == nil {
		return
	}
	partnerID := t.partner(me.CharacterID)
	partner := FindPlayerByID(partnerID)
	if v >= 2 {
		if !endTrade(t) {
			return
		}
		sendTradeCancel(me)
		if partner != nil {
			sendTradeCancel(partner)
		}
		return
	}
	if v == 1 {
		var token [proto.ExchangeTokenSize]byte
		if _, err := rand.Read(token[:]); err != nil {
			if endTrade(t) {
				sendTradeCancel(me)
				if partner != nil {
					sendTradeCancel(partner)
				}
			}
			return
		}
		t.mu.Lock()
		if t.revision == ^uint64(0) {
			t.mu.Unlock()
			if endTrade(t) {
				sendTradeCancel(me)
				if partner != nil {
					sendTradeCancel(partner)
				}
			}
			return
		}
		t.unready()
		t.token = token
		t.revision++
		revision := t.revision
		t.mu.Unlock()
		frame := tradeWithToken(buildTradeReady(3, true), token, revision)
		me.Send(frame, "exchange readiness revoked")
		if partner != nil {
			partner.Send(frame, "exchange readiness revoked")
		}
		me.Send(tradeWithToken(buildTradeConfirm(3, false), token, revision), "exchange confirmations cleared")
		if partner != nil {
			partner.Send(tradeWithToken(buildTradeConfirm(3, false), token, revision), "exchange confirmations cleared")
		}
		return
	}
	t.mu.Lock()
	if !t.validProof(proof) {
		ready := t.offer(me.CharacterID).ready
		token, revision := t.token, t.revision
		t.mu.Unlock()
		s.send(tradeWithToken(buildTradeReady(1, !ready), token, revision), "exchange rejected stale readiness")
		return
	}
	t.offer(me.CharacterID).ready = true
	done := t.offerA.ready && t.offerB.ready && t.offerA.confirmed && t.offerB.confirmed
	token, revision := t.token, t.revision
	t.mu.Unlock()
	s.send(tradeWithToken(buildTradeReady(1, false), token, revision), "0x0A05 exchange ready (self)")
	if partner != nil {
		partner.Send(tradeWithToken(buildTradeReady(2, false), token, revision), "0x0A05 exchange ready (partner)")
	}
	if done && partner != nil {
		queueTradeCommit(t)
	}
}

// handleTradeConfirm (0x0A0A): confirmed flag.
func (s *Session) handleTradeConfirm(confirmed bool, proof []byte) {
	me := s.player
	if me == nil {
		return
	}
	t := tradeFor(me.CharacterID)
	if t == nil {
		return
	}
	partner := FindPlayerByID(t.partner(me.CharacterID))
	if !confirmed {
		var token [proto.ExchangeTokenSize]byte
		if _, err := rand.Read(token[:]); err != nil {
			if endTrade(t) {
				sendTradeCancel(me)
				if partner != nil {
					sendTradeCancel(partner)
				}
			}
			return
		}
		t.mu.Lock()
		if t.revision == ^uint64(0) {
			t.mu.Unlock()
			if endTrade(t) {
				sendTradeCancel(me)
				if partner != nil {
					sendTradeCancel(partner)
				}
			}
			return
		}
		t.offerA.confirmed, t.offerB.confirmed = false, false
		t.token = token
		t.revision++
		revision := t.revision
		t.mu.Unlock()
		frame := tradeWithToken(buildTradeConfirm(3, false), token, revision)
		me.Send(frame, "exchange confirmation revoked")
		if partner != nil {
			partner.Send(frame, "exchange confirmation revoked")
		}
		return
	}
	t.mu.Lock()
	if confirmed && !t.validProof(proof) {
		current := t.offer(me.CharacterID).confirmed
		token, revision := t.token, t.revision
		t.mu.Unlock()
		s.send(tradeWithToken(buildTradeConfirm(1, current), token, revision), "exchange rejected stale confirmation")
		return
	}
	if confirmed && !t.offer(me.CharacterID).ready {
		confirmed = false
	}
	t.offer(me.CharacterID).confirmed = confirmed
	done := t.offerA.ready && t.offerB.ready && t.offerA.confirmed && t.offerB.confirmed
	token, revision := t.token, t.revision
	t.mu.Unlock()
	s.send(tradeWithToken(buildTradeConfirm(1, confirmed), token, revision), "0x0A0A exchange confirm (self)")
	if partner != nil {
		partner.Send(tradeWithToken(buildTradeConfirm(2, confirmed), token, revision), "0x0A0A exchange confirm (partner)")
	}
	if done && partner != nil {
		queueTradeCommit(t)
	}
}

func offerValid(items []db.Item, o *tradeOffer, money uint32) bool {
	if o.money > money {
		return false
	}
	totals := map[int64]int{}
	for _, it := range o.items {
		if it == nil {
			continue
		}
		i := findItemByUID(items, it.Item.UID)
		if i < 0 || it.Count == 0 {
			return false
		}
		current := items[i]
		original := it.Item
		if current.Bag == 0 || !isValidItemPosition(current.Bag, current.Slot) ||
			current.Type != original.Type || current.TypeID != original.TypeID ||
			current.Quality != original.Quality || current.Gems != original.Gems || current.CraftName != original.CraftName {
			return false
		}
		totals[current.UID] += int(it.Count)
	}
	for uid, n := range totals {
		i := findItemByUID(items, uid)
		if i < 0 || int(items[i].Count) < n {
			return false
		}
	}
	return true
}

func offerFits(receiver []db.Item, o *tradeOffer) bool {
	sim := append([]db.Item(nil), receiver...)
	for _, it := range o.items {
		if it == nil {
			continue
		}
		ms := maxStackOf(it.Item.Type, it.Item.TypeID)
		if !wouldFit(sim, &it.Item, it.Count, ms) {
			return false
		}
		// wouldFit works on its own copy; account for the placement here.
		tpl := it.Item
		tpl.UID = 0
		for left := it.Count; left > 0; {
			if i := findStackable(sim, &tpl, ms); i >= 0 {
				m := min(left, ms-sim[i].Count)
				sim[i].Count += m
				left -= m
				continue
			}
			free := freeInventorySlots(sim)
			n := min(left, ms)
			c := tpl
			c.Bag, c.Slot, c.Count = free[0][0], free[0][1], n
			sim = append(sim, c)
			left -= n
		}
	}
	return true
}

// planTransferOffer updates private inventories and builds their result packets.
func planTransferOffer(o *tradeOffer, from, to *[]db.Item) (fromPk, toPk [][]byte, err error) {
	for _, offered := range o.items {
		if offered == nil {
			continue
		}
		i := findItemByUID(*from, offered.Item.UID)
		if i < 0 || offered.Count == 0 || (*from)[i].Count < offered.Count {
			return nil, nil, fmt.Errorf("trade source changed")
		}
		tpl := (*from)[i]
		(*from)[i].Count -= offered.Count
		fromPk = append(fromPk, buildRemoveItem(&(*from)[i], (*from)[i].Count == 0))
		if (*from)[i].Count == 0 {
			*from = append((*from)[:i], (*from)[i+1:]...)
		}
		added, left := planGiveItem(to, &tpl, offered.Count, maxStackOf(tpl.Type, tpl.TypeID))
		if left != 0 {
			return nil, nil, fmt.Errorf("trade inventory full")
		}
		toPk = append(toPk, added...)
	}
	return fromPk, toPk, nil
}

// planTrade moves both offers and returns what each side is sent. The packets
// carry the resulting count of a slot, so each side gets them in the order
// they were planned: the first gives and then receives, the second receives
// and then gives.
func planTrade(mine, theirs *tradeOffer, myItems, theirItems *[]db.Item) (myPackets, theirPackets [][]byte, err error) {
	myOut, theirIn, err := planTransferOffer(mine, myItems, theirItems)
	if err != nil {
		return nil, nil, err
	}
	theirOut, myIn, err := planTransferOffer(theirs, theirItems, myItems)
	if err != nil {
		return nil, nil, err
	}
	return append(myOut, myIn...), append(theirIn, theirOut...), nil
}

// One coordinator retries on its next tick if its partner is busy. Neither
// actor waits for the other's state lock while holding its own.
func queueTradeCommit(trade *tradeSession) {
	tradeMu.Lock()
	defer tradeMu.Unlock()
	if tradeSessions[trade.a] != trade || tradeSessions[trade.b] != trade {
		return
	}
	if coordinator := FindPlayerByID(min(trade.a, trade.b)); coordinator != nil {
		coordinator.QueueTradeCommit(trade)
	}
}

func (s *Session) finalizeTrade(trade *tradeSession, partner *ConnectedPlayer) {
	me := s.player
	if me == nil || partner == nil || partner.owner == nil || partner.owner == s {
		return
	}
	other := partner.owner
	if !other.stateMu.TryLock() {
		queueTradeCommit(trade)
		return
	}
	defer other.stateMu.Unlock()
	if other.player != partner || other.char == nil {
		return
	}
	// Consume the active trade once. A duplicate confirmation or queued retry
	// cannot apply the same transfer twice, including money-only exchanges.
	tradeMu.Lock()
	if tradeSessions[me.CharacterID] != trade || tradeSessions[partner.CharacterID] != trade {
		tradeMu.Unlock()
		return
	}
	trade.mu.Lock()
	mine, theirs := *trade.offer(me.CharacterID), *trade.offer(partner.CharacterID)
	ready := mine.ready && theirs.ready && mine.confirmed && theirs.confirmed
	trade.mu.Unlock()
	if !ready {
		tradeMu.Unlock()
		return
	}
	delete(tradeSessions, me.CharacterID)
	delete(tradeSessions, partner.CharacterID)
	tradeMu.Unlock()
	cancel := func(err error) {
		s.log.Printf("GX Server World trade canceled character_id=%d: %v", partner.CharacterID, err)
		sendTradeCancel(me)
		sendTradeCancel(partner)
	}
	if !tradePeersEligible(me, partner) || !tradeInRange(me, partner) || !offerValid(s.items, &mine, s.char.Money) || !offerValid(other.items, &theirs, other.char.Money) {
		cancel(fmt.Errorf("offer no longer valid"))
		return
	}
	// Native results: 4/5 distinguish whose inventory lacks space;
	// 6/7 distinguish whose incoming gold exceeds the cap.
	if !offerFits(s.items, &theirs) {
		me.Send(tradePacket(packet.ExchangeEnd, 4), "exchange own inventory full")
		partner.Send(tradePacket(packet.ExchangeEnd, 5), "exchange partner inventory full")
		return
	}
	if !offerFits(other.items, &mine) {
		me.Send(tradePacket(packet.ExchangeEnd, 5), "exchange partner inventory full")
		partner.Send(tradePacket(packet.ExchangeEnd, 4), "exchange own inventory full")
		return
	}
	a, b := db.CharacterChange{Before: *s.char, After: *s.char, ItemsBefore: s.items}, db.CharacterChange{Before: *other.char, After: *other.char, ItemsBefore: other.items}
	a.ItemsAfter = append([]db.Item(nil), s.items...)
	b.ItemsAfter = append([]db.Item(nil), other.items...)
	delta := int64(theirs.money) - int64(mine.money)
	myMoney, otherMoney := int64(s.char.Money)+delta, int64(other.char.Money)-delta
	if myMoney < 0 || otherMoney < 0 || myMoney > db.MoneyCap || otherMoney > db.MoneyCap {
		s.log.Printf("GX Server World trade canceled character_id=%d: gold limit balances=%d/%d offers=%d/%d", partner.CharacterID, s.char.Money, other.char.Money, mine.money, theirs.money)
		if myMoney > db.MoneyCap || myMoney < 0 {
			me.Send(tradePacket(packet.ExchangeEnd, 6), "exchange own gold limit")
			partner.Send(tradePacket(packet.ExchangeEnd, 7), "exchange partner gold limit")
		} else {
			me.Send(tradePacket(packet.ExchangeEnd, 7), "exchange partner gold limit")
			partner.Send(tradePacket(packet.ExchangeEnd, 6), "exchange own gold limit")
		}
		return
	}
	a.After.Money, b.After.Money = uint32(myMoney), uint32(otherMoney)
	myPackets, theirPackets, err := planTrade(&mine, &theirs, &a.ItemsAfter, &b.ItemsAfter)
	if err != nil {
		cancel(err)
		return
	}
	if err = db.CommitGameplay([]db.CharacterChange{a, b}, nil); err != nil {
		cancel(err)
		return
	}
	*s.char, *other.char = a.After, b.After
	s.items, other.items = a.ItemsAfter, b.ItemsAfter
	for _, owner := range []*Session{s, other} {
		owner.syncPlayer()
		owner.player.UpdateItems(owner.items)
	}
	me.Send(tradePacket(packet.ExchangeEnd, 0), "0x0A04 exchange end (self)")
	partner.Send(tradePacket(packet.ExchangeEnd, 0), "0x0A04 exchange end (partner)")
	for _, p := range myPackets {
		s.send(p, "trade committed item")
	}
	for _, p := range theirPackets {
		other.send(p, "trade committed item")
	}
	s.send(buildSetMoney(s.char.Money), "trade committed money")
	other.send(buildSetMoney(other.char.Money), "trade committed money")
	s.log.Printf("GX Server World trade committed character_id=%d money_delta=%d", partner.CharacterID, delta)
}
