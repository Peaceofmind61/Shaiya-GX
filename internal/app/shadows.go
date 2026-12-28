package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"log"
)

// Own Shadows: the local character always casts the projected silhouette.
// Other actors are handled by drawOtherShadows (blob_shadows.go).
func (a *App) selfShadowActor() *scene.Character {
	if !a.clientSettings().Shadows || a.state.Self.Concealed || a.sunShadowsActive() {
		return nil
	}
	v := a.wv
	if v == nil || v.self == nil || v.world == nil || !v.world.HasShadowReceivers() {
		return nil
	}
	c := v.self
	position := render.V3{c.World[12], c.World[13], c.World[14]}
	// Skip a detached camera beyond the local shadow range.
	if c.Hidden || c.CorpseFade >= 1 || position.Sub(v.eye).Len() > 50 {
		return nil
	}
	return c
}

func (a *App) drawSelfShadow() {
	c := a.selfShadowActor()
	if c == nil {
		a.drawSelfPetShadow()
		return
	}
	v, s := a.wv, a.scene3d
	var wings *scene.Character
	if actor := a.selfShadowWings(); actor != nil {
		wings = actor.Character
	}
	if s.ClipPlane != [4]float32{} {
		if !v.reflectedShadowAttempted {
			v.reflectedShadowAttempted = true
			var err error
			v.reflectedShadow, err = s.NewShadowMap()
			if err != nil {
				log.Printf("reflected actor shadow: %v", err)
			}
		}
		if v.reflectedShadow != nil {
			c.DrawShadowWith(v.reflectedShadow, a.skinner, s, v.world, wings)
		}
	} else if shadow := a.shadowMap(); shadow != nil {
		c.DrawShadowWith(shadow, a.skinner, s, v.world, wings)
	}
	a.drawSelfPetShadow()
}

// Wings and pets cast shadows for the local player only: doing it for a crowd
// would cost a second pass per wearer.

// selfShadowWings poses the own wings on the current body, or returns nil when
// they are not shown.
func (a *App) selfShadowWings() *scene.CreatureActor {
	v := a.wv
	if v.self == nil || v.self.Hidden || a.state.Self.Concealed || a.state.Self.Dead || !a.clientSettings().Wings {
		return nil
	}
	item := a.selfWingItem()
	if item[0] != proto.WingType || v.selfWings.item != item || v.selfWings.actor == nil || a.transformed(a.state.SelfID) {
		return nil
	}
	ap := v.selfAppearance
	world, ok := scene.WingMatrix(v.self, ap.Race, ap.Job, ap.Gender)
	if !ok {
		return nil
	}
	v.selfWings.actor.SetTransform(world)
	return v.selfWings.actor
}

func (a *App) selfShadowPet() *scene.CreatureActor {
	v := a.wv
	if !v.selfPet.visible || v.selfPet.actor == nil || a.state.Self.Concealed {
		return nil
	}
	return v.selfPet.actor
}

// drawSelfPetShadow casts the own pet's silhouette in the main pass.
func (a *App) drawSelfPetShadow() {
	v, s := a.wv, a.scene3d
	if v == nil || v.world == nil || !a.clientSettings().Shadows || a.sunShadowsActive() || s.ClipPlane != ([4]float32{}) || !v.world.HasShadowReceivers() {
		return
	}
	pet := a.selfShadowPet()
	if pet == nil {
		return
	}
	if v.petShadow == nil && !v.petShadowFailed {
		var err error
		if v.petShadow, err = s.NewShadowMap(); err != nil {
			v.petShadowFailed = true
			log.Printf("pet shadow: %v", err)
		}
	}
	if v.petShadow != nil {
		pet.Character.DrawShadow(v.petShadow, a.skinner, s, v.world)
	}
}
