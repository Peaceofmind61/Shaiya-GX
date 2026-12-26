package ui

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

const (
	chatHelp = iota + 1
	chatFilters
)

var chatFilterBoxes = [8][2]int{{29, 55}, {129, 55}, {29, 76}, {129, 76}, {29, 141}, {129, 141}, {29, 162}, {129, 162}}
var chatHelpBoxes = [6][2]int{{29, 187}, {29, 208}, {29, 228}, {129, 187}, {129, 208}, {129, 228}}
var chatHelpChannels = [5]uint8{0, 5, 3, 2, 1}

func chatFilter(style uint8) uint8 {
	switch style {
	case 0, 1, 5:
		return 1 << 0
	case 3, 4, 6, 7, 17:
		return 1 << 1
	case 2:
		return 1 << 2
	case 8, 24, 25, 26, 27, 28, 29, 33:
		return 1 << 3
	case 9, 30:
		return 1 << 4
	case 10:
		return 1 << 5
	case 12:
		return 1 << 6
	case 13, 31:
		return 1 << 7
	}
	return 0
}

func (c *ChatPanel) OptionsOpen() bool { return c.option != 0 }
func (c *ChatPanel) PopupOpen() bool   { return c.OptionsOpen() || c.ModeOpen || c.recipientsOpen }
func (c *ChatPanel) optionBounds(h int) (x, y, w, ht int) {
	x = 380
	if c.ViewportWidth > 0 {
		x = min(x, max(0, c.ViewportWidth-206))
	}
	ht = 256
	if c.option == chatFilters {
		ht = 196
	}
	return x, max(0, h-296), 206, ht
}
func (c *ChatPanel) optionHit(x, y, h int) bool {
	if !c.OptionsOpen() {
		return false
	}
	ox, oy, w, ht := c.optionBounds(h)
	return x >= ox && x < ox+w && y >= oy && y < oy+ht
}

const (
	chatOptionWidth  = 22
	chatOptionHeight = 19
)

var chatOptionOrder = [...]int{chatFilters, chatHelp}

func (c *ChatPanel) optionY(h, i int) int {
	y, height, _ := c.paneGeometry(h, 1)
	return y + height - (len(chatOptionOrder)-i)*chatOptionHeight
}
func (c *ChatPanel) optionButton(x, y, h int) int {
	if x < 0 || x >= chatOptionWidth {
		return 0
	}
	for i := range 2 {
		top := c.optionY(h, i)
		if y >= top && y < top+chatOptionHeight {
			return chatOptionOrder[i]
		}
	}
	return 0
}

func (c *ChatPanel) optionChoice(x, y, h int) int {
	ox, oy, _, _ := c.optionBounds(h)
	boxes := chatHelpBoxes[:]
	if c.option == chatFilters {
		boxes = chatFilterBoxes[:]
	}
	for i, b := range boxes {
		if x >= ox+b[0] && x < ox+b[0]+16 && y >= oy+b[1] && y < oy+b[1]+16 {
			return i
		}
	}
	return -1
}
func (c *ChatPanel) updateOptions(in *platform.Input, h int) bool {
	if in.HasKey(platform.KeyEscape) && c.OptionsOpen() {
		c.option, c.optionPress = 0, -1
		return true
	}
	button := c.optionButton(in.MouseX, in.MouseY, h)
	if button != 0 {
		if in.Pressed {
			c.optionPress = 8 + button
		}
		if in.Clicked && c.optionPress == 8+button {
			if c.option == button {
				c.option = 0
			} else {
				c.option = button
			}
			c.ModeOpen = false
		}
		if in.Clicked {
			c.optionPress = -1
		}
		return in.Pressed || in.Clicked || in.MouseDown || in.Wheel != 0
	}
	if !c.OptionsOpen() {
		if in.Clicked {
			c.optionPress = -1
		}
		return false
	}
	if !c.optionHit(in.MouseX, in.MouseY, h) {
		if in.Pressed {
			c.option, c.optionPress = 0, -1
			return true
		}
		if in.Clicked && c.optionPress >= 0 {
			c.optionPress = -1
			return true
		}
		return false
	}
	i := c.optionChoice(in.MouseX, in.MouseY, h)
	if in.Pressed {
		c.optionPress = i
	}
	if in.Clicked {
		if i >= 0 && i == c.optionPress {
			switch {
			case c.option == chatFilters:
				c.Filters ^= 1 << i
				c.OptionsChanged = true
			case i == 5:
				c.Transparent = !c.Transparent
				c.OptionsChanged = true
			default:
				c.Channel, c.ChannelChanged, c.FocusRequested = chatHelpChannels[i], true, true
				c.RecipientFocus = c.Channel == 5
				c.option = 0
			}
		}
		c.optionPress = -1
	}
	return in.Pressed || in.Clicked || in.MouseDown || in.Wheel != 0 || in.RightPressed || in.RightDown
}

