package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// Dungeon Environments: dungeons have no day, so they are always dim and cool,
// and their map effects and the enchantments light them as they do at night.
var (
	dungeonLight = [4]float32{.54, .56, .66, 1} // scenery multiplier
	dungeonLift  = [4]float32{.016, .018, .032, 0}
)

// Lamps stay softer than the old dungeon flood, and reach only a little
// past the night sky so a torch pool fades instead of filling the hall.
const dungeonLamps, dungeonReach = 1.0, 1.1

// darkenDungeon dims the frame's scenery and returns its darkened fog.
func (a *App) darkenDungeon(fog render.V3) render.V3 {
	s := a.scene3d
	s.DayLight, s.DayLift, s.NightGlow = dungeonLight, dungeonLift, dungeonLamps
	return render.V3{fog[0] * .50, fog[1] * .50, fog[2] * .60}
}

// addTorchLight keeps the way ahead readable: a soft warm light over the
// player.
func (a *App) addTorchLight() {
	if a.wv.self == nil {
		return
	}
	at := a.wv.visualPosition()
	a.scene3d.AddNightLight(vulkan.NightLight{Pos: at.Add(render.V3{0, 2.6, 0}), Radius: 11, Color: [3]float32{.42, .34, .24}})
}
