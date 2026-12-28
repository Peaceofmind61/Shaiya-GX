package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"

// dayUniforms are Better Skies' loose uniforms in an OpenGL program: the
// light on the scenery and the painted sky's colours.
type dayUniforms struct{ light, lift, palette int32 }

func dayLocations(p uint32) dayUniforms {
	u := func(n string) int32 { return gl.GetUniformLocation(p, gl.Str(n+"\x00")) }
	return dayUniforms{light: u("dayLight"), lift: u("dayLift"), palette: u("skyPalette")}
}

// set uploads the time of day; the program must be in use.
func (d dayUniforms) set(s *Scene3D) {
	if d.light >= 0 {
		gl.Uniform4fv(d.light, 1, &s.DayLight[0])
	}
	if d.lift >= 0 {
		gl.Uniform4fv(d.lift, 1, &s.DayLift[0])
	}
}

func b2i(v bool) int32 {
	if v {
		return 1
	}
	return 0
}
