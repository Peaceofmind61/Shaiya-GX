package app

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

const selectFOV = math.Pi / 4

// selectView is what the character selection keeps to draw the GX effects: it
// is an ordinary map, unlike the login and creation stages.
type selectView struct {
	fog fogView
}

// endSelectAtmosphere adds the screen effects once the map is drawn.
func (a *App) endSelectAtmosphere(w *scene.World, eye, target render.V3, width, height int, settings ui.ClientSettings) {
	v, s := &a.selection, a.scene3d
	const near, far = .1, 400
	if settings.VolumetricFog && w.Sky != nil {
		var fog vulkan.Weather
		v.fog.apply(&fog, s.View, eye, target, s.FogEnd, far, float32(a.frameDT))
		fog.TanHalf = float32(math.Tan(selectFOV / 2))
		fog.Haze = s.FogColor
		s.SetWeather(fog)
	}
}
