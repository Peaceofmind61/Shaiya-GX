package app

// The OpenGL 3.3 compatibility renderer: everything the application does
// differently from Vulkan lives here, including the GX Effects it supports.

import (
	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"math"
)

type glState struct {
	frameTarget             *render.WaterTarget
	frameWidth, frameHeight int
	sceneGlow               *render.SceneGlow
	msaaTarget              *render.MSAATarget
	scaledTarget            *render.ScaledTarget
	glowFailed              bool
	msaaFailed              bool
	scaledFailed            bool
}

func (a *App) openGL() error {
	var err error
	if a.scene3d, err = render.NewScene3D(); err != nil {
		return err
	}
	if a.skinner, err = render.NewSkinner(); err != nil {
		return err
	}
	if a.sprites, err = render.NewSprites(8192); err != nil {
		return err
	}
	a.deviceAPI = "OpenGL 3.3"
	if name, _ := render.GPUName(); name != "" {
		a.performance.adapter = systemInfoItem{vendorIcon(name), name}
	}
	return nil
}

// drawGL renders the frame into an offscreen target so brightness applies to
// the finished image.
func (a *App) drawGL(w, h int) {
	g := &a.gl
	if g.frameWidth != w || g.frameHeight != h {
		if g.frameTarget != nil {
			g.frameTarget.Delete()
		}
		// Keep the direct-render fallback at this size if allocation fails.
		g.frameWidth, g.frameHeight = w, h
		var err error
		if g.frameTarget, err = render.NewWaterTarget(w, h); err != nil {
			clientlog.Warnf("frame target: %v", err)
		}
	}
	if g.frameTarget == nil {
		a.drawFrame(w, h)
		return
	}
	previousDepth := a.scene3d.ReverseDepth
	a.scene3d.SetReverseDepth(true)
	defer a.scene3d.SetReverseDepth(previousDepth)
	if !a.cfg.ParityCapture {
		if a.performance.meter == nil {
			a.performance.meter = render.NewFrameMeter()
		}
		a.performance.meter.Begin()
		defer a.performance.meter.End()
	}
	mapView := a.screen == screenWorld || a.screen == screenCharacters && !a.creating
	a.scene3d.RichTerrain = a.clientSettings().RichTerrain && mapView
	a.scene3d.WaterLighting = render.M4{}
	a.scene3d.RealisticWater = false // set again by the views that are maps
	g.frameTarget.Capture(render.V3{}, func() { a.drawFrame(w, h) })
	g.frameTarget.PresentBrightness(a.clientSettings().Brightness)
}

// beginGLScene redirects the 3D pass into the scaled and multisampled targets.
// resolve ends the 3D pass before any 2D drawing; done restores frame state.
func (a *App) beginGLScene(w, h int) (sw, sh int, resolve, done func()) {
	restoreAlpha := render.KeepSceneAlphaOpaque()
	sw, sh = w, h
	scaled := a.beginSceneScale(w, h)
	if scaled != nil {
		sw, sh = scaledSize(w, h, a.clientSettings().Details)
	}
	msaa := a.beginSceneAntialias(sw, sh)
	resolve = func() {
		if msaa != nil {
			msaa.Resolve()
		}
		if scaled != nil {
			scaled.Resolve()
		}
	}
	return sw, sh, resolve, restoreAlpha
}

// beginSceneAntialias returns the target to resolve, or nil.
func (a *App) beginSceneAntialias(w, h int) *render.MSAATarget {
	g := &a.gl
	if !a.clientSettings().AntiAliasing || g.frameTarget == nil || g.msaaFailed {
		g.msaaTarget.Delete()
		g.msaaTarget = nil
		return nil
	}
	samples := sceneSampleCount(a.aaSamples)
	if samples < 2 {
		return nil
	}
	if !g.msaaTarget.Matches(w, h, samples) {
		g.msaaTarget.Delete()
		var err error
		if g.msaaTarget, err = render.NewMSAATarget(w, h, samples); err != nil {
			clientlog.Warnf("antialias: %v", err)
			g.msaaFailed = true
			return nil
		}
	}
	g.msaaTarget.Begin()
	return g.msaaTarget
}

// beginSceneScale redirects the 3D scene into a reduced-resolution target
// when Details asks for one; nil keeps drawing at full resolution.
func (a *App) beginSceneScale(w, h int) *render.ScaledTarget {
	g := &a.gl
	sw, sh := scaledSize(w, h, a.clientSettings().Details)
	if g.frameTarget == nil || g.scaledFailed || sw == w && sh == h {
		g.scaledTarget.Delete()
		g.scaledTarget = nil
		return nil
	}
	if !g.scaledTarget.Matches(sw, sh) {
		g.scaledTarget.Delete()
		var err error
		if g.scaledTarget, err = render.NewScaledTarget(sw, sh); err != nil {
			clientlog.Warnf("render scale: %v", err)
			g.scaledFailed, g.scaledTarget = true, nil
			return nil
		}
	}
	g.scaledTarget.Begin()
	return g.scaledTarget
}

// applyGLEffects runs the screen-space GX Effects over the resolved scene.
func (a *App) applyGLEffects() {
	if a.gl.frameTarget == nil {
		return
	}
	settings := a.clientSettings()
	mapView := a.screen == screenWorld || a.screen == screenCharacters && !a.creating
	if settings.AmbientOcclusion && glEffects.AmbientOcclusion && mapView {
		fov := float32(math.Pi / 4)
		if a.screen == screenWorld {
			fov = nativeWorldFOV
		}
		a.scene3d.Post.SetOcclusion(.1, fov)
	}
	a.scene3d.Post.Apply(a.gl.frameTarget)
}

func (a *App) applySceneGlow() {
	g := &a.gl
	if !a.scene3d.ReverseDepth || g.glowFailed {
		return
	}
	if g.sceneGlow == nil {
		var err error
		if g.sceneGlow, err = render.NewSceneGlow(); err != nil {
			clientlog.Warnf("default scene glow: %v", err)
			g.glowFailed = true
			return
		}
	}
	g.sceneGlow.Level = a.clientSettings().Glow
	if err := g.sceneGlow.Apply(); err != nil {
		clientlog.Warnf("default scene glow: %v", err)
		g.glowFailed = true
	}
}

func (a *App) closeGL() {
	a.performance.meter.Delete()
	g := &a.gl
	if g.frameTarget != nil {
		g.frameTarget.Delete()
	}
	if g.sceneGlow != nil {
		g.sceneGlow.Delete()
	}
	g.msaaTarget.Delete()
	g.scaledTarget.Delete()
	a.scene3d.Post.Delete()
}
