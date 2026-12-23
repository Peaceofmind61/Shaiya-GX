package app

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// Better Skies: the seven skies a map can be painted in.
type daySky struct {
	zenith, horizon, glow render.V3
	light, lift           render.V3 // how the scenery is lit: a multiplier and a shadow tint
	sun                   render.V3 // towards the sun, or the moon at night
	disc, stars           float32
	rays                  float32 // strength of Better Illumination's shafts
	lamps                 float32 // how much effects light their surroundings at night
}

// Morning, midday, afternoon, sunset, dusk and night, in the order of /day 1..6, then the aurora, which the clock never picks: /day 7.
// The sun and moon stay low so the light they cast falls across the scenery.
var daySkies = [7]daySky{
	// Morning: a clear celeste sky over a vanilla horizon, with a yellow sun.
	// Stars below zero select the dawn painting.
	{zenith: render.V3{.33, .48, .80}, horizon: render.V3{.99, .80, .58}, glow: render.V3{1, .84, .50},
		light: render.V3{1.07, .98, .89}, lift: render.V3{.020, .012, .022}, sun: render.V3{.86, .16, .48}, disc: .048, stars: -1, rays: 1.1},
	{zenith: render.V3{.15, .39, .75}, horizon: render.V3{.57, .72, .86}, glow: render.V3{.92, .88, .76},
		light: render.V3{1.03, 1.02, 1}, sun: render.V3{0, .33, .944}, disc: .035, rays: .75},
	// Afternoon: an ordinary warm afternoon, the sun sinking in the west.
	{zenith: render.V3{.20, .44, .78}, horizon: render.V3{.80, .77, .67}, glow: render.V3{.99, .82, .52},
		light: render.V3{1.06, .99, .88}, lift: render.V3{.014, .011, .006}, sun: render.V3{-.50, .27, .82}, disc: .04, rays: .9},
	{zenith: render.V3{.29, .28, .56}, horizon: render.V3{1, .53, .27}, glow: render.V3{1, .66, .28},
		light: render.V3{1.11, .83, .66}, lift: render.V3{.04, .005, .04}, sun: render.V3{-.80, .12, .59}, disc: .03, rays: 1.25},
	// Dusk: deep blue turning to amber and rose rather than violet.
	{zenith: render.V3{.07, .13, .30}, horizon: render.V3{.72, .42, .36}, glow: render.V3{.96, .56, .38},
		light: render.V3{.78, .70, .76}, lift: render.V3{.02, .016, .03}, sun: render.V3{-.84, .03, .54}, disc: .05, stars: .35, rays: .85, lamps: .3},
	// Night: the same sky, but the land stays dim and natural.
	{zenith: render.V3{.030, .055, .145}, horizon: render.V3{.145, .22, .38}, glow: render.V3{.70, .78, .95},
		light: render.V3{.36, .42, .60}, lift: render.V3{.008, .013, .028}, sun: render.V3{-.34, .23, .912}, disc: .03, stars: 1, rays: .55, lamps: 1},
	// Aurora: Phoenix's northern-lights night. Only /day 7 shows it. Stars above
	// one carry the strength of the curtains.
	{zenith: render.V3{.020, .045, .110}, horizon: render.V3{.080, .130, .225}, glow: render.V3{.55, .64, .80},
		light: render.V3{.33, .44, .56}, lift: render.V3{.007, .014, .026}, sun: render.V3{-.34, .23, .912}, disc: .03, stars: 2, rays: .5, lamps: 1},
}

const nightLightIntensity = 1.24

// lightReach extends the light gradually as dusk turns to night.
func (s daySky) lightReach() float32 { return 1 + .16*s.lamps }

// clockSky follows the player's own clock, as the minimap does.
func clockSky(hour int) int {
	switch {
	case hour >= 6 && hour < 11:
		return 0
	case hour >= 11 && hour < 15:
		return 1
	case hour >= 15 && hour < 17:
		return 2
	case hour >= 17 && hour < 19:
		return 3
	case hour >= 19 && hour < 21:
		return 4
	}
	return 5
}

type dayView struct {
	chosen  int // /day 1..7; zero follows the clock
	current daySky
	started bool
	seconds float32
}

// index is the time of day in force: the /day choice, else the clock's.
func (d *dayView) index() int {
	if d.chosen > 0 {
		return d.chosen - 1
	}
	return clockSky(time.Now().Hour())
}

