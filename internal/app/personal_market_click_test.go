package app

import (
	"bufio"
	"bytes"
	"math"
	"net"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/netx"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/session"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func TestPersonalMarketRequiresExplicitMenuAction(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	conn, err := netx.Dial(listener.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	a := inputApp()
	a.world = session.NewWorld(conn)
	defer a.world.Close()
	peer, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	wire := bufio.NewReader(peer)

	arc, err := archive.OpenDirectory(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	a.assets = &scene.Assets{Arc: arc}
	layout := &world.WLD{MapSize: 32, Heights: make([]uint16, 17*17)}
	for i := range layout.Heights {
		layout.Heights[i] = 10000
	}
	a.wv.world, err = scene.LoadWorldPhysics(&scene.Assets{Arc: arc}, layout)
	if err != nil {
		t.Fatal(err)
	}
	const w, h = 512, 512
	const sellerID = 42
	seller := &game.Entity{ID: sellerID, Kind: game.KindUser, X: 16, Z: 20, Shape: &proto.UserShape{}, ShopTitle: "Potions"}
	a.state.Entities[sellerID], a.state.ShopSigns = seller, map[uint32]string{sellerID: seller.ShopTitle}
	a.scene3d = &render.Scene3D{
		View: render.LookAtLH(render.V3{16, 8, 13}, render.V3{16, 0, 20}, render.V3{0, 1, 0}),
		Proj: render.PerspectiveFovLH(math.Pi/4, 1, .1, 100),
	}
	clickAt := func(point render.V3) platform.Input {
		t.Helper()
		x, y, _, ok := projectLabel(point, a.scene3d.View.Mul(a.scene3d.Proj), w, h)
		if !ok {
			t.Fatal("test click outside viewport")
		}
		return platform.Input{Clicked: true, MouseX: x, MouseY: y}
	}
	expectMarketRequest := func() {
		t.Helper()
		if err := peer.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
			t.Fatal(err)
		}
		got, err := netx.ReadFrame(wire)
		if want := proto.MyShopEnterPacket(sellerID); err != nil || !bytes.Equal(got, want) {
			t.Fatalf("market packet = %x, want %x (%v)", got, want, err)
		}
		a.personalMarket.pending = 0
	}

	a.wv.pos = render.V3{16, 0, 15}
	direct := clickAt(render.V3{16, 1, 20})
	a.updateCombat(&direct, w, h)
	if direct.Clicked || a.wv.travel || !a.playerContext.open || a.playerContext.id != sellerID || a.personalMarket.pending != 0 {
		t.Fatal("left-clicking the seller did not open its menu without opening the shop")
	}
	actions := a.contextActions(sellerID)
	if len(actions) == 0 || actions[0].label != "View market" {
		t.Fatalf("shop action missing: %+v", actions)
	}
	mx, my := a.playerContext.x+10, a.playerContext.y+ui.PlayerMenuTextInset+5
	a.updatePlayerContext(&platform.Input{MouseX: mx, MouseY: my, Pressed: true, MouseDown: true}, w, h)
	a.updatePlayerContext(&platform.Input{MouseX: mx, MouseY: my, Clicked: true}, w, h)
	expectMarketRequest()
	if a.playerContext.open {
		t.Fatal("menu did not close after selecting shop")
	}

	// Right-click may show the player menu, but cannot open a shop itself.
	a.state.Target = sellerID
	if !a.updatePlayerContext(&platform.Input{MouseX: 270, MouseY: 20, RightPressed: true}, w, h) || !a.playerContext.open || a.personalMarket.pending != 0 {
		t.Fatal("right-click opened a market instead of only the player menu")
	}
	for _, action := range a.menuActions(&a.playerContext) {
		if action.label == "View market" {
			t.Fatal("right-click menu offered a market action")
		}
	}
	a.updatePlayerContext(&platform.Input{Keys: []platform.Key{platform.KeyEscape}}, w, h)

	// The same explicit left-click menu path works for the other faction in map 42.
	a.state.SelfID = 1
	a.state.Slots[0] = proto.CharacterSlot{ID: 1, Race: 0}
	a.state.MapID = 42
	seller.Shape.Race, seller.Shape.Faction, seller.Shape.Name = 2, 1, "Enemy seller"
	direct = clickAt(render.V3{16, 1, 20})
	a.updateCombat(&direct, w, h)
	if !a.playerContext.open || a.personalMarket.pending != 0 {
		t.Fatal("map 42 opposing seller menu did not open")
	}
	actions = a.contextActions(sellerID)
	if len(actions) == 0 || actions[0].label != "View market" {
		t.Fatalf("map 42 market action missing: %+v", actions)
	}
	mx, my = a.playerContext.x+10, a.playerContext.y+ui.PlayerMenuTextInset+5
	a.updatePlayerContext(&platform.Input{MouseX: mx, MouseY: my, Pressed: true, MouseDown: true}, w, h)
	a.updatePlayerContext(&platform.Input{MouseX: mx, MouseY: my, Clicked: true}, w, h)
	expectMarketRequest()

	// Ordinary terrain clicks near a seller are movement, never shop requests.
	a.wv.pos = render.V3{16, 0, 3}
	ground := clickAt(render.V3{17.5, 0, 20})
	a.moveToGround(&ground, w, h)
	if !a.wv.travel || a.wv.approachTarget != 0 || a.personalMarket.pending != 0 {
		t.Fatal("ground click incorrectly opened or approached a market")
	}

	// Approaching a distant seller begins only after choosing the menu action.
	a.wv.travel = false
	direct = clickAt(render.V3{16, 1, 20})
	a.updateCombat(&direct, w, h)
	if !a.playerContext.open || a.wv.approachTarget != 0 || a.personalMarket.pending != 0 {
		t.Fatal("distant seller was contacted before menu selection")
	}
	mx, my = a.playerContext.x+10, a.playerContext.y+ui.PlayerMenuTextInset+5
	a.updatePlayerContext(&platform.Input{MouseX: mx, MouseY: my, Pressed: true, MouseDown: true}, w, h)
	a.updatePlayerContext(&platform.Input{MouseX: mx, MouseY: my, Clicked: true}, w, h)
	if !a.wv.travel || a.wv.approachTarget != sellerID || a.personalMarket.pending != 0 {
		t.Fatal("explicit market selection did not start approach")
	}
	a.wv.pos = a.wv.destination
	a.updateActionApproach(&platform.Input{})
	expectMarketRequest()
}
