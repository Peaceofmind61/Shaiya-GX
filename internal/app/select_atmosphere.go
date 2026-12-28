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
	fog    fogView
	shadow render.SunShadow
}

// selectShadows casts Dynamic Shadows around the character; it reports whether
// they replace the menu's silhouette shadow.
func (a *App) selectShadows(w *scene.World, actor *scene.Character, settings ui.ClientSettings) bool {
	v, s := &a.selection, a.scene3d
	if !settings.DynamicShadows || w.Sky == nil || actor == nil {
		v.shadow.Delete()
		return false
	}
	center := render.V3{actor.World[12], actor.World[13], actor.World[14]}
	s.ClearSun()
	direction, strength := sunShadowLight, float32(.44)
	s.CaptureSun(&v.shadow, direction, center, strength, func() {
		w.DrawOpaque(s)
		actor.Draw(a.skinner, s)
	})
	return true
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
