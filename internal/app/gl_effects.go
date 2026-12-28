package app

import "github.com/Spelunkern/Shaiya-GX/internal/ui"

// glEffects are the GX Effects the OpenGL 3.3 renderer draws; the rest stay
// off and greyed out there.
var glEffects = ui.EffectSupport{
	Wind: true, BetterWeather: true, VolumetricFog: true, AmbientOcclusion: true, BetterIllumination: true, BetterSkies: true, RichTerrain: true, DynamicShadows: true, RealisticWater: true, WaterRefraction: true, DungeonEnvironments: true,
}
