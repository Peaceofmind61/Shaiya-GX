package app

import "github.com/Spelunkern/Shaiya-GX/internal/render"

// sunShadowLight is the direction the sun shines for Dynamic Shadows: from
// the side of the sky where GX draws it, 55 degrees high.
var sunShadowLight = render.V3{0, -.819, -.574}

// sunShadowRaised keeps a light's compass direction but never lets it shine
// lower than sunShadowLight: a setting sun would stretch shadows across the
// ground and make them crawl over slopes.
func sunShadowRaised(light render.V3) render.V3 {
	light = light.Norm()
	flat := render.V3{light[0], 0, light[2]}
	if -light[1] >= -sunShadowLight[1] || flat.Len() == 0 {
		return light
	}
	flat = flat.Norm().Scale(-sunShadowLight[2])
	return render.V3{flat[0], sunShadowLight[1], flat[2]}
}

// sunShadowsActive: Dynamic Shadows covers outdoor maps and replaces the
// original silhouette and blob shadows there.
func (a *App) sunShadowsActive() bool {
	v := a.wv
	return a.clientSettings().DynamicShadows && v != nil && v.world != nil && v.world.Sky != nil && !a.editorPreview
}

func (a *App) captureSunShadows() {
	v, s := a.wv, a.scene3d
	if v.self == nil {
		return
	}
	center := render.V3{v.self.World[12], v.self.World[13], v.self.World[14]}
	// Cloud cover softens the shadows; they stay readable in rain and snow.
	strength := .44 * (1 - .25*min(v.weather.blend, 1))
	s.ClearSun()
	direction := sunShadowLight
	if v.painted {
		direction = sunShadowRaised(s.LightDir)
		strength *= 1 - .55*min(max(v.day.current.stars, 0), 1)
	}
	s.CaptureSun(&v.sunShadow, direction, center, strength, func() {
		v.world.DrawOpaque(s)
		a.drawNPCs()
		a.drawSelf()
		if wings := a.selfShadowWings(); wings != nil {
			wings.Draw(a.skinner, s)
		}
		if pet := a.selfShadowPet(); pet != nil {
			pet.Draw(a.skinner, s)
		}
		a.drawMonsters()
		a.drawTransforms()
	})
}
