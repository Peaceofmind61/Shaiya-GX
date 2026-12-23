package render

// Character effects write no depth, so anything blended drawn after them (the
// grass) paints over them however far behind it is. A pass holds them back and
// replays them once the blended geometry is down.
type heldEffects struct {
	holding bool
	draws   []func()
}

// HoldEffects starts holding effect draws back.
func (s *Scene3D) HoldEffects() { s.held.holding = true }

// HoldEffect keeps draw for ReplayEffects. It reports false when effects are
// not being held, and the caller draws at once.
func (s *Scene3D) HoldEffect(draw func()) bool {
	if !s.held.holding {
		return false
	}
	s.held.draws = append(s.held.draws, draw)
	return true
}

// ReplayEffects draws the held effects. Unless last, they are kept for another
// replay, such as the other side of the water surface.
func (s *Scene3D) ReplayEffects(last bool) {
	holding := s.held.holding
	s.held.holding = false
	for _, draw := range s.held.draws {
		draw()
	}
	s.held.holding = holding && !last
	if last {
		clear(s.held.draws)
		s.held.draws = s.held.draws[:0]
	}
}
