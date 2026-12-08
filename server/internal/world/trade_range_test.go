package world

import (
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
