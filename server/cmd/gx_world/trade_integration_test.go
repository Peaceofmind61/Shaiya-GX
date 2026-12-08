//go:build integration

package main

import (
	"encoding/binary"
	"sync"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

func TestTradeDurableBeforeAckAndDisconnectAgainstSQLite(t *testing.T) {
	setupWorld(t)
	idA, uidA := newProtocolCharacter(t, 0)
	idB, uidB := newProtocolCharacter(t, 0)
	item := db.Item{Bag: 1, Slot: 23, Type: 25, TypeID: 4, Count: 10}
	if err := db.AddCharacterItem(idA, &item); err != nil {
		t.Fatal(err)
	}
	a, seenA := selectProtocolCharacter(t, idA, uidA)
	b, seenB := selectProtocolCharacter(t, idB, uidB)
	le := func(v uint32) []byte { return binary.LittleEndian.AppendUint32(nil, v) }
	var token [proto.ExchangeTokenSize]byte
	request := func() {
		a.write(msg(packet.ExchangeRequest, le(idB)...))
		b.until(packet.ExchangeRequest, seenB)
		b.write(msg(packet.ExchangeAnswer, 0))
		start := a.until(packet.ExchangeStart, seenA)
		if len(start) != 7+proto.ExchangeRevisionSize {
			t.Fatalf("secure exchange start: %x", start)
		}
		copy(token[:], start[7:7+proto.ExchangeTokenSize])
		b.until(packet.ExchangeStart, seenB)
	}
	request()
	add := packet.New(packet.ExchangeAdd)
	add.U8(1)
	add.U8(23)
	add.Count(7)
	add.U8(0)
	a.write(add.MustFinish()[2:])
	a.until(packet.ExchangeAdd, seenA)
	b.until(packet.ExchangeAddDest, seenB)
	a.write(msg(packet.ExchangeRemove, 0))
	if p := a.until(packet.ExchangeRemove, seenA); len(p) != 4+proto.ExchangeRevisionSize || p[2] != 1 || p[3] != 0 {
		t.Fatalf("own removal: %x", p)
	}
	if p := b.until(packet.ExchangeRemove, seenB); len(p) != 4+proto.ExchangeRevisionSize || p[2] != 2 || p[3] != 0 {
		t.Fatalf("peer removal: %x", p)
	}
	add = packet.New(packet.ExchangeAdd)
	add.U8(1)
	add.U8(23)
	add.Count(7)
	add.U8(1)
	a.write(add.MustFinish()[2:])
	a.until(packet.ExchangeAdd, seenA)
	b.until(packet.ExchangeAddDest, seenB)
	a.write(msg(packet.ExchangeAddMoney, le(100)...))
	previous := a.until(packet.ExchangeAddMoney, seenA)
	copy(token[:], previous[len(previous)-proto.ExchangeRevisionSize:len(previous)-8])
	offerA := proto.ExchangeSnapshot{Money: 100}
	offerA.Items[1] = proto.ExchangeItem{Type: 25, TypeID: 4, Count: 7}
	staleProof := proto.ExchangeProof(token, idA, idB, offerA, proto.ExchangeSnapshot{})
	b.until(packet.ExchangeAddMoney, seenB)
	b.write(msg(packet.ExchangeAddMoney, le(30)...))
	b.until(packet.ExchangeAddMoney, seenB)
	updated := a.until(packet.ExchangeAddMoney, seenA)
	copy(token[:], updated[len(updated)-proto.ExchangeRevisionSize:len(updated)-8])
	offerB := proto.ExchangeSnapshot{Money: 30}
	proof := proto.ExchangeProof(token, idA, idB, offerA, offerB)
	// B confirms the changed offer first. A's previously captured OK and
	// Confirm arrive later and must not authorize the new terms.
	b.write(proto.ExchangeReadyProofPacket(0, proof))
	b.write(proto.ExchangeConfirmProofPacket(true, proof))
	b.write(msg(packet.Ping))
	b.until(packet.Ping, seenB)
	a.write(proto.ExchangeReadyProofPacket(0, staleProof))
	a.write(proto.ExchangeConfirmProofPacket(true, staleProof))
	a.write(msg(packet.Ping))
	a.until(packet.Ping, seenA)
	if seenA[packet.ExchangeEnd] != 0 {
		t.Fatal("stale confirmation committed changed offer")
	}
	for _, id := range []uint32{idA, idB} {
		ch, err := db.CharacterByID(id)
		if err != nil || ch.Money != 1000 {
			t.Fatalf("stale proof changed balance id=%d: %+v %v", id, ch, err)
		}
	}
	// Revoke B's confirmation and obtain its new revision, then confirm
	// simultaneously with two independently ready participants.
	b.write(proto.ExchangeConfirmPacket(false))
	for {
		revoked := b.until(packet.ExchangeConfirm, seenB)
		if len(revoked) == 4+proto.ExchangeRevisionSize && revoked[2] == 3 && revoked[3] == 0 {
			copy(token[:], revoked[4:4+proto.ExchangeTokenSize])
			break
		}
	}
	proof = proto.ExchangeProof(token, idA, idB, offerA, offerB)
	a.write(proto.ExchangeReadyProofPacket(0, proof))
	a.write(msg(packet.Ping))
	a.until(packet.Ping, seenA)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); a.write(proto.ExchangeConfirmProofPacket(true, proof)) }()
	go func() { defer wg.Done(); b.write(proto.ExchangeConfirmProofPacket(true, proof)) }()
	wg.Wait()
	if result := a.until(packet.ExchangeEnd, seenA); result[2] != 0 {
		t.Fatalf("exchange failed: %x", result)
	}
	// The receiver need not read a refresh/tick for either row to be durable.
	check := func() {
		t.Helper()
		for _, side := range []struct {
			id    uint32
			money uint32
			count uint16
		}{{idA, 930, 3}, {idB, 1070, 7}} {
			ch, err := db.CharacterByID(side.id)
			if err != nil || ch.Money != side.money {
				t.Fatalf("stored balance id=%d got=%d want=%d err=%v", side.id, ch.Money, side.money, err)
			}
			items, err := db.CharacterItems(side.id)
			if err != nil {
				t.Fatal(err)
			}
			var count uint16
			for _, it := range items {
				if it.Type == 25 && it.TypeID == 4 {
					count += it.Count
				}
			}
			if count != side.count {
				t.Fatalf("stored item count id=%d got=%d want=%d", side.id, count, side.count)
			}
		}
	}
	check()
	b.until(packet.ExchangeEnd, seenB)
	a.write(proto.ExchangeConfirmProofPacket(true, proof))
	b.write(proto.ExchangeConfirmProofPacket(true, proof))
	a.write(msg(packet.Ping))
	a.until(packet.Ping, seenA)
	b.write(msg(packet.Ping))
	b.until(packet.Ping, seenB)
	check()
	// Confirmed money must survive immediate recipient logout and source close.
	b.write(msg(packet.Logout))
	b.until(packet.Logout, seenB)
	b.conn.Close()
	a.conn.Close()
	waitForProtocolCharacterExit(t, idA)
	a, seenA = selectProtocolCharacter(t, idA, uidA)
	b, seenB = selectProtocolCharacter(t, idB, uidB)
	check()
	request()
	a.write(msg(packet.ExchangeAddMoney, le(100)...))
	a.until(packet.ExchangeAddMoney, seenA)
	b.until(packet.ExchangeAddMoney, seenB)
	b.conn.Close()
	// Sender's session processes the disconnect cancellation; no debit occurs.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		p := a.read(time.Second)
		if p != nil && op(p) == packet.ExchangeReady {
			check()
			t.Log("atomic trade, simultaneous/duplicate confirmations, immediate logout/relog and pending-trade disconnect verified")
			return
		}
	}
	t.Fatal("disconnect did not cancel pending exchange")
}
