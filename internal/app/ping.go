package app

import (
	"fmt"
	"time"
)

// pingHUD paces the latency probe shown after the graphics API.
type pingHUD struct{ next time.Time }

// pingSlot is the widest usual reading; its width is reserved so the centred
// line does not shift as the value changes.
const pingSlot = "Ping: 000 ms"

// updatePing probes once a second.
func (a *App) updatePing() {
	if a.screen != screenWorld || a.world == nil {
		return
	}
	if now := time.Now(); now.After(a.ping.next) {
		a.ping.next = now.Add(time.Second)
		a.world.Ping()
	}
}

// pingReading is the text and colour of the meter, empty outside the world.
func (a *App) pingReading() (string, [4]float32) {
	if a.screen != screenWorld || a.world == nil {
		return "", performanceNeutral
	}
	rtt, ok := a.world.RTT()
	if !ok {
		return "Ping: --", performanceNeutral
	}
	ms := rtt.Milliseconds()
	color := performanceBad
	switch {
	case ms <= 80:
		color = performanceGood
	case ms <= 150:
		color = performanceFair
	case ms <= 250:
		color = performanceWarn
	}
	return fmt.Sprintf("Ping: %d ms", ms), color
}
