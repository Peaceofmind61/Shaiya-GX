package game

import (
	"encoding/binary"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"testing"
)

func TestExchangeServerOwnedLifecycle(t *testing.T) {
	s := New()
	source := [2]uint8{1, 2}
	s.Inventory[source] = proto.InventoryItem{Bag: 1, Slot: 2, Type: 25, TypeID: 4, Count: 7, Quality: 100}
	invite := proto.NewWriter(proto.ExchangeRequest)
	invite.U32(42)
	if _, err := s.Apply(invite.Bytes()); err != nil || s.Exchange.InviteID != 42 {
		t.Fatal("invite", err)
	}
	start := proto.NewWriter(proto.ExchangeStart)
	start.U32(42)
	start.U8(0)
	if _, err := s.Apply(start.Bytes()); err != nil || !s.Exchange.Active {
		t.Fatal("start", err)
	}
	add := proto.NewWriter(proto.ExchangeAdd)
	add.Raw([]byte{1, 2, 3, 0})
	p := add.Bytes()
	for i := 2; i < len(p); i++ {
		if _, err := s.Apply(p[:i]); err == nil {
			t.Fatalf("accepted truncated offer %d", i)
		}
		if s.Exchange.Own[0].Item.Count != 0 {
			t.Fatal("truncated offer changed state")
		}
	}
	if _, err := s.Apply(p); err != nil || s.Exchange.Own[0].Item.Count != 3 || s.Inventory[source].Count != 7 {
		t.Fatal("offer", err)
	}
	other := proto.NewWriter(proto.ExchangeAddDest)
	other.U8(1)
	other.U8(12)
	other.U8(3)
	other.U8(2)
	other.U16(50)
	other.Raw(make([]byte, 6))
	other.Fixed("", 21, true)
	if _, err := s.Apply(other.Bytes()); err != nil || s.Exchange.Other[1].Count != 2 {
		t.Fatal("other offer", err)
	}
	ready := proto.NewWriter(proto.ExchangeReady)
	ready.Raw([]byte{3, 0})
	if _, err := s.Apply(ready.Bytes()); err != nil || !s.Exchange.OwnReady || !s.Exchange.OtherReady {
		t.Fatal("ready", err)
	}
	confirm := proto.NewWriter(proto.ExchangeConfirm)
	confirm.Raw([]byte{2, 1})
	if _, err := s.Apply(confirm.Bytes()); err != nil || !s.Exchange.OtherConfirmed {
		t.Fatal("confirm", err)
	}
	reset := proto.NewWriter(proto.ExchangeReady)
	reset.Raw([]byte{3, 1})
	if _, err := s.Apply(reset.Bytes()); err != nil || s.Exchange.OwnReady || s.Exchange.OtherReady {
		t.Fatal("unready", err)
	}
	s.MarkExchangeRemove(0)
	if s.Exchange.Own[0].Item.Count != 3 {
		t.Fatal("removal changed offer before ack")
	}
	remove := proto.NewWriter(proto.ExchangeAddDest)
	remove.U8(0)
	remove.Raw(make([]byte, 32))
	if _, err := s.Apply(remove.Bytes()); err != nil || s.Exchange.Own[0].Item.Count != 0 || s.Exchange.Other[1].Count != 2 {
		t.Fatal("remove", err)
	}
	end := proto.NewWriter(proto.ExchangeEnd)
	end.U8(1)
	if _, err := s.Apply(end.Bytes()); err != nil || s.Exchange.Active || s.Exchange.EndResult != 1 || s.Inventory[source].Count != 7 {
		t.Fatal("end", err)
	}
}

func TestExchangeAmbiguousRemovalPreservesBothOffers(t *testing.T) {
	s := New()
	s.Exchange.Active = true
	s.Exchange.Own[0].Item = proto.ExchangeItem{Type: 25, Count: 1}
	s.MarkExchangeRemove(0)
	add := proto.NewWriter(proto.ExchangeAddDest)
	add.U8(0)
	add.U8(12)
	add.U8(3)
	add.U8(2)
	add.U16(50)
	add.Raw(make([]byte, 6))
	add.Fixed("", 21, true)
	if _, err := s.Apply(add.Bytes()); err != nil {
		t.Fatal(err)
	}
	remove := proto.NewWriter(proto.ExchangeAddDest)
	remove.U8(0)
	remove.Raw(make([]byte, 32))
	if _, err := s.Apply(remove.Bytes()); err != nil {
		t.Fatal(err)
	}
	if !s.Exchange.Desync || s.Exchange.Own[0].Item.Count != 1 || s.Exchange.Other[0].Count != 2 {
		t.Fatal("ambiguous removal guessed ownership")
	}
}

