package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"math/rand/v2"
)

// Pets farther than this from the player are not moved, animated or drawn.
const petRange = 25

// Sphere radii that enclose a pet and a pair of wings, for frustum culling.
const (
	petCullRadius  = 3
	wingCullRadius = 4
)

// companionVisible culls a pet or wings without posing it.
func companionVisible(frustum render.Frustum, at render.V3, radius float32) bool {
	return frustum.SphereVisible(at.Add(render.V3{0, 1, 0}), radius)
}

type petActor struct {
	item      [2]uint8
	actor     *scene.CreatureActor
	pos       render.V3
	facing    render.V3
	checked   bool
	visible   bool
	own       bool // the local player's pet, for its effect option
	concealed bool
	running   bool
	walking   bool    // moving at the owner's walking pace
	idleAt    float64 // when a resting pet may next play its idle gesture
	// ownerPrev and ownerSpeed track the owner's smoothed ground speed.
	ownerPrev render.V3
	ownerVel  render.V3
	vel       render.V3
	dwell     float32 // seconds since the clip last changed
}

func (a *App) prepareSelfPet(pos, heading render.V3) {
	var item [2]uint8
	if a.state.InventoryReady {
		it := a.state.Inventory[[2]uint8{0, proto.PetSlot}]
		item = [2]uint8{it.Type, it.TypeID}
	} else if slot, ok := a.selfSlot(); ok {
		item = slot.Pet
	}
	item = a.selfCosmetic(item, func(s *proto.UserShape) [2]uint8 { return s.Pet })
	a.preparePet(&a.wv.selfPet, item, pos, heading, a.state.Self.Dead || a.wv.ladder.Active || a.transformed(a.state.SelfID), a.state.Self.Concealed, true, a.wv.walking)
}

func (a *App) resolvePet(p *petActor) *scene.CreatureActor {
	if p.item[0] == proto.PetType && !p.checked {
		p.checked = true
		if model, ok := a.itemModel(p.item[0], p.item[1]); ok {
			p.actor = a.assets.BuildPet(model)
		}
	}
	return p.actor
}

// preparePet moves a pet beside its owner. A concealed owner keeps the pet,
// drawn faded like the cape.
func (a *App) preparePet(p *petActor, item [2]uint8, owner, heading render.V3, hidden, concealed, own, walking bool) {
	if own {
		hidden = hidden || !a.clientSettings().Pets
	} else {
		hidden = hidden || !a.clientSettings().OtherPets
	}
	if p.item != item {
		*p = petActor{item: item}
	}
	p.concealed, p.own = concealed, own
	if item[0] != proto.PetType {
		return
	}
	// Keep distant actors in cache, but skip their movement, animation and draw.
	distanceFromSelf := owner.Sub(a.wv.pos)
	if hidden || distanceFromSelf.Dot(distanceFromSelf) > petRange*petRange || !own && a.beyondDetail(owner) {
		p.visible = false
		return
	}
	if a.resolvePet(p) == nil {
		return
	}
	heading[1] = 0
	heading = heading.Norm()
	right := render.V3{-heading[2], 0, heading[0]}
	target := owner.Sub(heading.Scale(.75)).Add(right.Scale(1.2))
	previous := p.pos
	gap := owner.Sub(p.pos)
	dt := min(max(float32(a.frameDT), 1e-4), .1)
	if !p.visible || gap.Dot(gap) > 30*30 {
		p.visible = false // placed anew, straight on its floor
		p.pos, p.facing, p.running, p.walking = target, heading, false, false
		p.vel, p.ownerVel, p.dwell = render.V3{}, render.V3{}, 1
	} else {
		// The pet is a damped follower of its slot beside the owner. It adds
		// the owner's velocity, so it keeps pace whatever the direction of
		// travel (forward, backward or sidestepping), and accelerates
		// gradually instead of snapping to the slot.
		moved := owner.Sub(p.ownerPrev)
		moved[1] = 0
		p.ownerVel = p.ownerVel.Add(moved.Scale(1 / dt).Sub(p.ownerVel).Scale(min(1, dt*10)))
		towards := target.Sub(p.pos)
		towards[1] = 0
		distance := towards.Len()
		want := p.ownerVel
		if distance > .05 {
			want = want.Add(towards.Scale(1 / distance).Scale(min(distance*5, 12)))
		}
		if m := want.Len(); m > 14 {
			want = want.Scale(14 / m)
		}
		change := want.Sub(p.vel)
		if m, limit := change.Len(), 40*dt; m > limit {
			change = change.Scale(limit / m)
		}
		p.vel = p.vel.Add(change)
		p.pos = p.pos.Add(p.vel.Scale(dt))
		speed := p.vel.Len()
		// A pet left behind runs to catch up even beside a walking owner.
		p.walking = walking && distance < 2.5
		// Hysteresis and a short dwell keep the clip from flickering.
		p.dwell += dt
		wantRun := p.running
		if p.running && speed < .5 {
			wantRun = false
		} else if !p.running && speed > 1.2 {
			wantRun = true
		}
		if wantRun != p.running && p.dwell > .25 {
			p.running, p.dwell = wantRun, 0
		}
		// Face the direction of travel, turning smoothly; rest facing the owner's heading.
		look := heading
		if speed > 1 {
			look = p.vel.Scale(1 / speed)
		}
		turned := p.facing.Add(look.Sub(p.facing).Scale(min(1, dt*8)))
		if turned.Len() > .01 {
			p.facing = turned.Norm()
		}
	}
	lastOwnerY := p.ownerPrev[1]
	p.ownerPrev = owner
	// The height also follows an owner that only climbs, dives or surfaces.
	if !p.visible || p.pos != previous || owner[1] != lastOwnerY {
		p.pos[1] = petHeight(a.wv.world, p.pos, owner)
	}
	p.visible = true
	p.actor.SetPetMotion(p.running, p.walking)
	a.petIdle(p)
	p.actor.Update(float32(a.frameDT))
	p.actor.SyncLoop(a.clock)
	p.actor.SetTransform(render.Basis(p.pos, p.facing.Scale(-1), render.V3{0, 1, 0}))
}

