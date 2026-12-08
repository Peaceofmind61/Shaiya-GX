package ui

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"strconv"
)

type ExchangeMoney struct {
	frame     *render.Texture
	ok, close Button
	cancel    *Button // the market price window's Cancel
	centre    bool    // 0x5126b0: screen centre minus (100,55)
	X, Y      int
	text      string
	replace   bool
}

func NewExchangeMoney(t Textures) (*ExchangeMoney, error) {
	ld := &loader{t: t}
	m := &ExchangeMoney{frame: ld.get("change_money.png")}
	m.ok = Button{Tex: ld.get("change_submit_button.png"), OffX: 125, OffY: 65, DrawW: 128, DrawH: 32, HitW: 65, HitH: 26, UV: [5]UV{{0, 0, .25, 1}, {.25, 0, .5, 1}, {.5, 0, .75, 1}, {.5, 0, .75, 1}, {.75, 0, 1, 1}}}
	m.close = nativeClose(ld.get("talk1_close_button.png"), 174, 4)
	return m, ld.err
}
func (m *ExchangeMoney) Open(w, h int, current uint32) {
	m.X = max(0, (w-200)/2)
	m.Y = max(0, (h-104)/2)
	if m.centre {
		m.X, m.Y = max(0, w/2-100), max(0, h/2-55)
	}
	m.text = strconv.FormatUint(uint64(current), 10)
	m.replace = true
}

// OpenEmpty starts with an empty field, as the market price window does.
func (m *ExchangeMoney) OpenEmpty(w, h int) {
	m.Open(w, h, 0)
	m.text, m.replace = "", false
}

// done=false while editing; cancel is distinct from accepting zero.
func (m *ExchangeMoney) Update(in *platform.Input) (value uint64, done, cancel bool) {
	m.ok.OriginX, m.ok.OriginY = m.X, m.Y
	m.close.OriginX, m.close.OriginY = m.X, m.Y
	if m.cancel != nil {
		m.cancel.OriginX, m.cancel.OriginY = m.X, m.Y
		cancel = m.cancel.Update(in)
	}
	if m.close.Update(in) || cancel || in.CloseOnEscape() {
		return 0, true, true
	}
	if in.HasKey(platform.KeyBackspace) {
		if m.replace {
			m.text = ""
		} else if len(m.text) > 0 {
			m.text = m.text[:len(m.text)-1]
		}
		m.replace = false
	}
	if in.HasKey(platform.KeyDelete) {
		m.text = ""
		m.replace = false
	}
	for _, r := range in.Chars {
		if r < '0' || r > '9' {
			continue
		}
		if m.replace {
			m.text = ""
			m.replace = false
		}
		if len(m.text) < 10 {
			m.text += string(r)
			if value, err := strconv.ParseUint(m.text, 10, 64); err == nil && value > uint64(proto.MoneyCap) {
				m.text = strconv.FormatUint(uint64(proto.MoneyCap), 10)
			}
		}
	}
	if in.HasKey(platform.KeyEnter) || m.ok.Update(in) {
		if m.text != "" {
			value, _ = strconv.ParseUint(m.text, 10, 64)
		}
		return value, true, false
	}
	return 0, false, false
}
func (m *ExchangeMoney) Draw(s render.QuadDrawer, f *Font) {
	s.Draw(m.frame, float32(m.X), float32(m.Y), 200, 104, 0, 0, 200.0/256, 104.0/128, white)
	text, tint := m.text, white
	if text != "" {
		if value, err := strconv.ParseUint(text, 10, 64); err == nil {
			text = GoldAmountText(value)
			tint = goldTint(uint32(min(value, uint64(^uint32(0)))))
		}
	}
	f.Draw(s, text+"_", m.X+28, m.Y+36, tint, 102)
	m.ok.OriginX, m.ok.OriginY = m.X, m.Y
	m.close.OriginX, m.close.OriginY = m.X, m.Y
	m.ok.Draw(s)
	if m.cancel != nil {
		m.cancel.OriginX, m.cancel.OriginY = m.X, m.Y
		m.cancel.Draw(s)
	}
	m.close.Draw(s)
}

// NewMarketPrice is the personal market unit price window (Game.exe
// 0x5126b0): change_money.tga centred on screen with OK at (24,64), Cancel at
// (109,64) and the close button at (172,2). OK accepts the typed number;
// Cancel and close leave the listing unchanged (0x511e10).
func NewMarketPrice(t Textures) (*ExchangeMoney, error) {
	ld := &loader{t: t}
	m := &ExchangeMoney{frame: ld.get("change_money.png")}
	m.ok = Button{Tex: ld.get("ok_button.png"), OffX: 24, OffY: 64, DrawW: 128, DrawH: 32, HitW: 65, HitH: 25, UV: FourRowUV}
	m.cancel = &Button{Tex: ld.get("cancel_button.png"), OffX: 109, OffY: 64, DrawW: 128, DrawH: 32, HitW: 65, HitH: 25, UV: FourRowUV}
	m.close = nativeClose(ld.get("talk1_close_button.png"), 172, 2)
	m.centre = true
	return m, ld.err
}
