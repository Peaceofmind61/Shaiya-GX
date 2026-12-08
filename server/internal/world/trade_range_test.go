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
