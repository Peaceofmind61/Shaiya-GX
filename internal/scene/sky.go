package scene

import (
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/mapgeometry"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// SkyVisible checks the portion of the sky ray within the rendered world.
func (w *World) SkyVisible(eye, target render.V3, distance float32) bool {
	ray := target.Sub(eye)
	if length := ray.Len(); length > distance {
		target = eye.Add(ray.Scale(distance / length))
	}
	return w.physics == nil || w.physics.SegmentVisible(mapgeometry.Position(eye), mapgeometry.Position(target))
}

// Sky is the field sky (0x54c8a0 / 0x54c9b0 / 0x54dd00): the data/sky/sky.3do
// dome with the map's gradient texture and two cloud planes.
//
// Clouds: quads of half size 10000 at +1000 and +1100 (0x70baa8..0x70babc),
// UV 0..4 (0x70bac0/0x70bac4), vertex colour 0x50ffffff, scrolling 0.01 and
// 0.005 UV/s (0x70ba98/0x70ba9c). NO VERIFICADO: pass order and states.
type Sky struct {
	Dome     *render.Mesh
	DomeTex  *render.Texture
	Overcast *render.Texture
	Clouds   [2]*render.Texture

	cloudUV SkyCloudScroll
	quad    *render.Mesh
}

// visitTextures keeps sky ownership consistent across field trimming and
// shared world release.
func (s *Sky) visitTextures(visit func(*render.Texture)) {
	if s == nil {
		return
	}
	visit(s.DomeTex)
	visit(s.Overcast)
	for _, layer := range s.Clouds {
		visit(layer)
	}
}

func LoadSky(a *Assets, w *world.WLD) *Sky {
	s := &Sky{}
	if b, err := a.Arc.ReadFile("Sky/sky.3DO"); err == nil {
		if o, err := world.Parse3DO(b); err == nil {
			v := make([]render.Vertex, len(o.Vertices))
			for i, x := range o.Vertices {
				v[i] = render.Vertex{Pos: render.V3(x.Pos), Normal: render.V3(x.Normal), UV: x.UV}
			}
			idx := make([]uint32, 0, len(o.Faces)*3)
			for _, f := range o.Faces {
				idx = append(idx, uint32(f[0]), uint32(f[1]), uint32(f[2]))
			}
			s.Dome = a.newMesh(v, idx)
		}
	}
	tex := func(name string) *render.Texture {
		name = strings.TrimSpace(name)
		if name == "" {
			return nil
		}
		original := "Sky/" + name
		png := strings.TrimSuffix(original, path.Ext(original)) + ".png"
		if _, ok := a.Arc.Lookup(png); ok {
			original = png
		}
		return a.Texture(original)
	}
	s.DomeTex = tex(w.Sky)
	s.Overcast = tex("sky_001.bmp")
	s.Clouds[0], s.Clouds[1] = tex(w.CloudA), tex(w.CloudB)
	for _, c := range s.Clouds {
		if c != nil {
			c.SetWrap(true)
		}
	}
	vertices, indices := SkyCloudQuad(0)
	s.quad = a.newMesh(vertices[:], indices[:])
	return s
}

// SkyCloudQuad is the shared wrapped cloud plane, with UV scrolling baked
// into the four vertices for renderers without a per-material UV transform.
func SkyCloudQuad(offset float32) ([4]render.Vertex, [6]uint32) {
	const half, uv = 10000, 4
	return [4]render.Vertex{
		{Pos: render.V3{-half, 0, -half}, UV: [2]float32{offset, offset}},
		{Pos: render.V3{half, 0, -half}, UV: [2]float32{uv + offset, offset}},
		{Pos: render.V3{half, 0, half}, UV: [2]float32{uv + offset, uv + offset}},
		{Pos: render.V3{-half, 0, half}, UV: [2]float32{offset, uv + offset}},
	}, [6]uint32{0, 1, 2, 0, 2, 3}
}

// SkyCloudScroll tracks each layer's authored UV phase.
type SkyCloudScroll [2]float32

func (s *SkyCloudScroll) Advance(dt float32) {
	for i, speed := range [2]float32{.01, .005} {
		s[i] += speed * dt
		if s[i] > 4 {
			s[i] -= 4
		}
	}
}

func SkyCloudHeight(layer int) float32 { return 1000 + float32(layer)*100 }

func SkyCloudOpacity(overcast float32) float32 { return 0x50/255.0 + .14*overcast }

func (s *Sky) Update(dt float32) { s.cloudUV.Advance(dt) }

// Draw renders behind everything, centred on the eye, with its own
// (10, 100000) projection like the original sky pass.
func (s *Sky) Draw(r *render.Scene3D, eye render.V3) {
	s.DrawWeather(r, eye, 0)
}

// DrawPainted replaces the map's dome and cloud planes with a painted sky.
func (s *Sky) DrawPainted(r *render.Scene3D, eye render.V3, palette render.M4) {
	if s == nil || s.Dome == nil || s.DomeTex == nil {
		return
	}
	r.BeginSky()
	dome := render.Identity()
	dome[12], dome[13], dome[14] = eye[0], eye[1], eye[2]
	r.DrawPaintedSky(s.Dome, s.DomeTex, dome, palette)
	r.EndSky()
}

// DrawWeather crossfades the field dome into PS107's storm dome (0x539dd8)
// and keeps the map's scrolling cloud layers visible.
func (s *Sky) DrawWeather(r *render.Scene3D, eye render.V3, overcast float32) {
	if s == nil {
		return
	}
	r.BeginSky()
	dome := render.Identity()
	dome[12], dome[13], dome[14] = eye[0], eye[1], eye[2]
	if s.Dome != nil && s.DomeTex != nil {
		r.DrawUnlit(s.Dome, s.DomeTex, dome, 1, [2]float32{})
	}
	if s.Dome != nil && s.Overcast != nil && overcast > 0 {
		r.DrawUnlit(s.Dome, s.Overcast, dome, overcast, [2]float32{})
	}
	cloudOpacity := SkyCloudOpacity(overcast)
	for i := range s.Clouds {
		if s.Clouds[i] == nil {
			continue
		}
		cloud := dome
		cloud[13] += SkyCloudHeight(i)
		r.DrawUnlit(s.quad, s.Clouds[i], cloud, cloudOpacity, [2]float32{s.cloudUV[i], s.cloudUV[i]})
	}
	r.EndSky()
}
