package app

import (
	"bufio"
	"bytes"
	"net"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/text"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/netx"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/session"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// The duel wager is the trade window in duel mode: it opens beside the
// inventory, in front, and stacks with the other windows (0x491506).
func TestDuelWagerOpensBesideInventoryInFront(t *testing.T) {
	a := inputApp()
	a.duelUI, _ = ui.NewDuelPanel(inputTextures{})
	const w, h = 1024, 768
	a.state.Duel.Phase = game.DuelWager
	a.placeWagerBesideInventory(w, h)
	ix, iy := a.inventoryUI.Origin(w, h)
	x, y := a.duelUI.Origin(w, h)
	if x != max(0, ix-ui.ExchangeWidth) && x != ix+ui.InventoryWidth || y != min(iy, h-ui.ExchangeHeight) {
		t.Fatalf("wager at (%d,%d), inventory at (%d,%d)", x, y, ix, iy)
	}
	order := a.personalStack()
	if order[len(order)-1] != personalDuel {
		t.Fatal("the wager did not open in front")
	}
	if got := a.topPersonalAt(x+10, y+10, w, h); got != personalDuel {
		t.Fatal("the wager is not hit as a stacked window", got)
	}
	a.focusPersonal(personalInventory)
	if order[len(order)-1] != personalInventory {
		t.Fatal("the inventory could not come in front of the wager")
	}
}

// The wager has one OK button under the own wager at (66, 446) (0x511504).
func TestDuelWagerOKButton(t *testing.T) {
	p, _ := ui.NewDuelPanel(inputTextures{})
	const w, h = 1024, 768
	x, y := p.Origin(w, h)
	p.Update(&platform.Input{MouseX: x + 76, MouseY: y + 457, Pressed: true, MouseDown: true}, w, h)
	if ok, _ := p.Update(&platform.Input{MouseX: x + 76, MouseY: y + 457, Clicked: true}, w, h); !ok {
		t.Fatal("the wager OK at (66,446) did not answer")
	}
	p.Update(&platform.Input{MouseX: x + 76, MouseY: y + 215, Pressed: true, MouseDown: true}, w, h)
	if ok, _ := p.Update(&platform.Input{MouseX: x + 76, MouseY: y + 215, Clicked: true}, w, h); ok {
		t.Fatal("the partner's OK state answered a click")
	}
}

// The duel light lasts for the countdown and the fight only.
func TestDuelLightEndsWithTheDuel(t *testing.T) {
	a := inputApp()
	a.state.Duel.Phase = game.DuelNone
	a.updateDuelLight(.1)
	if a.wv.duelEffect != nil {
		t.Fatal("a duel light appeared without a duel")
	}
}

// The battle request counts its 10 seconds down on a second line.
func TestDuelInviteCountsDown(t *testing.T) {
	if got := duelInviteText("A requested battle to B.", 7.2); got != "A requested battle to B.\n8seconds left." {
		t.Fatalf("%q", got)
	}
	if got := duelInviteText("x", -1); got != "x\n0seconds left." {
		t.Fatalf("%q", got)
	}
}

// The original duel notices: the countdown each second, the leave-the-area
// warning once, and the request timeout for the requester. The table is
// empty, as in clients whose sysmsg-uni.txt lacks the battle rows, so the
// embedded defaults must carry them.
func TestDuelNoticesFollowTheOriginal(t *testing.T) {
	a := inputApp()
	a.msg = text.SysMsg{}
	a.state.SelfID = 1
	last := func() string {
		if len(a.state.Chat) == 0 {
			return ""
		}
		return a.state.Chat[len(a.state.Chat)-1].Text
	}
	a.state.Duel.Phase = game.DuelCounting
	a.duel.countdownShown, a.duel.countdownUntil = 6, a.clock+5
	a.clock += .1
	a.tickDuelNotices()
	if last() != "the battle starts after 5 seconds." {
		t.Fatalf("countdown %q", last())
	}
	n := len(a.state.Chat)
	a.tickDuelNotices()
	if len(a.state.Chat) != n {
		t.Fatal("the same second printed twice")
	}
	a.wv.pos[0] = a.state.Duel.CenterX + 40
	a.tickDuelNotices()
	a.tickDuelNotices()
	if last() != "the battle will be cancelled if you get out of allowed battle area." || len(a.state.Chat) != n+1 {
		t.Fatal("the area warning was not given exactly once")
	}
	a.duelAnswerNotice(proto.DuelResponse{Result: 3, Player: 2})
	if last() != "the battle is canceled as the opponent didn't respond." {
		t.Fatal("the requester was not told the opponent did not respond")
	}
	a.duelEndNotice(proto.DuelResponse{Result: 1, Player: 1})
	if last() != "the battle is canceled as you left the allowed battle area." {
		t.Fatal("leaving the area did not cancel with the original notice")
	}
}

// The winner plays /victory and the one who gave up /defeat once idle
// (0x21fe5f0 6 / 0xd, sent by 0x441eb4 as 0x0506 motion+0x6e).
func TestDuelEndPlaysTheOriginalGesture(t *testing.T) {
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
	a.msg = text.SysMsg{}
	a.world = session.NewWorld(client)
	defer a.world.Close()
	server, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	_ = server.SetReadDeadline(time.Now().Add(2 * time.Second))
	reader := bufio.NewReader(server)
	expect := func(want []byte) {
		t.Helper()
		got, err := netx.ReadFrame(reader)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("world packet = %x (%v), want %x", got, err, want)
		}
	}
	a.state.SelfID = 1
	a.duelResultNotice(1)
	a.wv.moving = true
	a.tickDuelNotices()
	if a.duel.gesture == 0 {
		t.Fatal("the victory motion was sent while moving")
	}
	a.wv.moving = false
	a.tickDuelNotices()
	expect(proto.MotionPacket(116))
	a.duelEndNotice(proto.DuelResponse{Result: 2, Player: 1})
	a.tickDuelNotices()
	expect(proto.MotionPacket(123))
	if a.duel.gesture != 0 {
		t.Fatal("the gesture was not cleared")
	}
}
