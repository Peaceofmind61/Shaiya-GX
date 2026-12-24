package app

import (
	"cmp"
	"slices"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

const (
	remoteCloakRange  = 30
	remoteEffectRange = 45
	remoteEffectLimit = 64
)

func presentationInRange(eye, position render.V3, distance float32) bool {
	delta := position.Sub(eye)
	return delta.Dot(delta) <= distance*distance
}

type remoteEffectCandidate struct {
	distance   float32
	effect     *scene.Effect
	projectile int // -1 for effects and weapon visuals
	weapon     scene.WeaponVisual
}

type remoteEffectSelection struct {
	active, collecting bool
	eye                render.V3
	frustum            render.Frustum
	clip               [4]float32
	candidates         []remoteEffectCandidate
	effects            map[*scene.Effect]bool
	projectiles        []bool
}

func (b *remoteEffectSelection) offer(position render.V3, candidate remoteEffectCandidate, radius float32) {
	if !presentationInRange(b.eye, position, remoteEffectRange) ||
		!b.frustum.SphereVisible(position, radius) || !render.ClipSphereVisible(b.clip, position, radius) {
		return
	}
	delta := position.Sub(b.eye)
	candidate.distance = delta.Dot(delta)
	b.candidates = append(b.candidates, candidate)
}

func (b *remoteEffectSelection) selectNearest() {
	slices.SortStableFunc(b.candidates, func(a, c remoteEffectCandidate) int {
		return cmp.Compare(a.distance, c.distance)
	})
	count := 0
	for _, candidate := range b.candidates {
		if candidate.effect != nil {
			if b.effects[candidate.effect] {
				continue
			}
			b.effects[candidate.effect] = true
		} else if candidate.projectile >= 0 {
			b.projectiles[candidate.projectile] = true
		} else {
			candidate.weapon.Show()
		}
		count++
		if count == remoteEffectLimit {
			break
		}
	}
	clear(b.candidates)
	b.candidates = b.candidates[:0]
}

func (a *App) beginRemoteEffects() {
	v, s := a.wv, a.scene3d
	b := &v.remoteEffects
	b.active, b.collecting = true, true
	b.eye, _ = v.renderCamera()
	b.frustum = render.ViewFrustum(s.View, s.VisibilityProjection())
	b.clip = s.ClipPlane
	if b.effects == nil {
		b.effects = make(map[*scene.Effect]bool)
	} else {
		clear(b.effects)
	}
	b.projectiles = slices.Grow(b.projectiles[:0], len(v.physicalProjectiles))[:len(v.physicalProjectiles)]
	clear(b.projectiles)

	a.queueRunEffects()
	a.queueCastEffects()
	a.queueResolvedEffects()

	for i := range v.physicalProjectiles {
		p := &v.physicalProjectiles[i]
		if a.personalEffect(p.result.Source) || (!p.released && p.weapon != 13) {
			continue
		}
		at := p.pos
		if !p.released && p.cue.actor != nil {
			at = render.V3{p.cue.actor.World[12], p.cue.actor.World[13], p.cue.actor.World[14]}
		}
		b.offer(at, remoteEffectCandidate{projectile: i}, 1)
	}

	weaponsEnabled := a.clientSettings().OtherEnchantEffects
	for id, r := range v.actors {
		if id == a.state.SelfID || r.character == nil {
			continue
		}
		c := r.character
		at := render.V3{c.World[12], c.World[13], c.World[14]}
		c.LimitWeaponVisuals(func(visual scene.WeaponVisual) {
			if weaponsEnabled && !a.beyondDetail(at) {
				b.offer(at, remoteEffectCandidate{projectile: -1, weapon: visual}, 2)
			}
		})
	}
	b.selectNearest()
	b.collecting = false
}

func (a *App) personalEffect(source uint32) bool {
	return source != 0 && a.state != nil && source == a.state.SelfID
}

func (a *App) queueWorldEffect(source uint32, instance *scene.Effect) {
	if instance == nil || !a.skillEffectsShown(source) {
		return
	}
	v := a.wv
	b := &v.remoteEffects
	own := a.personalEffect(source)
	instance.Grounded = own
	if !own && a.beyondDetail(instance.Position()) {
		return
	}
	if b.collecting {
		if !own && instance.HasLiveParticles() {
			b.offer(instance.Position(), remoteEffectCandidate{effect: instance, projectile: -1}, 8)
		}
		return
	}
	if !b.active || own || b.effects[instance] {
		v.visibleEffects = append(v.visibleEffects, instance)
	}
}

func (a *App) projectileEffectVisible(index int, source uint32) bool {
	b := &a.wv.remoteEffects
	return !b.active || a.personalEffect(source) || b.projectiles[index]
}