func TestExchangeRemovalIdentifiesSideWithMatchingSlots(t *testing.T) {
	s := New()
	s.Exchange.Own[0].Item = proto.ExchangeItem{Type: 1, Count: 1}
	s.Exchange.Other[0] = proto.ExchangeItem{Type: 2, Count: 1}
	s.MarkExchangeRemove(0)
	w := proto.NewWriter(proto.ExchangeRemove)
	w.Raw([]byte{1, 0})
	if _, err := s.Apply(w.Bytes()); err != nil {
		t.Fatal(err)
	}
	if s.Exchange.Own[0].Item.Type != 0 || s.Exchange.Other[0].Type != 2 || s.Exchange.PendingRemove[0] || s.Exchange.Desync {
		t.Fatal("own removal changed the other offer")
	}
	w = proto.NewWriter(proto.ExchangeRemove)
	w.Raw([]byte{2, 0})
	if _, err := s.Apply(w.Bytes()); err != nil || s.Exchange.Other[0].Type != 0 {
		t.Fatalf("peer removal failed: %v", err)
	}
}

func TestExchangeReorderedUpdatesKeepNewestRevision(t *testing.T) {
	s := New()
	s.SelfID = 1
	start := proto.NewWriter(proto.ExchangeStart)
	start.U32(2)
	start.U8(0)
	start.Raw(make([]byte, proto.ExchangeTokenSize))
	start.Raw(binary.LittleEndian.AppendUint64(nil, 1))
	if _, err := s.Apply(start.Bytes()); err != nil {
		t.Fatal(err)
	}
	update := func(kind uint8, money uint32, marker byte, rev uint64) []byte {
		w := proto.NewWriter(proto.ExchangeAddMoney)
		w.U8(kind)
		w.U32(money)
		token := make([]byte, proto.ExchangeTokenSize)
		token[0] = marker
		w.Raw(token)
		w.Raw(binary.LittleEndian.AppendUint64(nil, rev))
		return w.Bytes()
	}
	// Two concurrent participants can publish their separate changes out of order.
	if _, err := s.Apply(update(2, 30, 3, 3)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Apply(update(1, 50, 2, 2)); err != nil {
		t.Fatal(err)
	}
	if s.Exchange.Revision != 3 || s.Exchange.Token[0] != 3 || s.Exchange.OwnMoney != 50 || s.Exchange.OtherMoney != 30 {
		t.Fatalf("reordered updates: %+v", s.Exchange)
	}
	proof, ok := s.ExchangeProof()
	if !ok {
		t.Fatal("missing proof")
	}
	var token [proto.ExchangeTokenSize]byte
	token[0] = 3
	expected := proto.ExchangeProof(token, 1, 2, proto.ExchangeSnapshot{Money: 50}, proto.ExchangeSnapshot{Money: 30})
	if proof != expected {
		t.Fatal("proof does not cover final offers")
	}
}

func TestExchangeIgnoresOutdatedReadinessNotifications(t *testing.T) {
	s := New()
	s.SelfID = 1
	start := proto.NewWriter(proto.ExchangeStart)
	start.U32(2)
	start.U8(0)
	start.Raw(make([]byte, proto.ExchangeTokenSize))
	start.Raw(binary.LittleEndian.AppendUint64(nil, 1))
	if _, err := s.Apply(start.Bytes()); err != nil {
		t.Fatal(err)
	}
	update := func(op proto.Opcode, kind, value byte, revision uint64) []byte {
		w := proto.NewWriter(op)
		w.U8(kind)
		w.U8(value)
		token := make([]byte, proto.ExchangeTokenSize)
		token[0] = byte(revision)
		w.Raw(token)
		w.Raw(binary.LittleEndian.AppendUint64(nil, revision))
		return w.Bytes()
	}
	if _, err := s.Apply(update(proto.ExchangeReady, 3, 1, 3)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Apply(update(proto.ExchangeReady, 2, 0, 2)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Apply(update(proto.ExchangeConfirm, 2, 1, 2)); err != nil {
		t.Fatal(err)
	}
	if s.Exchange.OtherReady || s.Exchange.OtherConfirmed || s.Exchange.Revision != 3 {
		t.Fatal("outdated state was displayed")
	}
}
