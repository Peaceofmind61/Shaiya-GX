package world

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/crypto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/logx"
)

// TestWhisper follows PacketChatE's 0x1102: the target, found by name in
// the same country, gets direction 0, the sender's name and the text; a
// user of the other country gets nothing.
func TestWhisper(t *testing.T) {
	logger, err := logx.New("gx_world_test")
	if err != nil {
		t.Fatal(err)
	}
	player := func(id uint32, name string, faction uint8) (*ConnectedPlayer, net.Conn) {
		a, b := net.Pipe()
		p := RegisterPlayer(db.Character{ID: id, Name: name, MapID: 60040}, nil, false, faction, &connWriter{conn: a}, logger)
		t.Cleanup(p.Unregister)
		t.Cleanup(func() { _ = b.Close() })
		return p, b
	}
	sender, senderInbox := player(991001, "WhisperFrom", FactionLight)
	_, inbox := player(991002, "WhisperTo", FactionLight)
	_, other := player(991003, "WhisperFury", FactionDark)
	go io.Copy(io.Discard, other)
	s := &Session{char: &db.Character{ID: sender.CharacterID, Name: sender.CharacterName}, player: sender,
		faction: FactionLight, log: logger.Tagged("unit"), logger: logger}

	req := make([]byte, 0x18)
	req[0], req[1] = 0x02, 0x11
	copy(req[2:], "whisperto")
	req[0x17] = 3
	req = append(req, 'h', 'i', 0)
	got := make(chan []byte, 1)
	go func() {
		buf := make([]byte, 64)
		n, _ := io.ReadAtLeast(inbox, buf, 2)
		got <- append([]byte(nil), buf[:n]...)
	}()
	s.handleWhisper(req)
	var frame []byte
	select {
	case frame = <-got:
	case <-time.After(2 * time.Second):
		t.Fatal("whisper not delivered")
	}
	body := crypto.ExpandedXOR(frame[2:])
	if body[0] != 0x02 || body[1] != 0x11 || body[2] != 0 || string(body[3:14]) != "WhisperFrom" || body[24] != 3 || string(body[25:27]) != "hi" {
		t.Fatalf("whisper frame % x", body)
	}

	copy(req[2:], "WhisperFury\x00")
	s.handleWhisper(req) // other country: only the sender's 0x1106 (dropped without a client)

	s.expanded = true
	s.out = sender.out
	s.aesSend = crypto.NewAESCTR([16]byte{}, [16]byte{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.handleWhisper(proto.WhisperPacket("whisperfrom", "hi"))
	}()
	t.Cleanup(func() {
		_ = senderInbox.Close()
		<-done
	})
	if err := senderInbox.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	var selfReply [5]byte
	if _, err := io.ReadFull(senderInbox, selfReply[:]); err != nil {
		t.Fatal(err)
	}
	if want := appendWorldFrame(nil, buildChatError(1)); !bytes.Equal(selfReply[:], want) {
		t.Fatalf("whisper to self got %x, want %x", selfReply, want)
	}
}

func TestWhisperCrossFactionOnlyWhenBothOnMap42(t *testing.T) {
	for _, tc := range []struct {
		own, other uint16
		allow      bool
	}{{42, 42, true}, {42, 1, false}, {1, 42, false}, {1, 1, false}} {
		if got := canWhisperAcrossFactions(FactionLight, FactionDark, tc.own, tc.other); got != tc.allow {
			t.Errorf("maps %d/%d: got %v", tc.own, tc.other, got)
		}
	}
	if !canWhisperAcrossFactions(FactionLight, FactionLight, 1, 42) {
		t.Fatal("same-faction whisper was restricted")
	}
}
