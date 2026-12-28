package scene

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/effect"
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
)

// auraGlow dims an aura light next to lamps and weapon glows.
const auraGlow = .45

// BuildAura starts the effect Item/Auras.ini gives to an aura item's Model, or
// returns nil when there is none.
func (s *Assets) BuildAura(id uint8) *Effect {
	if !s.aurasLoaded {
		s.aurasLoaded = true
		if raw, err := s.Arc.ReadFile("Item/Auras.ini"); err == nil {
			if s.auras, err = sdata.ParseAuras(raw); err != nil {
				s.Missing[err.Error()] = true
			}
		}
	}
	name := s.auras[id]
	if name == "" {
		return nil
	}
	aura, err := s.loadAura("Effect/" + name)
	if err != nil {
		s.Missing[err.Error()] = true
		return nil
	}
	return aura
}

// loadAura also accepts the EF3 layout the auras ship in: the classic records
// with two extra values per emitter, which playback does not use. Other effects
// keep the stricter LoadEffect.
func (s *Assets) loadAura(file string) (*Effect, error) {
	raw, err := s.Arc.ReadFile(file)
	if err != nil {
		return nil, err
	}
	library, err := effect.ParseEFT(raw)
	if err != nil {
		return nil, err
	}
	if library.Format == "EF3" {
		library.Format = "EFT"
	}
	return loadEffectLibrary(s, file, 0, library)
}