func (c *ChatPanel) drawOptionButtons(s render.QuadDrawer, f *Font, blank *render.Texture, h int) {
	for i := range 2 {
		y := float32(c.optionY(h, i))
		if c.icons != nil {
			u := float32(i*32) / 128
			// The lower atlas row contains the language icons. Both mouse
			// states use the authored menu icons from the upper row.
			s.Draw(c.icons, 0, y, chatOptionWidth, chatOptionHeight, u, 3.0/64, u+22.0/128, 22.0/64, white)
		} else {
			DrawTipFrame(s, blank, 0, y, chatOptionWidth, chatOptionHeight, 1, TipFill, TipBorder)
			f.Draw(s, []string{"F", "?"}[i], 4, int(y)+2, white, 12)
		}
	}
}

func (c *ChatPanel) drawOptions(s render.QuadDrawer, f *Font, blank *render.Texture, h int) {
	if !c.OptionsOpen() {
		return
	}
	x, y, w, ht := c.optionBounds(h)
	tex := c.help
	boxes := chatHelpBoxes[:]
	labels := []string{Tr(12288), Tr(5377), Tr(5087), Tr(5088), Tr(5089), Tr(12289)}
	if c.option == chatFilters {
		tex, boxes = c.filter, chatFilterBoxes[:]
		labels = []string{Tr(5082), Tr(5083), Tr(5084), Tr(5085), Tr(12288), Tr(5087), Tr(5088), Tr(5089)}
	}
	if tex != nil {
		s.Draw(tex, float32(x), float32(y), float32(w), float32(ht), 0, 0, float32(w)/256, float32(ht)/256, white)
	} else {
		DrawTipFrame(s, blank, float32(x), float32(y), float32(w), float32(ht), 1, TipFill, TipBorder)
		if c.option == chatFilters {
			f.Draw(s, Tr(12290), x+16, y+25, white, 180)
			f.Draw(s, Tr(12291), x+16, y+112, white, 180)
		} else {
			f.Draw(s, Tr(12293), x+65, y+12, white, 140)
			for i, line := range []string{"! name message", "@ party message", "$ trade message"} {
				f.Draw(s, line, x+18, y+45+i*27, white, 180)
			}
			f.Draw(s, Tr(12292), x+65, y+163, white, 140)
		}
	}
	for i, b := range boxes {
		checked := true
		switch {
		case c.option == chatFilters:
			checked = c.Filters&(1<<i) == 0
		case i == 5:
			checked = !c.Transparent
		default:
			checked = chatHelpChannels[i] == c.Channel
		}
		bx, by := x+b[0], y+b[1]
		if tex == nil {
			DrawTipFrame(s, blank, float32(bx), float32(by), 16, 16, 1, TipFill, TipBorder)
			f.Draw(s, labels[i], bx+20, by, white, 78)
		}
		if checked {
			if c.check != nil {
				s.Draw(c.check, float32(bx), float32(by), 16, 16, 0, 0, 1, 1, white)
			} else {
				f.Draw(s, "✓", bx+2, by, white, 14)
			}
		}
	}
}

const (
	chatScrollX  = 4
	chatThumbMin = 12 // 0x470463
)

// Leave room for both auxiliary buttons inside the lower history.
func (c *ChatPanel) scrollSpan(i, h int) int {
	if i == 1 {
		h -= len(chatOptionOrder) * chatOptionHeight
	}
	return h - 8
}

func (c *ChatPanel) scrollGeometry(i, y, h, limit, offset int) (top, travel, thumb, height int) {
	top = y + 4 + scrollbarArrowHitH
	track := max(0, c.scrollSpan(i, h)-2*scrollbarArrowHitH)
	height = scrollThumbHeight(track, limit, chatThumbMin)
	travel = track - height
	thumb = top + travel
	if limit > 0 {
		thumb -= (travel*offset + limit/2) / limit
	}
	return
}
func (c *ChatPanel) drawScroll(s render.QuadDrawer, i, y, h, limit int, alpha float32) {
	p := &c.panes[i]
	_, _, thumb, height := c.scrollGeometry(i, y, h, limit, p.offset)
	tint := [4]float32{1, 1, 1, alpha}
	for j := range p.arrows {
		// At the minimum row settings the fixed native arrow hit boxes
		// cannot both fit. Keep wheel scrolling available in that case.
		if c.scrollSpan(i, h) >= 2*scrollbarArrowHitH {
			drawScrollbarArrow(s, &p.arrows[j], tint)
		}
	}
	if c.scroll != nil && height > 0 {
		if limit == 0 {
			tint[3] *= scrollbarIdleAlpha
		}
		drawScrollbarThumb(s, c.scroll, chatScrollX, thumb, height, tint)
	}
}

