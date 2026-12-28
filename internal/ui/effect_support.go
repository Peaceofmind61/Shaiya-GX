package ui

// EffectSupport lists the GX Effects a renderer draws. The OpenGL 3.3
// renderer fills it in as each effect is ported; the others stay off and
// greyed out in the Effects page.
type EffectSupport struct {
	DynamicShadows, AmbientOcclusion, RichTerrain bool
	BetterWeather, VolumetricFog                  bool
}

// Limit returns s with every effect this renderer lacks switched off.
func (e EffectSupport) Limit(s ClientSettings) ClientSettings {
	s.DynamicShadows = s.DynamicShadows && e.DynamicShadows
	s.AmbientOcclusion = s.AmbientOcclusion && e.AmbientOcclusion
	s.RichTerrain = s.RichTerrain && e.RichTerrain
	s.BetterWeather = s.BetterWeather && e.BetterWeather
	s.VolumetricFog = s.VolumetricFog && e.VolumetricFog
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
	case &s.AmbientOcclusion:
		return !e.AmbientOcclusion
	case &s.RichTerrain:
		return !e.RichTerrain
	case &s.BetterWeather:
		return !e.BetterWeather
	}
	return false
}
