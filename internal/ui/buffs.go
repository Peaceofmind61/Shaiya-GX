package ui

import "fmt"

// Buffs and debuffs share one movable strip of up to BuffLines rows. The limit
// is visual only: effects beyond it stay active.
const (
	BuffColumns = 8
	BuffLines   = 4
)

// BuffLayout places the strip. Native icons are 32px; the 6px gap follows
// Phoenix, duration bars follow 0x4a2fa0.
type BuffLayout struct{ Position WindowPosition }

func (b *BuffLayout) Rect(w, h, count int) (x, y, width, height int) {
	columns := max(1, min(BuffColumns, w/38))
	count = max(1, min(count, BuffColumns*BuffLines))
	width = max(32, min(count, columns)*38-6)
	height = max(37, ((count+columns-1)/columns)*44-7)
	// The strip hangs from its first full row: more effects only add rows
	// below, never moving the ones already shown.
	anchorW, anchorH := b.Anchor(w)
	x, y = b.Position.Origin(w, h, anchorW, anchorH, max(0, min(w/2+128, w-anchorW)), 60)
	return
}

// Anchor is the size the saved position refers to, whatever the effect count.
func (b *BuffLayout) Anchor(w int) (width, height int) {
	return max(32, max(1, min(BuffColumns, w/38))*38-6), 37
}

func (b *BuffLayout) Slot(w, h, index, count int) (int, int) {
	x, y, _, _ := b.Rect(w, h, count)
	columns := max(1, min(BuffColumns, w/38))
	return x + (index%columns)*38, y + (index/columns)*44
}
func BuffSlot(w, index int) (int, int) {
	b := BuffLayout{}
	return b.Slot(w, 768, index, BuffColumns*BuffLines)
}
func BuffHit(w, count, mx, my int) int {
	for i := 0; i < count; i++ {
		x, y := BuffSlot(w, i)
		if mx >= x && mx < x+32 && my >= y && my < y+37 {
			return i
		}
	}
	return -1
}

// BuffDuration is presentation only; reaching zero never removes a buff.
func BuffDuration(seconds uint32, timed bool) string {
	if !timed {
		return "-"
	}
	if seconds >= 3600 {
		return fmt.Sprintf("%dh", (seconds-1)/3600+1)
	}
	if seconds >= 60 {
		return fmt.Sprintf("%dm", (seconds-1)/60+1)
	}
	return fmt.Sprintf("%ds", seconds)
}

// BuffRemainingText is the PS0107 hover footer (0x49eb50). The caller in
// 0x4b8e02 omits it when no whole seconds remain.
func BuffRemainingText(seconds uint32) string {
	if seconds == 0 {
		return ""
	}
	days := seconds / 86400
	clock := fmt.Sprintf("%02d:%02d:%02d", seconds/3600%24, seconds/60%60, seconds%60)
	if days != 0 {
		return fmt.Sprintf("%02d - %s", days, clock)
	}
	return clock
}
