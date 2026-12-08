package app

import (
	"bufio"
	"net"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/netx"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/session"
)

func TestTargetCycleStopsOldAttackBeforeDeferredChase(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	client, err := netx.Dial(listener.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	a := inputApp()
	a.world = session.NewWorld(client)
	defer a.world.Close()
	peer, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	a.state.SelfID = 1
	a.state.Entities[20] = &game.Entity{ID: 20, X: 1, Kind: game.KindUser, Shape: &proto.UserShape{Faction: 1}}
	a.state.Entities[21] = &game.Entity{ID: 21, X: 20, Kind: game.KindUser, Shape: &proto.UserShape{Faction: 1}}
	a.state.Target = 20
	a.keepChasing(20)
	a.updateCombat(&platform.Input{Keys: []platform.Key{platform.KeyTarget}}, 1024, 768)
	peer.SetReadDeadline(time.Now().Add(time.Second))
	packet, err := netx.ReadFrame(bufio.NewReader(peer))
	if err != nil || proto.Op(packet) != proto.AutoAttackStop {
		t.Fatalf("first packet = %x, error %v; expected attack stop", packet, err)
	}
	if a.wv.attackSent || a.wv.approachTarget != 21 {
		t.Fatal("previous attack survived or new pursuit was lost")
	}
}
