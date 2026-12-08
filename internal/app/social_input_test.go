package app

import (
	"bufio"
	"bytes"
	"net"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/netx"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/session"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func TestSocialControlsSendPacketsWithoutDragging(t *testing.T) {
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
	server, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	reader := bufio.NewReader(server)
	expect := func(want []byte) {
		t.Helper()
		if err := server.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
			t.Fatal(err)
		}
		got, err := netx.ReadFrame(reader)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("social packet = %x (%v), want %x", got, err, want)
		}
		response := proto.Op(want)
		if response == proto.FriendInvite {
			response = proto.FriendAnswer
		}
		a.confirmedSocial(response)
	}

	const width, height = 1024, 768
	a.guildUI, _ = ui.NewGuildPanel(inputTextures{})
	a.socialUI, _ = ui.NewSocialPanel(inputTextures{})
	a.worldControls(&platform.Input{Chars: []rune{'g'}}, width, height)
	if !a.guild.open {
		t.Fatal("G did not open the social window")
	}
	x, y := a.guildUI.Origin(width, height)
	click := func(dx, dy int) {
		t.Helper()
		a.worldControls(&platform.Input{MouseX: x + dx, MouseY: y + dy, Pressed: true, MouseDown: true}, width, height)
		if a.windowDrag.position != nil {
			t.Fatalf("page %d control (%d, %d) started a window drag", a.guildUI.Page, dx, dy)
		}
		a.worldControls(&platform.Input{MouseX: x + dx, MouseY: y + dy, Clicked: true}, width, height)
	}
	typeName := func() {
		t.Helper()
		click(100, 55)
		a.worldControls(&platform.Input{Chars: []rune("Fighter")}, width, height)
		if a.socialUI.Name.Text != "Fighter" || !a.guild.open {
			t.Fatal("the name field did not receive typing")
		}
	}
	click(12, 143) // Buddy
	typeName()
	click(250, 55)
	expect(proto.SocialNamePacket(proto.FriendInvite, "Fighter"))
	a.state.Social.Friends = map[uint32]proto.SocialContact{42: {ID: 42, Name: "Fighter"}}
	click(80, 104)
	click(245, 475)
	expect(proto.SocialIDPacket(proto.FriendDelete, 42))
	// The memo icon (0x4eeb49) opens an empty memo box; Enter stores it.
	a.state.Social.Friends = map[uint32]proto.SocialContact{42: {ID: 42, Name: "Fighter"}}
	click(258, 114)
	if a.socialUI.EditingMemo != 42 || a.socialUI.Memo.Text != "" {
		t.Fatal("the memo icon did not open an empty Buddy memo")
	}
	a.worldControls(&platform.Input{Chars: []rune("Buddy memo")}, width, height)
	if a.socialUI.Name.Text != "" {
		t.Fatal("memo typing went to the name field")
	}
	a.worldControls(&platform.Input{Keys: []platform.Key{platform.KeyEnter}}, width, height)
	expect(proto.SocialMemoPacket(proto.FriendMemo, 42, "Buddy memo"))
	if a.socialUI.EditingMemo != 0 {
		t.Fatal("Enter left the memo box open")
	}
	a.state.Social.Friends[43] = proto.SocialContact{ID: 43, Name: "Next"}
	click(258, 125) // Bottom of first icon overlaps the next row's selection area.
	if a.social.selected != 42 || a.socialUI.EditingMemo != 42 {
		t.Fatal("memo icon selected the next contact")
	}
	a.worldControls(&platform.Input{Chars: []rune("Queued memo")}, width, height)
	a.social.pending, a.social.deadline = true, a.clock+10
	a.worldControls(&platform.Input{Keys: []platform.Key{platform.KeyEnter}}, width, height)
	if !a.social.memoQueued || a.socialUI.EditingMemo != 42 {
		t.Fatal("memo was lost while another social request was pending")
	}
	a.confirmedSocial(proto.FriendAnswer)
	a.worldControls(&platform.Input{}, width, height)
	expect(proto.SocialMemoPacket(proto.FriendMemo, 42, "Queued memo"))
	if a.social.memoQueued || a.socialUI.EditingMemo != 0 {
		t.Fatal("queued memo did not finish after the pending response")
	}

	click(12, 205) // Block
	if a.socialUI.EditingMemo != 0 || a.socialUI.Name.Text != "" {
		t.Fatal("Buddy memo survived switching to Block")
	}
	typeName()
	click(250, 55)
	expect(proto.SocialNamePacket(proto.BlockAdd, "Fighter"))
	a.state.Social.Blocked = map[uint32]proto.SocialContact{42: {ID: 42, Name: "Fighter"}}
	click(80, 104)
	click(70, 475)
	expect(proto.SocialIDPacket(proto.BlockDelete, 42))

	click(12, 270) // Search Party
	click(200, 55)
	expect(proto.NewWriter(proto.PartySearchRequest).Bytes())
	a.state.Social.Search = []proto.PartySearchEntry{{Name: "Fighter"}}
	click(80, 104)
	click(165, 475)
	expect(proto.PartyInviteNamePacket("Fighter"))

	a.worldControls(&platform.Input{MouseX: x + 170, MouseY: y + 32, Pressed: true, MouseDown: true}, width, height)
	if a.windowDrag.position != &a.guildUI.Position {
		t.Fatal("empty area did not drag the social window")
	}
	a.worldControls(&platform.Input{MouseX: x + 190, MouseY: y + 42, Clicked: true}, width, height)
	x, y = a.guildUI.Origin(width, height)
	click(314, 17)
	if a.guild.open {
		t.Fatal("close did not work after dragging the window")
	}
}
