package app

import "testing"

// A seated player's name drops to the lowered height; standing keeps it up.
// While the sit-down clip (action 10) still plays, PlayingAction keeps the
// standing height, as the original does in state 5.
func TestSeatedPlateFollowsSitState(t *testing.T) {
	if !seatedPlate(nil, true) {
		t.Fatal("seated player without a playing sit-down clip must use the lowered name height")
	}
	if seatedPlate(nil, false) {
		t.Fatal("standing player must keep the standing name height")
	}
}