// The whisper row (0x47128b) sits below the mode button: chat.tga's region
// (64,0)-(256,32) at (0, 22), the recipient at (28, 28) up to 90 px, and the
// recent names button at (118, 26).
const (
	chatRecipientX     = 28
	chatRecipientRow   = 22
	chatRecipientWidth = 90
)

func (c *ChatPanel) recipientHit(x, y, h int) bool {
	top := chatInputY(h) + chatRecipientRow
	return c.Typing && c.Channel == 5 && x >= 0 && x < 136 && y >= top && y < top+28
}
func (c *ChatPanel) drawRecipient(s render.QuadDrawer, f *Font, blank *render.Texture, h int) {
	if !c.Typing || c.Channel != 5 {
		return
	}
	y := chatInputY(h)
	s.Draw(c.input, 0, float32(y+chatRecipientRow), 192, 32, 64.0/512, 0, 256.0/512, 32.0/256, white)
	textY := y + 28
	runes := []rune(c.Recipient)
	if c.RecipientFocus {
		drawChatSelection(s, f, blank, runes, 0, c.RecipientCaret, chatRecipientX, textY, chatRecipientWidth)
	}
	f.Draw(s, c.Recipient, chatRecipientX, textY, white, chatRecipientWidth)
	if c.RecipientFocus && c.caretVisible() {
		cursor := min(len(runes), max(0, c.RecipientCaret.Position))
		f.Draw(s, "_", chatRecipientX+min(chatRecipientWidth, f.Width(string(runes[:cursor]))), textY, white, 12)
	}
	c.recipientArrow.OriginY = y
	c.recipientArrow.Draw(s)
}

func (c *ChatPanel) backgroundHovered(h int) bool {
	upper, _, _ := c.paneGeometry(h, 0)
	lower, height, _ := c.paneGeometry(h, 1)
	return c.mouseX >= 0 && c.mouseX < 350 && c.mouseY >= upper && c.mouseY < lower+height+20
}

// recentGeometry is the recent names list (0x47138d): a 131 px fill from
// 15 px below the mode button's top upward, one 15 px row per name, the
// names at x 28 from 7 px below the fill's top.
func (c *ChatPanel) recentGeometry(h int) (x, y, count int) {
	count = min(10, len(c.Recent))
	return chatRecipientX, chatInputY(h) + 22 - count*15, count
}

func (c *ChatPanel) recentHit(mx, my, h int) int {
	_, y, count := c.recentGeometry(h)
	if fill := y - 7; mx < 0 || mx >= 131 || my < fill || my >= fill+count*15 {
		return -1
	}
	return (my - (y - 7)) / 15
}

func (c *ChatPanel) updateRecipient(in *platform.Input, h int) bool {
	if !c.Typing || c.Channel != 5 {
		c.recipientsOpen = false
		return false
	}
	if c.recipientsOpen && in.HasKey(platform.KeyEscape) {
		c.recipientsOpen = false
		return true
	}
	if c.recipientsOpen {
		i := c.recentHit(in.MouseX, in.MouseY, h)
		if i >= 0 {
			if in.Pressed {
				c.recipientHeld = i
			}
			if in.Clicked && c.recipientHeld == i {
				// The chosen name is written into the composer as "! name ",
				// like a whisper started elsewhere (0x46ffb0, 0x46e300).
				c.Recipient, c.RecipientFocus = c.Recent[i], false
				c.recipientsOpen = false
				c.ChannelChanged, c.FocusRequested = true, true
			}
			return true
		}
		if in.Pressed {
			c.recipientsOpen = false
		}
	}
	c.recipientArrow.OriginY = chatInputY(h)
	if c.recipientArrow.Update(in) {
		c.recipientsOpen = !c.recipientsOpen && len(c.Recent) > 0
		return true
	}
	if !c.recipientHit(in.MouseX, in.MouseY, h) {
		return false
	}
	if !c.recipientArrow.hit(in) {
		c.RecipientRequested = in.Pressed
	}
	return true
}
func (c *ChatPanel) drawRecentRecipients(s render.QuadDrawer, f *Font, blank *render.Texture, h int) {
	if !c.recipientsOpen || !c.Typing || c.Channel != 5 {
		return
	}
	x, y, count := c.recentGeometry(h)
	if count == 0 {
		return
	}
	s.Draw(blank, 0, float32(y-7), 131, float32(count*15), 0, 0, 1, 1, chatPopupFill)
	active := c.recentHit(c.mouseX, c.mouseY, h)
	for i, name := range c.Recent[:count] {
		color := white
		if i == active {
			color = RGBColor(0xffff00)
		}
		f.Draw(s, name, x, chatPopupRowY(y-7, i, f.Height), color, chatRecipientWidth)
	}
}
