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
	day     dayView
	fog     fogView
	shadow  render.SunShadow
	lamps   []vulkan.NightLight
	painted bool
	palette render.M4
}

// beginSelectSky applies Better Skies before the map is drawn.
func (a *App) beginSelectSky(w *scene.World, settings ui.ClientSettings) {
	v, s := &a.selection, a.scene3d
	v.painted = settings.BetterSkies && w.Sky != nil
	s.NightGlow, s.Lights = 0, s.Lights[:0]
	s.Pushers = [render.GrassPushers][4]float32{}
	s.RealisticWater = settings.RealisticWater
	if !v.painted {
		return
	}
	if a.wv != nil {
		v.day.chosen = a.wv.day.chosen
	}
	sky := v.day.update(float32(a.frameDT))
	v.palette = sky.palette(0, v.day.seconds)
	s.FogColor = sky.fog(0)
	s.ClearBackground(s.FogColor)
	s.DayLight, s.DayLift = sky.lighting(v.day.seconds, 0)
	s.NightGlow = sky.lamps * nightLightIntensity
	s.LightDir = sky.sun.Norm().Scale(-1)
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
	if v.painted {
		direction = s.LightDir
		strength *= 1 - .55*min(max(v.day.current.stars, 0), 1)
	}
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
		if v.painted {
			fog.Sun = v.day.current.sun.Norm()
		}
		s.SetWeather(fog)
	}
	if s.NightGlow > .01 {
		v.lamps = render.PickNightLights(v.lamps, s.Lights, eye, render.ViewFrustum(s.View, s.VisibilityProjection()), s.NightGlow, v.day.current.lightReach())
		s.SetNightLights(vulkan.NightLights{
			Right: [3]float32{s.View[0], s.View[4], s.View[8]}, Up: [3]float32{s.View[1], s.View[5], s.View[9]},
			Forward: [3]float32{s.View[2], s.View[6], s.View[10]}, Eye: eye,
			TanHalfY: float32(math.Tan(selectFOV / 2)), Near: near, Far: far, Lights: v.lamps,
		})
	}
	s.NightGlow, s.Lights = 0, s.Lights[:0]
	if v.painted && settings.BetterIllumination {
		s.SetSunRays(v.day.current.sunRays(s.View, width, height, selectFOV, 0))
	}
	s.DayLight, s.DayLift = [4]float32{}, [4]float32{}
}
