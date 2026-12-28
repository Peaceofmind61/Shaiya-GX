package app

import (
	"fmt"
	"math"
	"regexp"
	"runtime"
	"strings"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// System icons are the brand logos in data/interface/icon/system/, drawn at text height.
const systemIconSize = 13

const (
	iconNone = iota - 1
	iconWindows
	iconLinux
	iconApple
	iconAMD
	iconNVIDIA
	iconIntel
	systemIconCount
)

var systemIconFiles = [systemIconCount]string{
	iconWindows: "windows", iconLinux: "linux", iconApple: "apple",
	iconAMD: "amd", iconNVIDIA: "nvidia", iconIntel: "intel",
}

type systemInfoItem struct {
	icon int
	text string
}

func osIcon(goos string) int {
	switch goos {
	case "windows":
		return iconWindows
	case "linux", "freebsd", "openbsd", "netbsd":
		return iconLinux
	case "darwin":
		return iconApple
	}
	return iconNone
}

func vendorIcon(names ...string) int {
	text := strings.ToLower(strings.Join(names, " "))
	switch {
	case strings.Contains(text, "nvidia") || strings.Contains(text, "geforce"):
		return iconNVIDIA
	case strings.Contains(text, "amd") || strings.Contains(text, "radeon") || strings.Contains(text, "ati "):
		return iconAMD
	case strings.Contains(text, "intel"):
		return iconIntel
	case strings.Contains(text, "apple"):
		return iconApple
	}
	return iconNone
}

var (
	cpuNoise = regexp.MustCompile(`\((R|TM|tm|r)\)|®|™|\s+CPU\s*@.*$|\s+@\s.*$|\s+\d+-Core Processor$|\s+Processor$|\s+with Radeon.*$`)
	spaces   = regexp.MustCompile(`\s+`)
)

func cleanCPUName(name string) string {
	name = spaces.ReplaceAllString(cpuNoise.ReplaceAllString(name, ""), " ")
	return strings.TrimSpace(name)
}

func detectSystemInfo(ramTotal uint64, adapter systemInfoItem) []systemInfoItem {
	cpu := cleanCPUName(platform.CPUModel())
	items := []systemInfoItem{{osIcon(runtime.GOOS), platform.OSName()}}
	if cpu != "" && cpu != "unknown" {
		items = append(items, systemInfoItem{vendorIcon(cpu), cpu})
	}
	if adapter.text != "" {
		items = append(items, adapter)
	}
	if ramTotal > 0 {
		items = append(items, systemInfoItem{iconNone, fmt.Sprintf("RAM %.0f GiB", math.Ceil(float64(ramTotal)/(1<<30)))})
	}
	return items
}

// drawSystemInfo draws OS, CPU, GPU and RAM centered under the metrics line.
func (a *App) drawSystemInfo(w, y int) {
	p := &a.performance
	if p.system == nil {
		ram := p.ramTotal
		if ram == 0 {
			ram, _ = platform.TotalMemoryBytes()
		}
		p.system = detectSystemInfo(ram, p.adapter)
		p.system = append(p.system, systemInfoItem{iconNone, a.graphicsAPI()})
		for i, name := range systemIconFiles {
			p.systemIcons[i] = a.systemIconTexture(name)
		}
	}
	const gap = 3
	separator := " | "
	width := 0
	for i, item := range p.system {
		if i > 0 {
			width += a.font.Width(separator)
		}
		if a.systemIcon(item.icon) != nil {
			width += a.systemIconWidth(item.icon) + gap
		}
		width += a.font.Width(item.text)
	}
	ping, pingColor := a.pingReading()
	if ping != "" {
		width += a.font.Width(separator) + max(a.font.Width(pingSlot), a.font.Width(ping))
	}
	x := max(2, (w-width)/2)
	for i, item := range p.system {
		if i > 0 {
			a.font.DrawOutlined(a.sprites, separator, x, y, performanceNeutral)
			x += a.font.Width(separator)
		}
		if a.systemIcon(item.icon) != nil {
			a.drawSystemIcon(item.icon, x, y)
			x += a.systemIconWidth(item.icon) + gap
		}
		a.font.DrawOutlined(a.sprites, item.text, x, y, performanceNeutral)
		x += a.font.Width(item.text)
	}
	if ping != "" {
		a.font.DrawOutlined(a.sprites, separator, x, y, performanceNeutral)
		a.font.DrawOutlined(a.sprites, ping, x+a.font.Width(separator), y, pingColor)
	}
}

func (a *App) systemIconTexture(name string) *render.Texture {
	file := "interface/icon/system/" + name + ".png"
	if a.uploadUI == nil {
		return a.assets.Texture(file)
	}
	raw, err := a.arc.ReadFile(file)
	if err != nil {
		return nil
	}
	icon, err := img.DecodeResource(file, raw)
	if err != nil {
		return nil
	}
	texture, _ := a.uploadInterfaceTexture(icon)
	return texture
}

func (a *App) drawSystemIcon(icon, x, y int) {
	t := a.systemIcon(icon)
	u0, u1 := float32(0), float32(1)
	w, s := float32(a.systemIconWidth(icon)), float32(systemIconSize)
	for _, o := range [][2]float32{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		a.sprites.Draw(t, float32(x)+o[0], float32(y)+o[1], w, s, u0, 0, u1, 1, [4]float32{0, 0, 0, .85})
	}
	a.sprites.Draw(t, float32(x), float32(y), w, s, u0, 0, u1, 1, [4]float32{1, 1, 1, .95})
}

func (a *App) systemIcon(icon int) *render.Texture {
	if icon < 0 || icon >= systemIconCount {
		return nil
	}
	return a.performance.systemIcons[icon]
}

// systemIconWidth keeps the logo's aspect ratio at text height.
func (a *App) systemIconWidth(icon int) int {
	t := a.systemIcon(icon)
	if t == nil || t.H == 0 {
		return 0
	}
	return max(1, (t.W*systemIconSize+t.H/2)/t.H)
}
