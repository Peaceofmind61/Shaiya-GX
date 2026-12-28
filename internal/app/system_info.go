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
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// System icons are the brand logos in data/interface/icon/system/.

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

// detectSystemInfo lists OS, CPU, GPU and RAM, one item each.
func detectSystemInfo(ramTotal uint64, adapter systemInfoItem) []systemInfoItem {
	cpu := cleanCPUName(platform.CPUModel())
	items := []systemInfoItem{{osIcon(runtime.GOOS), platform.OSName()}}
	if cpu != "" && cpu != "unknown" {
		items = append(items, systemInfoItem{vendorIcon(cpu), cpu})
	}
	if adapter.text != "" {
		// OpenGL appends the bus and instruction set to the adapter's name.
		adapter.text, _, _ = strings.Cut(adapter.text, "/")
		items = append(items, adapter)
	}
	if ramTotal > 0 {
		items = append(items, systemInfoItem{iconNone, fmt.Sprintf("RAM %.0f GiB", math.Ceil(float64(ramTotal)/(1<<30)))})
	}
	return items
}

// fillSystemLines hands the Graphic Option its system lines, with the API in
// use beside the RAM.
func (a *App) fillSystemLines() {
	p := &a.performance
	if p.system == nil {
		ram := p.ramTotal
		if ram == 0 {
			ram, _ = platform.TotalMemoryBytes()
		}
		p.system = detectSystemInfo(ram, p.adapter)
		if last := &p.system[len(p.system)-1]; ram > 0 {
			last.text += " | " + a.graphicsAPI()
		} else {
			p.system = append(p.system, systemInfoItem{iconNone, a.graphicsAPI()})
		}
		for i, name := range systemIconFiles {
			p.systemIcons[i] = a.systemIconTexture(name)
		}
	}
	a.gameMenu.System = a.gameMenu.System[:0]
	for _, item := range p.system {
		a.gameMenu.System = append(a.gameMenu.System, ui.SystemLine{Icon: a.systemIcon(item.icon), Text: item.text})
	}
}

// drawPing centers the ping under the metrics line.
func (a *App) drawPing(w, y int) {
	ping, color := a.pingReading()
	if ping == "" {
		return
	}
	x := max(2, (w-max(a.font.Width(pingSlot), a.font.Width(ping)))/2)
	a.font.DrawOutlined(a.sprites, ping, x, y, color)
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

func (a *App) systemIcon(icon int) *render.Texture {
	if icon < 0 || icon >= systemIconCount {
		return nil
	}
	return a.performance.systemIcons[icon]
}
