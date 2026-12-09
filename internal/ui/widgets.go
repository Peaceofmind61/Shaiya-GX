package ui

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/textwire"
	"unicode"
	"unicode/utf8"
)

var white = [4]float32{1, 1, 1, 1}

// Button states, in the order of the UV arrays of the widget object
// (0x527000 layout: u0 @+0x48, u1 @+0x5c, v0 @+0x70, v1 @+0x84, 5 each).
const (
	StateNormal = iota
	StateHover
	StatePressed
	StateChecked
	StateDisabled
)

// UV is one state's texture rect.
type UV struct{ U0, V0, U1, V1 float32 }

// FourRowUV is the usual 4-row button sheet passed by the constructors
// (normal, hover, pressed, pressed again, disabled).
var FourRowUV = [5]UV{{0, 0, 1, .25}, {0, .25, 1, .5}, {0, .5, 1, .75}, {0, .5, 1, .75}, {0, .75, 1, 1}}

// Button is the 0x528830 widget: drawn at origin+offset with size DrawW x
// DrawH, clickable over HitW x HitH.
type Button struct {
	Tex               *render.Texture
	OriginX, OriginY  int
	OffX, OffY        int
	DrawW, DrawH      int
	HitW, HitH        int
	UV                [5]UV
	Disabled, Checked bool
	Toggle            bool // checkbox: a click flips Checked
	state             int
	held              bool
	closesWindow      bool
}

func (b *Button) X() int { return b.OriginX + b.OffX }
func (b *Button) Y() int { return b.OriginY + b.OffY }

func (b *Button) hit(in *platform.Input) bool {
	x, y := b.X(), b.Y()
	return in.MouseX >= x && in.MouseX < x+b.HitW && in.MouseY >= y && in.MouseY < y+b.HitH
}

// Update returns true when the button was clicked this frame.
// ButtonSound, when set, plays the native button click.
var ButtonSound func()

func (b *Button) Update(in *platform.Input) bool {
	if b.Disabled {
		b.held = false
		b.state = StateDisabled
		return false
	}
	over := b.hit(in)
	if in.Pressed && over {
		b.held = true
	}
	clicked := false
	if in.Clicked {
		clicked = b.held && over
		b.held = false
	}
	switch {
	case b.held && over:
		b.state = StatePressed
	case over:
		b.state = StateHover
	default:
		b.state = StateNormal
	}
	if clicked {
		// The native button plays sound 0x1e (ui_button001) on release
		// (0x527582); window close buttons have their own window cue.
		if ButtonSound != nil && !b.closesWindow {
			ButtonSound()
		}
		if b.Toggle {
			b.Checked = !b.Checked
		}
		if b.closesWindow {
			in.NotifyWindowClosed()
		}
	}
	return clicked
}

func (b *Button) Draw(s render.QuadDrawer) {
	if b.Tex == nil {
		return
	}
	st := b.state
	if b.Disabled {
		st = StateDisabled
	}
	if b.Toggle && b.Checked && st != StateDisabled {
		st = StateChecked
	}
	uv := b.UV[st]
	s.Draw(b.Tex, float32(b.X()), float32(b.Y()), float32(b.DrawW), float32(b.DrawH), uv.U0, uv.V0, uv.U1, uv.V1, white)
}

// TextField is a single-line UTF-8 input with a byte budget.
type TextField struct {
	Text   string
	Max    int
	Masked bool
}

// Edit applies typed characters and backspace.
func (t *TextField) Edit(in *platform.Input) {
	rs := []rune(t.Text)
	for _, r := range in.Chars {
		if unicode.IsControl(r) || !utf8.ValidRune(r) {
			continue
		}
		rs = append(rs, r)
	}
	if in.HasKey(platform.KeyBackspace) && len(rs) > 0 {
		rs = []rune(textwire.DropLast(string(rs)))
	}
	t.Text = textwire.Prefix(string(rs), t.Max)
}

// Shown is the text as drawn (asterisks when masked).
func (t *TextField) Shown() string {
	if !t.Masked {
		return t.Text
	}
	b := make([]byte, len([]rune(t.Text)))
	for i := range b {
		b[i] = '*'
	}
	return string(b)
}

// nativeClose is the shared 22px control on a 128x32 atlas.
func nativeClose(tex *render.Texture, x, y int) Button {
	b := Button{Tex: tex, OffX: x, OffY: y, DrawW: 22, DrawH: 22, HitW: 22, HitH: 22, closesWindow: true}
	for i, state := range []int{0, 1, 2, 2, 0} {
		b.UV[i] = UV{float32(state*32) / 128, 0, float32(state*32+22) / 128, 22.0 / 32}
	}
	return b
}