// update eases towards the wanted time of day over a couple of seconds.
func (d *dayView) update(dt float32) daySky {
	want := daySkies[d.index()]
	d.seconds += dt
	if d.seconds > 3600 {
		d.seconds -= 3600
	}
	if !d.started {
		d.current, d.started = want, true
		return d.current
	}
	t := min(max(dt, 0)*1.5, 1)
	mix := func(a *render.V3, b render.V3) { *a = a.Add(b.Sub(*a).Scale(t)) }
	c := &d.current
	mix(&c.zenith, want.zenith)
	mix(&c.horizon, want.horizon)
	mix(&c.glow, want.glow)
	mix(&c.light, want.light)
	mix(&c.lift, want.lift)
	mix(&c.sun, want.sun)
	c.disc += (want.disc - c.disc) * t
	c.stars += (want.stars - c.stars) * t
	c.rays += (want.rays - c.rays) * t
	c.lamps += (want.lamps - c.lamps) * t
	return d.current
}

// fog is the horizon a little dimmed, greyed by bad weather.
func (s daySky) fog(overcast float32) render.V3 {
	c := s.horizon.Scale(.92)
	grey := float32(math.Min(1, float64(.299*c[0]+.587*c[1]+.114*c[2])*.95))
	return c.Add(render.V3{grey, grey, grey}.Sub(c).Scale(.7 * overcast))
}

// lighting carries the aurora's changing colour into the sky and ambient
// fill. The overcast attenuation leaves moonlight dominant under cloud cover.
func (s daySky) lighting(seconds, overcast float32) (light, lift [4]float32) {
	light = [4]float32{s.light[0], s.light[1], s.light[2], 1}
	lift = [4]float32{s.lift[0], s.lift[1], s.lift[2], 0}
	if strength := max(s.stars-1, 0); strength > 0 {
		violet := .5 + .5*float32(math.Sin(float64(seconds)*(2*math.Pi/48)))
		greenTint, violetTint := render.V3{.003, .016, .007}, render.V3{.007, .007, .021}
		tint := greenTint.Add(violetTint.Sub(greenTint).Scale(violet))
		for i := range tint {
			lift[i] += tint[i] * strength * (1 - .65*overcast)
		}
		lift[3] = violet
	}
	return light, lift
}

// palette packs the sky for the shader.
func (s daySky) palette(overcast, seconds float32) render.M4 {
	sun := s.sun.Norm()
	return render.M4{
		s.zenith[0], s.zenith[1], s.zenith[2], s.stars,
		s.horizon[0], s.horizon[1], s.horizon[2], overcast,
		s.glow[0], s.glow[1], s.glow[2], seconds,
		sun[0], sun[1], sun[2], s.disc,
	}
}

// sunRays places the shafts of light where the painted sun or moon stands, seen
// by this camera; they fade out as it turns away and under bad weather.
func (s daySky) sunRays(view render.M4, width, height int, fovY, overcast float32) vulkan.SunRays {
	sun := s.sun.Norm()
	x := sun[0]*view[0] + sun[1]*view[4] + sun[2]*view[8]
	y := sun[0]*view[1] + sun[1]*view[5] + sun[2]*view[9]
	z := sun[0]*view[2] + sun[1]*view[6] + sun[2]*view[10]
	facing := min(max((z-.15)/.45, 0), 1)
	if facing <= 0 || width <= 0 || height <= 0 {
		return vulkan.SunRays{}
	}
	tan := float32(math.Tan(float64(fovY) / 2))
	screenX := .5 + .5*x/(z*tan*float32(width)/float32(height))
	screenY := .5 + .5*y/(z*tan)
	// At the edge a nearby disc can still cast shafts. Farther offscreen
	// the radial filter contributes nothing useful, so skip the pass.
	outside := max(0, -screenX, screenX-1, -screenY, screenY-1)
	edge := 1 - min(outside/.18, 1)
	if edge <= 0 {
		return vulkan.SunRays{}
	}
	return vulkan.SunRays{
		X:        screenX,
		Y:        screenY,
		Color:    s.glow,
		Strength: .65 * s.rays * facing * edge * (1 - .8*min(max(overcast, 0), 1)),
	}
}

// dayCommand handles the client-side GM command /day.
func (a *App) dayCommand(text string) bool {
	fields := strings.Fields(text)
	if len(fields) == 0 || !strings.EqualFold(fields[0], "/day") || a.state == nil || !(a.state.Self.IsGM || a.state.Self.IsTester) || a.wv == nil {
		return false
	}
	n := -1
	if len(fields) == 2 {
		if v, err := strconv.Atoi(fields[1]); err == nil && v >= 0 && v <= len(daySkies) {
			n = v
		}
	}
	if n >= 0 {
		a.wv.day.chosen = n
	}
	return true
}
