package ui

// EffectSupport lists the GX Effects a renderer draws. The OpenGL 3.3
// renderer fills it in as each effect is ported; the others stay off and
// greyed out in the Effects page.
type EffectSupport struct {
	DynamicShadows, RealisticWater, WaterRefraction, AmbientOcclusion, RichTerrain bool
	Wind, BetterWeather, BetterSkies, BetterIllumination, VolumetricFog            bool
	DungeonEnvironments                                                            bool
}

// Limit returns s with every effect this renderer lacks switched off.
func (e EffectSupport) Limit(s ClientSettings) ClientSettings {
	s.DynamicShadows = s.DynamicShadows && e.DynamicShadows
	s.RealisticWater = s.RealisticWater && e.RealisticWater
	s.WaterRefraction = s.WaterRefraction && e.WaterRefraction
	s.AmbientOcclusion = s.AmbientOcclusion && e.AmbientOcclusion
	s.RichTerrain = s.RichTerrain && e.RichTerrain
	s.Wind = s.Wind && e.Wind
	s.BetterWeather = s.BetterWeather && e.BetterWeather
	s.BetterSkies = s.BetterSkies && e.BetterSkies
	s.BetterIllumination = s.BetterIllumination && e.BetterIllumination
	s.VolumetricFog = s.VolumetricFog && e.VolumetricFog
	s.DungeonEnvironments = s.DungeonEnvironments && e.DungeonEnvironments
	return s
}

// unavailable reports whether the checkbox for v is an effect the running
// renderer cannot draw.
func (m *GameMenu) unavailable(v *bool) bool {
	if !m.Compatibility || v == nil {
		return false
	}
	s, e := &m.Settings, m.Supported
	switch v {
	case &s.DynamicShadows:
		return !e.DynamicShadows
	case &s.RealisticWater:
		return !e.RealisticWater
	case &s.AmbientOcclusion:
		return !e.AmbientOcclusion
	case &s.RichTerrain:
		return !e.RichTerrain
	case &s.Wind:
		return !e.Wind
	case &s.BetterWeather:
		return !e.BetterWeather
	case &s.BetterSkies:
		return !e.BetterSkies
	case &s.BetterIllumination:
		return !e.BetterIllumination
	case &s.VolumetricFog:
		return !e.VolumetricFog
	case &s.DungeonEnvironments:
		return !e.DungeonEnvironments
	}
	return false
}
