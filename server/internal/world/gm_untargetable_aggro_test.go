package world

import "testing"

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
