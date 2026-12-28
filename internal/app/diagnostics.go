package app

import "github.com/Spelunkern/Shaiya-GX/internal/game"

// DiagnosticState contains presentation context without player or account data.
type DiagnosticState struct {
	Screen                                                              string
	Phase                                                               string
	Map                                                                 uint16
	Loading                                                             bool
	Shadows, DynamicShadows, Water, RealisticWater, WaterRefraction     bool
	SkillEffects, MapEffects, BetterSkies, BetterWeather                bool
	BetterIllumination, DungeonEnvironments, VolumetricFog, RichTerrain bool
	AmbientOcclusion, AntiAliasing, VSync                               bool
	Details, VisualDistance                                             int
}

// Diagnostics reports stable state suitable for logging when it changes.
func (a *App) Diagnostics() DiagnosticState {
	screens := [...]string{"login", "servers", "characters", "world"}
	d := DiagnosticState{Screen: "unknown", Phase: "none"}
	if int(a.screen) >= 0 && int(a.screen) < len(screens) {
		d.Screen = screens[a.screen]
	}
	if a.state != nil {
		if a.state.Phase >= game.PhaseConnecting && a.state.Phase <= game.PhaseInWorld {
			d.Phase = a.state.Phase.String()
		} else {
			d.Phase = "unknown"
		}
		d.Map = a.state.MapID
	}
	d.Loading = a.loading.active
	s := a.clientSettings()
	d.Shadows, d.DynamicShadows, d.Water = s.Shadows, s.DynamicShadows, s.Water
	d.RealisticWater, d.WaterRefraction = s.RealisticWater, s.WaterRefraction
	d.SkillEffects, d.MapEffects = s.SkillEffects, s.MapEffects
	d.BetterSkies, d.BetterWeather = s.BetterSkies, s.BetterWeather
	d.BetterIllumination, d.DungeonEnvironments = s.BetterIllumination, s.DungeonEnvironments
	d.VolumetricFog, d.RichTerrain = s.VolumetricFog, s.RichTerrain
	d.AmbientOcclusion, d.AntiAliasing, d.VSync = s.AmbientOcclusion, s.AntiAliasing, s.VSync
	d.Details, d.VisualDistance = s.Details, s.VisualDistance
	return d
}
