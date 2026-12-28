package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// fogView keeps the clock of Volumetric Fog.
type fogView struct{ seconds float32 }

// apply adds distance mist to the screen pass.
func (f *fogView) apply(w *vulkan.Weather, view render.M4, eye, target render.V3, fogEnd, far, dt float32) {
	f.seconds += dt
	if f.seconds > 3600 {
		f.seconds -= 3600
	}
	if w.Kind == 0 {
		*w = cameraWeather(view, eye, fogEnd, far)
		w.Seconds = f.seconds
	}
	w.Fog = 1
	// A detail of the far distance, placed within what the map lets one see and
	// measured past the character, so that zooming out does not bring it closer.
	w.FogStart = target.Sub(eye).Len() + fogEnd*.4
	w.FogRamp = fogEnd * .45
	w.Sun = daySkies[1].sun.Norm()
}