// petIdle plays a resting pet's occasional gesture on the creature schedule:
// after five seconds still, then every three to five with even odds.
func (a *App) petIdle(p *petActor) {
	switch {
	case p.running:
		p.idleAt = 0
	case p.idleAt == 0:
		p.idleAt = a.clock + 5
	case a.clock >= p.idleAt:
		p.idleAt = a.clock + float64(3+rand.IntN(3))
		if rand.IntN(2) == 0 {
			p.actor.PlayIdleVariation()
		}
	}
}

// petSwimLift raises a swimming pet from its owner's feet, well below the
// surface, to about where the owner's swimming body shows.
const petSwimLift = 1

// petFloorDepth reaches the ground under an owner high in the air.
const petFloorDepth = 500

// petHeight is the height a pet belongs at: beside its owner in the water, else
// on the floor under it, looked up from around the owner's height so that
// bridges and other structures hold it above the terrain. A pet is never in the
// air: it does not follow a jumping or falling owner and has no fall of its own.
// Steep faces count as floor: on uneven ground they are what the pet runs on.
func petHeight(w *scene.World, pos, owner render.V3) float32 {
	if w.SwimmingAt(owner[0], owner[1], owner[2]) {
		return owner[1] + petSwimLift
	}
	origin, down := render.V3{pos[0], owner[1] + 1.5, pos[2]}, render.V3{0, -1, 0}
	floor, ok := w.RayClick(origin, down, 4)
	if !ok {
		floor, ok = w.RayClick(origin, down, petFloorDepth)
	}
	// Outdoors nothing under the terrain holds a pet: on a steep hillside the
	// ground beside the owner is above both rays. Only an owner who is under the
	// terrain has a pet down there.
	if w.HasTerrain() && owner[1] > w.Height(owner[0], owner[2])-1 {
		if h := w.Height(pos[0], pos[2]); !ok || floor[1] < h {
			return h
		}
	}
	if ok {
		return floor[1]
	}
	return pos[1]
}

func (a *App) queuePet(p *petActor, frustum render.Frustum) {
	s := a.scene3d
	if p.visible && !s.Shadow && s.ClipPlane == ([4]float32{}) && companionVisible(frustum, p.pos, petCullRadius) {
		a.queueCompanion(p.actor, p.concealed, p.own)
	}
}

// queueCompanion queues a posed pet or wings with the crowd. One that carries
// MON effects is drawn at once, so its transparent particles stay ordered with
// the opaque geometry around them, as for monsters.
func (a *App) queueCompanion(actor *scene.CreatureActor, concealed, own bool) {
	actor.Concealed, actor.FadeOpacity = concealed, 0
	if concealed {
		actor.FadeOpacity = render.GhostOpacity
	}
	a.wv.mobPoseSamples.Sample(actor.Character)
	effects := a.prepareCompanionEffects(actor, own)
	if effects && actor.HasDrawEffects() {
		a.flushCharacterBatch()
		actor.Draw(a.skinner, a.scene3d)
		actor.DrawEffects(a.scene3d)
		return
	}
	a.wv.crowdCharacters = append(a.wv.crowdCharacters, actor.Character)
}

// prepareCompanionEffects runs the MON effects under the owner's skill effect
// option, like a mount's.
func (a *App) prepareCompanionEffects(actor *scene.CreatureActor, own bool) bool {
	enabled := a.clientSettings().SkillEffects
	if !own {
		enabled = a.clientSettings().OtherSkillEffects
	}
	actor.PrepareEffects(float32(a.frameDT), enabled, true, &a.vehicle.effectBudget)
	return enabled
}

func (a *App) drawRosterPet(w *scene.World, owner render.V3) {
	item := a.chars.Chars[a.chars.Selected].Pet
	if a.rosterPet.item != item {
		a.rosterPet = petActor{item: item}
	}
	pet := a.resolvePet(&a.rosterPet)
	if pet == nil || !a.clientSettings().Pets {
		return
	}
	// Core places the pet to the side of the character on the selection scene.
	pos := owner.Add(render.V3{-1.5, 0, 1})
	pos[1] = w.Height(pos[0], pos[2])
	pet.SetTransform(render.Basis(pos, selectActorFwd.Scale(-1), render.V3{0, 1, 0}))
	pet.Update(float32(a.frameDT))
	if s := a.scene3d; pet.Visible(render.ViewFrustum(s.View, s.VisibilityProjection()), s.ClipPlane) {
		a.prepareCompanionEffects(pet, true)
		pet.Draw(a.skinner, s)
		pet.DrawEffects(s)
	}
}
