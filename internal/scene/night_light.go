package scene

import (
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/effect"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// effectLight is what an effect throws on its surroundings at night: its own
// colour, taken from its art, at the middle of its emitters.
type effectLight struct {
	color  [3]float32
	offset render.V3
}

func (l effectLight) lit() bool { return l.color != [3]float32{} }

const blendOne = 1 // destination ONE: an additive, self-lit layer

// lightTint is the colour of a texture's visible, bright texels, weighted by
// how bright they are.
func (a *Assets) lightTint(file string) [3]float32 {
	key := strings.ToLower(file)
	if tint, ok := a.lightTints[key]; ok {
		return tint
	}
	var tint [3]float32
	if raw, err := a.Arc.ReadFile(file); err == nil {
		if decoded, err := img.DecodeResource(file, raw); err == nil {
			var pixels []byte
			if decoded.RGBA != nil {
				pixels = decoded.RGBA.Pix
			} else if decoded.DDS != nil {
				pixels, _ = decoded.DDS.LevelRGBA(min(2, len(decoded.DDS.Levels)-1))
			}
			tint = pixelTint(pixels)
		}
	}
	if a.lightTints == nil {
		a.lightTints = map[string][3]float32{}
	}
	a.lightTints[key] = tint
	return tint
}

func pixelTint(rgba []byte) (tint [3]float32) {
	var total float32
	for i := 0; i+3 < len(rgba); i += 4 {
		p := rgba[i : i+4]
		weight := float32(max(p[0], p[1], p[2])) * float32(p[3])
		weight *= weight
		for c := range 3 {
			tint[c] += float32(p[c]) * weight
		}
		total += weight
	}
	for c := range tint {
		tint[c] /= max(total, 1) * 255
	}
	return tint
}

// lampColor turns a raw tint into a light: the hue at full value, with white
// and grey effects (mist, water spray) far weaker than coloured ones.
func lampColor(raw [3]float32) (color [3]float32) {
	top, low := max(raw[0], raw[1], raw[2]), min(raw[0], raw[1], raw[2])
	if top < .08 {
		return color
	}
	strength := .3 + .7*(top-low)/top
	for i := range color {
		color[i] = raw[i] / top * strength
	}
	return color
}

// dustArt is smoke, dust, steam, fog, cloud and the mist glow particles.
// Map effects use these as volume, not as lamps; weapon glows and auras still light from them.
func dustArt(file string) bool {
	name := strings.ToLower(path.Base(strings.ReplaceAll(file, `\`, "/")))
	stem := strings.TrimSuffix(name, path.Ext(name))
	return strings.HasPrefix(stem, "smo") || strings.Contains(stem, "smoke") || strings.HasPrefix(stem, "fog") || strings.Contains(stem, "cloud") || strings.Contains(stem, "_smo") || stem == "particle003" || stem == "particle008"
}

// emittersLight averages the additive emitters of an effect. skipDust drops
// map smoke and dust so a field dust cloud stays dark while a torch keeps its fire.
func (a *Assets) emittersLight(l *effect.Library, emitters []effectEmitter, skipDust bool) (light effectLight) {
	var sum [3]float32
	var offset render.V3
	n := float32(0)
	for _, e := range emitters {
		d := e.definition
		if d.Parameters().DestinationBlend != blendOne || len(d.Textures) == 0 {
			continue
		}
		id := d.Textures[0]
		if id < 0 || int(id) >= len(l.Textures) {
			continue
		}
		file := "Effect/DDS/" + path.Base(strings.ReplaceAll(l.Textures[id], `\`, "/"))
		if skipDust && dustArt(file) {
			continue
		}
		tint := a.lightTint(file)
		if len(d.Colors) > 0 {
			var mean [3]float32
			for _, f := range d.Colors {
				for c := range 3 {
					mean[c] += f.RGBA[c] / float32(len(d.Colors))
				}
			}
			for c := range 3 {
				tint[c] *= mean[c]
			}
		}
		for c := range 3 {
			sum[c] += tint[c]
		}
		offset = offset.Add(render.V3(d.Position))
		n++
	}
	if n > 0 {
		light.color = lampColor([3]float32{sum[0] / n, sum[1] / n, sum[2] / n})
		light.offset = offset.Scale(1 / n)
	}
	return light
}

func addLight(s *render.Scene3D, at render.V3, color [3]float32, radius float32) {
	s.AddNightLight(vulkan.NightLight{Pos: at, Radius: radius, Color: color})
}

// Wall torches are the dungeon reference: lamp glow about 2.3, pool radius 12,
// and lamp colour no stronger than 0.82.
const dungeonTorchGlow, dungeonTorchReach, dungeonTorchPower = 2.3, 12, .82

func effectGlow(emitters []effectEmitter) (size float32) {
	for _, e := range emitters {
		if e.definition == nil || e.definition.Parameters().DestinationBlend != blendOne {
			continue
		}
		for _, key := range e.definition.Sub3 {
			size = max(size, key.Unk1, key.Unk2)
		}
	}
	return size
}

func dungeonGlow(size float32) float32 {
	if size <= dungeonTorchGlow {
		return 1
	}
	return dungeonTorchGlow / size
}

// dungeonLamp keeps a dungeon light inside the wall-torch pool. A taller lamp
// stays short, and a larger or stronger lamp throws less colour.
func dungeonLamp(color [3]float32, radius, glow float32) ([3]float32, float32) {
	radius = min(radius, dungeonTorchReach)
	scale := glow
	if power := max(color[0], color[1], color[2]); power > dungeonTorchPower {
		scale *= dungeonTorchPower / power
	}
	for i := range color {
		color[i] *= scale
	}
	return color, radius
}

// groundLight keeps a lamp over the floor under it. A flame on a tall pillar
// still reaches that floor, and a placement buried below it does not light
// the surface from underneath.
func groundLight(radius, lightY, groundY float32) (float32, bool) {
	if lightY < groundY-5 {
		return 0, false
	}
	if above := lightY - groundY; above > 0 {
		radius = max(radius, above+6)
	}
	return radius, true
}

// lightGround is the terrain on a field, or the dungeon floor under the light.
// The search starts above the light so a buried placement still finds the floor.
func (w *World) lightGround(at render.V3) (float32, bool) {
	if w == nil {
		return 0, false
	}
	if w.HasTerrain() {
		return w.Height(at[0], at[2]), true
	}
	if w.physics == nil {
		return 0, false
	}
	if y, ok := w.physics.Below(at[0], at[1]+.5, at[2], 80); ok {
		return y, true
	}
	return w.physics.Below(at[0], at[1]+6, at[2], 86)
}

// addEnchantLight lights around the particles a weapon enchantment has in the air.
func addEnchantLight(s *render.Scene3D, enchant *weaponEnchant) {
	if s.NightGlow <= 0 || len(enchant.worlds) == 0 {
		return
	}
	var at render.V3
	for _, m := range enchant.worlds {
		at = at.Add(render.V3{m[12], m[13], m[14]})
	}
	var sum [3]float32
	for _, layer := range enchant.recipe.layers {
		for c := range 3 {
			sum[c] += layer.tint[c]
		}
	}
	color := lampColor([3]float32{sum[0] / float32(len(enchant.recipe.layers)), sum[1] / float32(len(enchant.recipe.layers)), sum[2] / float32(len(enchant.recipe.layers))})
	if color == [3]float32{} {
		return
	}
	for c := range color {
		color[c] *= .75
	}
	addLight(s, at.Scale(1/float32(len(enchant.worlds))), color, 3.5)
}

func addGlowLight(s *render.Scene3D, glow *Effect, matrix render.M4) {
	if s.NightGlow > 0 && glow.light.lit() {
		color := glow.light.color
		for c := range color {
			color[c] *= .6
		}
		addLight(s, transformPoint(glow.light.offset, matrix), color, 3)
	}
}
