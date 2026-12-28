package ui

import "github.com/Spelunkern/Shaiya-GX/internal/platform"

// FreeAt reports whether a press at (mx, my) lands on the options window's
// surface rather than on one of its controls, so it may move the window like
// the native frames (0x526f30). Open drop-down lists, binding capture and the
// docked character-select variant never move.
func (m *GameMenu) FreeAt(mx, my, w, h int) bool {
	if m == nil || m.CharSelect || m.DisplayPopupOpen() || m.BindingCapture() {
		return false
	}
	x, y, width, height := m.controls(w, h)
	if mx < x || mx >= x+width || my < y || my >= y+height {
		return false
	}
	probe := platform.Input{MouseX: mx, MouseY: my}
	buttons := []*Button{&m.close}
	if m.Page == MenuMain {
		buttons = append(buttons, &m.back)
		for i := range m.buttons {
			buttons = append(buttons, &m.buttons[i])
		}
	} else {
		buttons = append(buttons, &m.ok, &m.cancel, &m.reset)
	}
	for _, b := range buttons {
		if b.HitW > 0 && b.hit(&probe) {
			return false
		}
	}
	inside := func(x0, y0, x1, y1 int) bool { return mx >= x+x0 && mx < x+x1 && my >= y+y0 && my < y+y1 }
	switch m.Page {
	case MenuGraphics:
		for i := range dropCount {
			if r, _ := m.dropRects(i, x, y); r.contains(mx, my) {
				return false
			}
		}
		for i := 0; i < 4; i++ {
			sy := 184 + graphicsShift + i*50
			if inside(27, sy-14, 284, sy+14) {
				return false
			}
		}
	case MenuSound:
		for i := 0; i < 3; i++ {
			sy := 106 + 50*i
			if inside(30, sy-10, 226, sy+11) {
				return false
			}
		}
	case MenuUser:
		if inside(29, 126, 229, 155) {
			return false
		}
	}
	for _, c := range m.checks() {
		if inside(c.x, c.y, c.x+18, c.y+18) {
			return false
		}
	}
	first, end := m.bindingRange()
	for slot := first; slot < end; slot++ {
		bx, by := bindingOrigin(slot - first)
		if inside(bx, by, bx+55, by+23) {
			return false
		}
	}
	return true
}
