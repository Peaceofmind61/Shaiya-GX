package app

import (
	"log"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// Creation preview uses Login.wld and the actor from 0x464110/0x464e70.
// Body-bound framing is a delivery adaptation pending original comparison.
func (a *App) drawCreation(width, height int) {
	w, loaded := a.worlds["creation"]
	if !loaded {
		var err error
		w, err = scene.LoadDungeon(a.assets, "world/Login.wld")
		if err != nil {
			log.Printf("creation world: %v", err)
		}
		a.worlds["creation"] = w
	}
	if w == nil {
		return
	}
	actor, ap := a.creationActorWith(func(ap scene.Appearance) (*scene.Character, error) {
		return scene.BuildCharacter(a.assets, ap, "000_normal")
	})
	aspect := projectionAspect(width, height)
	centerY, distance := actor.PortraitFrame(aspect, math.Pi/4, ap.HeightScale())
	eye, target := a.creationCamera(centerY, distance)
	s := a.scene3d
	s.SetCameraView(eye, target, render.V3{0, 1, 0})
	s.Proj = render.PerspectiveFovLH(math.Pi/4, aspect, 0.1, 400)
	s.SkyProj = render.PerspectiveFovLH(math.Pi/4, aspect, 10, 100000)
	s.FogColor, s.FogStart, s.FogEnd = w.FogColor, w.FogStart, w.FogEnd
	s.LightDir = render.V3{-0.513, -1, 0.858}
	s.Begin()
	w.Update(float32(a.frameDT))
	if w.Sky != nil {
		w.Sky.Draw(s, eye)
	}
	w.DrawOpaque(s)
	s.HoldEffects() // until the grass is down
	if actor != nil {
		a.advanceCreationActor(actor, ap)
		actor.Draw(a.skinner, s)
		a.drawMenuShadow(actor, w)
	}
	w.DrawWater(s)
	w.DrawTranslucentVANI(s)
	s.ReplayEffects(true)
	w.DrawMenuMapEffects(s)
	s.End()
}

var creationPosition = render.V3{68, 2.131, 66}

func (a *App) creationActorWith(build func(scene.Appearance) (*scene.Character, error)) (*scene.Character, scene.Appearance) {
	d := a.create.Draft
	ap := scene.Appearance{Race: d.Race, Gender: d.Gender, Job: d.Class, Hair: d.Hair, Face: d.Face, Height: d.Height, Helmet: -1}
	if a.createActor == nil || ap != a.createAppearance {
		a.createAppearance = ap
		var err error
		a.createActor, err = build(ap)
		if err != nil {
			log.Printf("creation actor: %v", err)
		}
	}
	return a.createActor, ap
}

func (a *App) creationCamera(centerY, distance float32) (render.V3, render.V3) {
	nav := &a.create.Navigation
	if !a.create.Busy {
		nav.Advance(a.frameDT, .2)
	}
	eye, target := render.V3{0, centerY + .3, max(3, distance)}, render.V3{0, centerY, 0}
	if nav.Face {
		draft := a.create.Draft
		y := float32(1.5) + creationFaceHeight(draft.Race, draft.Height)
		eye, target = render.V3{0, y, 1}, render.V3{0, y, 0}
	}
	return creationPosition.Add(rotatePreview(eye, nav.Angle)), creationPosition.Add(target)
}

func (a *App) advanceCreationActor(actor *scene.Character, ap scene.Appearance) render.M4 {
	matrix := render.Basis(creationPosition, render.V3{0, 0, -1}, render.V3{0, 1, 0})
	actor.World = ap.ScaleMatrix().Mul(matrix)
	actor.Update(float32(a.frameDT))
	return matrix
}
