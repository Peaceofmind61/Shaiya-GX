package app

import (
	"cmp"
	"slices"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

const (
	// Other players' auras farther than this are not simulated or drawn.
	auraRange = 30
	// Only the nearest others keep their aura in a crowd: every drawn
	// particle costs CPU and overdraw.
	auraLimit = 32
	// Sphere that encloses an aura, for frustum culling.
	auraCullRadius = 4
)

// auraActor is the aura effect of one character, standing at its feet.
type auraActor struct {
	item    [2]uint8
	effect  *scene.Effect
	checked bool
}

func (a *App) selfAuraItem() [2]uint8 {
	return a.selfCosmetic(a.ownAuraItem(), func(s *proto.UserShape) [2]uint8 { return s.Aura })
}

func (a *App) ownAuraItem() [2]uint8 {
	if a.state.InventoryReady {
		it := a.state.Inventory[[2]uint8{0, proto.AuraSlot}]
		return [2]uint8{it.Type, it.TypeID}
	}
	if slot, ok := a.selfSlot(); ok {
		return slot.Aura
	}
	return [2]uint8{}
}

// auraGroup is the one simulation that every visible wearer of an aura shares.
type auraGroup struct {
	effect  *scene.Effect
	checked bool
	at      []render.V3 // this frame's other wearers
	own     []render.V3 // the player's own, which follows the ground
}

// auraWearer is another player's aura waiting to be chosen by distance.
type auraWearer struct {
	model    uint8
	at       render.V3
	distance float32 // squared, from the player
}

// advanceAura moves an aura to a position and simulates one frame, returning
// the effect to draw. Its particles stay attached, so they move with the body.
func (a *App) advanceAura(u *auraActor, item [2]uint8, at render.V3) *scene.Effect {
	if u.item != item {
		*u = auraActor{item: item}
	}
	if item[0] != proto.AuraType {
		return nil
	}
	if !u.checked || u.effect != nil && u.effect.Done() {
		u.checked, u.effect = true, nil
		if model, ok := a.itemModel(item[0], item[1]); ok {
			u.effect = a.assets.BuildAura(model)
		}
	}
	if u.effect == nil {
		return nil
	}
	m := render.Identity()
	m[12], m[13], m[14] = at[0], at[1], at[2]
	u.effect.SetAttachedTransform(m)
	u.effect.Update(float32(a.frameDT))
	return u.effect
}

// auraFeet is where a character's aura stands: at its feet, or under the mount
// that carries it, its own or the driver's.
func (a *App) auraFeet(id uint32, v proto.VehicleState, c *scene.Character) render.V3 {
	if c == nil {
		return render.V3{}
	}
	if c.Mounted {
		if v.State == proto.VehiclePassenger {
			id = v.Driver
		}
		if m := a.driverMount(id); m != nil {
			return render.V3{m.World[12], m.World[13], m.World[14]}
		}
	}
	return render.V3{c.World[12], c.World[13], c.World[14]}
}

// queueAura collects a visible character's aura for drawAuras. It runs in the
// main pass only.
func (a *App) queueAura(item [2]uint8, owner *scene.Character, at render.V3, hidden, own bool, frustum render.Frustum) {
	s := a.scene3d
	enabled := a.clientSettings().Aura
	if !own {
		enabled = a.clientSettings().OtherAuras
	}
	if item[0] != proto.AuraType || owner == nil || hidden || !enabled || s.Shadow || s.ClipPlane != ([4]float32{}) {
		return
	}
	d := at.Sub(a.wv.pos)
	if !own && (d.Dot(d) > auraRange*auraRange || a.beyondDetail(at)) || !companionVisible(frustum, at, auraCullRadius) {
		return
	}
	model, ok := a.itemModel(item[0], item[1])
	switch {
	case !ok:
	case own:
		a.wv.auras[model].own = append(a.wv.auras[model].own, at)
	default:
		a.wv.auraOthers = append(a.wv.auraOthers, auraWearer{model, at, d.Dot(d)})
	}
}

// drawAuras simulates each worn aura once and draws it under all its wearers,
// after the opaque characters.
func (a *App) drawAuras() {
	others := a.wv.auraOthers
	if len(others) > auraLimit {
		slices.SortFunc(others, func(x, y auraWearer) int { return cmp.Compare(x.distance, y.distance) })
		others = others[:auraLimit]
	}
	for _, w := range others {
		a.wv.auras[w.model].at = append(a.wv.auras[w.model].at, w.at)
	}
	a.wv.auraOthers = a.wv.auraOthers[:0]
	for model := range a.wv.auras {
		group := &a.wv.auras[model]
		if len(group.at)+len(group.own) == 0 {
			continue
		}
		if !group.checked || group.effect != nil && group.effect.Done() {
			group.checked, group.effect = true, a.assets.BuildAura(uint8(model))
		}
		if group.effect != nil {
			group.effect.SetAttachedTransform(render.Identity())
			group.effect.Update(float32(a.frameDT))
			if len(group.own) > 0 {
				scene.DrawEffectInstances(a.scene3d, group.effect, group.own, a.wv.world)
			}
			if len(group.at) > 0 {
				scene.DrawEffectInstances(a.scene3d, group.effect, group.at, nil)
			}
			for _, wearers := range [][]render.V3{group.own, group.at} {
				for _, at := range wearers {
					scene.AddAuraLight(a.scene3d, group.effect, at)
				}
			}
		}
		group.own, group.at = group.own[:0], group.at[:0]
	}
}

// drawRosterAura draws the selected character's aura on the selection scene.
func (a *App) drawRosterAura(owner *scene.Character) {
	if a.chars.Selected < 0 || a.chars.Selected >= len(a.chars.Chars) || a.chars.Chars[a.chars.Selected] == nil {
		return
	}
	item := a.chars.Chars[a.chars.Selected].Aura
	if !a.clientSettings().Aura {
		return
	}
	at := render.V3{owner.World[12], owner.World[13], owner.World[14]}
	if effect := a.advanceAura(&a.rosterAura, item, at); effect != nil {
		effect.Draw(a.scene3d)
		scene.AddAuraLight(a.scene3d, effect, at)
	}
}
