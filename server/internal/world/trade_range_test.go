package world

import (
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"testing"
)

func TestTradeRangeHorizontalBoundary(t *testing.T) {
	a := &ConnectedPlayer{character: db.Character{PosX: 1, PosY: 500, PosZ: 1}}
	b := &ConnectedPlayer{character: db.Character{PosX: 7, PosY: -500, PosZ: 9}}
	if !tradeInRange(a, b) {
		t.Fatal("ten units must be allowed")
	}
	b.character.PosX = 7.01
	if tradeInRange(a, b) {
		t.Fatal("more than ten units must be rejected")
	}
}

func TestTradeFactionExceptionOnlyOnMarketMap(t *testing.T) {
	a := &ConnectedPlayer{CharacterID: 1, mapID: 42, faction: 0}
	b := &ConnectedPlayer{CharacterID: 2, mapID: 42, faction: 1}
	if !tradePeersEligible(a, b) {
		t.Fatal("opposite factions cannot trade in map 42")
	}
	a.mapID, b.mapID = 1, 1
	if tradePeersEligible(a, b) {
		t.Fatal("opposite factions can trade outside map 42")
	}
	b.faction = 0
	if !tradePeersEligible(a, b) {
		t.Fatal("same faction trade rejected")
	}
}

func TestTradeProofMatchesDisplayedItemIdentity(t *testing.T) {
	token := [proto.ExchangeTokenSize]byte{7}
	item := db.Item{Type: 1, TypeID: 22, Quality: 381, Gems: [6]uint8{4, 5, 6}, CraftName: "12345678901234567890"}
	tr := &tradeSession{a: 10, b: 20, token: token}
	tr.offerA.money = 42
	tr.offerA.items[3] = &offeredItem{Item: item, Count: 2}
	tr.offerB.money = 14
	state := game.New()
	state.SelfID = 20
	state.Exchange = game.ExchangeState{Active: true, PartnerID: 10, Token: token, TokenValid: true, OwnMoney: 14, OtherMoney: 42}
	state.Exchange.Other[3] = proto.ExchangeItem{Type: item.Type, TypeID: item.TypeID, Quality: item.Quality, Gems: item.Gems, Craft: item.CraftName, Count: 2}
	client, ok := state.ExchangeProof()
	if !ok || client != tr.proof() {
		t.Fatal("client and server disagree on item identity")
	}
	state.Exchange.Other[3].Gems[1]++
	altered, _ := state.ExchangeProof()
	if tr.validProof(altered[:]) {
		t.Fatal("altered lapis was accepted")
	}
}
