package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// wingActor is the wings of one character. They follow the owner's skeleton
// bone, so there is no movement state of their own.
type wingActor struct {
	item    [2]uint8
	actor   *scene.CreatureActor
	checked bool
}

func (a *App) selfWingItem() [2]uint8 {
	return a.selfCosmetic(a.ownWingItem(), func(s *proto.UserShape) [2]uint8 { return s.Wings })
}

func (a *App) ownWingItem() [2]uint8 {
	if a.state.InventoryReady {
		it := a.state.Inventory[[2]uint8{0, proto.WingSlot}]
		return [2]uint8{it.Type, it.TypeID}
	}
	if slot, ok := a.selfSlot(); ok {
		return slot.Wings
	}
	return [2]uint8{}
}

func (a *App) resolveWings(w *wingActor) *scene.CreatureActor {
	if w.item[0] == proto.WingType && !w.checked {
		w.checked = true
		if model, ok := a.itemModel(w.item[0], w.item[1]); ok {
			w.actor = a.assets.BuildWing(model)
		}
	}
	return w.actor
}

// queueWings poses the wings on the owner's current skeleton pose and queues
// them with the crowd. hidden covers states where the owner is not shown
// normally (dead, transformed). Ladders keep them on.
func (a *App) queueWings(w *wingActor, item [2]uint8, owner *scene.Character, ap scene.Appearance, hidden, concealed, own bool, frustum render.Frustum) {
	if w.item != item {
		*w = wingActor{item: item}
	}
	if item[0] != proto.WingType || hidden || owner == nil || own && !a.clientSettings().Wings || !own && !a.clientSettings().OtherWings {
		return
	}
	actor := a.resolveWings(w)
	if actor == nil {
		return
	}
	s := a.scene3d
	if s.Shadow || s.ClipPlane != ([4]float32{}) {
		return
	}
	at := render.V3{owner.World[12], owner.World[13], owner.World[14]}
	if !own && a.beyondDetail(at) || !companionVisible(frustum, at, wingCullRadius) {
		return
	}
	world, ok := scene.WingMatrix(owner, ap.Race, ap.Job, ap.Gender)
	if !ok {
		return
	}
	actor.SetTransform(world)
	actor.Update(float32(a.frameDT))
	actor.SyncLoop(a.clock)
	a.queueCompanion(actor, concealed, own)
}

// drawRosterWings draws the selected character's wings on the selection scene.
func (a *App) drawRosterWings(owner *scene.Character) {
	if a.chars.Selected < 0 || a.chars.Selected >= len(a.chars.Chars) || a.chars.Chars[a.chars.Selected] == nil {
		return
	}
	ch := a.chars.Chars[a.chars.Selected]
	if a.rosterWings.item != ch.Wings {
		a.rosterWings = wingActor{item: ch.Wings}
	}
	if ch.Wings[0] != proto.WingType || !a.clientSettings().Wings {
		return
	}
	wings := a.resolveWings(&a.rosterWings)
	if wings == nil {
		return
	}
	ap := a.appearance(ch)
	m, ok := scene.WingMatrix(owner, ap.Race, ap.Job, ap.Gender)
	if !ok {
		return
	}
	wings.SetTransform(m)
	wings.Update(float32(a.frameDT))
	s := a.scene3d
	if wings.Visible(render.ViewFrustum(s.View, s.VisibilityProjection()), s.ClipPlane) {
		a.prepareCompanionEffects(wings, true)
		wings.Draw(a.skinner, s)
		wings.DrawEffects(s)
	}
}
