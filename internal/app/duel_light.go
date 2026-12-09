package app

import (
	"log"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// startDuelLight raises the column of light at the duel centre when the
// countdown begins (0x422a00 -> 0x422870 with Duel.EFT).
func (a *App) startDuelLight() {
	v := a.wv
	if v == nil || a.assets == nil || a.state == nil {
		return
	}
	v.duelEffect = nil
	x, err := scene.LoadEffect(a.assets, "Effect/Duel.EFT", 0)
	if err != nil {
		log.Printf("duel light: %v", err)
		return
	}
	d := a.state.Duel
	y := float32(0)
	if v.world != nil {
		y = v.world.Height(d.CenterX, d.CenterZ)
	}
	m := render.Identity()
	m[12], m[13], m[14] = d.CenterX, y, d.CenterZ
	x.SetTransform(m)
	v.duelEffect = x
}

// updateDuelLight keeps the light for the countdown and the fight only.
func (a *App) updateDuelLight(dt float32) {
	a.tickDuelNotices()
	v := a.wv
	if v == nil || v.duelEffect == nil {
		return
	}
	if a.state == nil || a.state.Duel.Phase != game.DuelCounting && a.state.Duel.Phase != game.DuelFighting || v.duelEffect.Done() {
		v.duelEffect = nil
		return
	}
	v.duelEffect.Update(dt)
}

// duelMusic replaces the map music with bgm_vs during the countdown and the
// fight (0x421b30 plays bgm_vs.wav while the duel runs).
func (a *App) duelMusic() string {
	if a.state == nil || a.state.Duel.Phase != game.DuelCounting && a.state.Duel.Phase != game.DuelFighting {
		return ""
	}
	return a.audioPath("bgm_vs.ogg", true)
}
