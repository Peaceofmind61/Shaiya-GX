package world

import (
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"testing"
)

// A GM with /attack on or /char on cannot be targeted by monsters. Their hits
// must not hand the monster a target it would drop at once (returning home and
// restoring full HP), so they leave no aggro; other players still do.
func TestUntargetableGMHitsLeaveNoAggro(t *testing.T) {
	s, defs := lapisSession(t)
	id, md := lapisMob(t, s, defs)
	s.isAdmin, s.gmImmune, s.gmConcealed = true, true, false
	if _, ok := DamageMobFrom(s.char.MapID, id, 10, s.char.ID); !ok {
		t.Fatal("the GM hit was rejected")
	}
	s.addHitAggro(s.char.MapID, id, 50)
	mob, _ := MobByID(s.char.MapID, id)
	if mob.AggroTarget != 0 || len(mob.aggro) != 0 || mob.CurrentHP != md.MaxHP-10 {
		t.Fatalf("untargetable GM hit left target=%d aggro=%v hp=%d", mob.AggroTarget, mob.aggro, mob.CurrentHP)
	}
	s.gmImmune, s.gmConcealed = false, true
	s.addHitAggro(s.char.MapID, id, 50)
	if mob, _ = MobByID(s.char.MapID, id); mob.AggroTarget != 0 {
		t.Fatal("a concealed GM gave the monster a target")
	}
	s.isAdmin = false
	s.addHitAggro(s.char.MapID, id, 50)
	if mob, _ = MobByID(s.char.MapID, id); mob.AggroTarget != s.char.ID {
		t.Fatal("an ordinary player's hit no longer aggroes the monster")
	}
}

func TestUntargetableGMSkillMissDoesNotAcquireMob(t *testing.T) {
	for _, concealed := range []bool{false, true} {
		t.Run(map[bool]string{false: "immune", true: "concealed"}[concealed], func(t *testing.T) {
			_, h := luaWorldFixture(t, 0)
			s, _ := gmWireSession(t, db.Character{ID: 99, Level: 40, MapID: h.mapID, PosX: 102, PosZ: 100, CurrentHP: 500}, false)
			s.isAdmin, s.gmImmune, s.gmConcealed = true, !concealed, concealed
			def := &db.SkillDef{SkillID: 137, SkillLevel: 3, TypeEffect: 1, TypeDetail: 21, TargetType: 3, SuccessType: 1, SuccessValue: 0, Kind: 2}
			if !s.skillHit(h.mob.ID, def, db.CharacterSkill{SkillID: 137, Level: 3}, true) {
				t.Fatal("miss removed the mob")
			}
			if h.mob.AggroTarget != 0 || len(h.mob.aggro) != 0 || h.mob.CurrentHP != h.mob.MaxHP {
				t.Fatalf("GM miss changed mob target, aggro, or HP: %+v", h.mob)
			}
		})
	}
}
