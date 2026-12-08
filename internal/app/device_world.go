package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

func (a *App) buildWorldCharacter(appearance scene.Appearance, clip string) (*scene.Character, error) {
	return scene.BuildCharacter(a.assets, appearance, clip)
}

func (a *App) buildWorldMonster(id uint16) (*scene.CreatureActor, error) {
	return a.assets.BuildMonster(id)
}

func (a *App) buildWorldNPC(def sdata.NPC) (*scene.CreatureActor, error) {
	return a.assets.BuildNPC(def)
}

func (a *App) buildWorldVehicle(race, shape uint8) (*scene.Vehicle, error) {
	return a.assets.BuildVehicle(race, shape)
}

func (v *worldView) renderCamera() (render.V3, render.V3) {
	if v.cameraReady {
		return v.cameraEye, v.cameraTarget
	}
	return v.eye, v.target()
}

func (v *worldView) renderDistance(visualDistance int) (scale, far float32) {
	scale = [...]float32{.5, .75, 1}[visualDistance]
	far = max(200, max(400, v.world.FogEnd)*scale)
	if v.world.WLD != nil && v.world.WLD.Dungeon {
		far = max(far, v.world.WLD.FogEnd*scale)
	}
	return scale, far
}

func (a *App) updateWorldEffects() {
	a.updateRunEffects()
	a.updateCastEffects()
	a.updateTravelEffect(float32(a.frameDT))
	a.updateDuelLight(float32(a.frameDT))
	a.updateResolvedEffects()
	if a.wv.effect != nil {
		a.wv.effect.Update(float32(a.frameDT))
	}
}
