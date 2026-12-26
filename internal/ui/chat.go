package ui

import (
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/textwire"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type ChatEntry struct {
	Items            proto.ChatItems
	ItemType, ItemID uint8
	Sender           string
	Text             string
	Repetitions      uint16
	System           bool
	Color            [4]float32
	Style            uint8
	Markup           bool
}

func sameChatLine(a, b ChatEntry) bool {
	a.Repetitions, b.Repetitions = 0, 0
	return a == b
}

type chatSenderSpan struct {
	name   string
	x0, x1 int
}

type chatPane struct {
	lines       []string
	runs        [][]chatRun
	senders     []chatSenderSpan
	offset      int
	arrows      [2]Button
	arrowRepeat [2]time.Time
	dragging    bool
	grab        int
	held        bool // a press on the scrollbar or a sender name
}

const (
	chatWidth       = 350
	chatPaneGap     = 2
	chatComposerGap = 0
	chatBottom      = 84
)

func (c *ChatPanel) inputShown() bool {
	return c.Typing
}

// ChatPanel lays out both native 16px histories and the bottom-anchored composer.
type ChatPanel struct {
	LinkedItemCount                         func(proto.InventoryItem) uint16
	DrawLinkedItem                          func(item proto.InventoryItem, x, y, size int, alpha float32)
	DraftItems                              proto.ChatItems
	DrawItem                                func(typ, id uint8, x, y, size int, alpha float32)
	FocusRequested                          bool
	Resized, ChannelChanged, OptionsChanged bool
	RecipientFocus                          bool
	Recent                                  []string
	recipientsOpen                          bool
	recipientHeld                           int
	RecipientRequested                      bool
	Caret, RecipientCaret                   ChatCaret
	KeepCaretVisible                        bool
	ViewportWidth                           int
	Filters                                 uint8
	Transparent                             bool
	appliedFilters                          uint8
	mouseX, mouseY                          int
	option                                  int
	optionPress                             int
	help, filter, icons, check              *render.Texture
	scroll, input                           *render.Texture
	ChannelNames                            [7]string
	// RaidAllowed shows the Raid channel in the list: only a raid leader or
	// sub-leader may use it.
	RaidAllowed                      bool
	Recipient                        string
	entries                          []ChatEntry
	panes                            [2]chatPane
	modeButton                       Button
	recipientArrow                   Button // the recent whisper names (0x4702f2)
	modeHover                        int    // the yellow row of the mode list (0x46ec)
	Typing, ModeOpen                 bool
	Rows                             [2]int
	lineFontHeight                   int
	resizePane, resizeY, resizeStart int
	resizing                         bool
	Channel                          uint8
	modeHeld                         int
}

func (c *ChatPanel) caretVisible() bool {
	return c.KeepCaretVisible || time.Now().UnixMilli()%1000 < 500
}

func NewChatPanel(t Textures) (*ChatPanel, error) {
	ld := &loader{t: t}
	c := &ChatPanel{scroll: ld.get("scrollbar.png"), ChannelNames: chatChannelNames(), input: ld.get("chat.png"), modeHeld: -1, optionPress: -1, Caret: ChatCaret{Position: -1}, Rows: [2]int{5, 5}}
	if optional, ok := t.(interface{ OptionalInterface(string) *render.Texture }); ok {
		c.help = optional.OptionalInterface("chat_config1.png")
		c.filter = optional.OptionalInterface("chat_config2.png")
		c.icons = optional.OptionalInterface("chat_icon.png")
		c.check = optional.OptionalInterface("chat_check.png")
	}
	c.modeButton = Button{Tex: c.input, DrawW: 64, DrawH: 22, HitW: 64, HitH: 22}
	for state, row := range []int{0, 32, 64, 64, 96} {
		c.modeButton.UV[state] = UV{0, float32(row) / 256, 64.0 / 512, float32(row+22) / 256}
	}
	// 0x4702f2: a 16 px button of chat.tga, five states across v 160..176,
	// placed at (118, 11) from the mode button plus its own (0, 15).
	c.recipientArrow = Button{Tex: c.input, OffX: 118, OffY: 26, DrawW: 16, DrawH: 16, HitW: 16, HitH: 16}
	for state, col := range []int{0, 16, 32, 32, 48} {
		c.recipientArrow.UV[state] = UV{float32(col) / 512, 160.0 / 256, float32(col+16) / 512, 176.0 / 256}
	}
	return c, ld.err
}

func ChatOrigin(h int) int { return max(0, h-348) }

func (c *ChatPanel) paneGeometry(h, index int) (y, height, capacity int) {
	upper, lower := min(20, max(0, c.Rows[0])), min(20, max(0, c.Rows[1]))
	budget := max(0, (h-chatBottom-chatPaneGap)/16-6)
	if excess := max(0, upper+lower-budget); excess > 0 {
		cut := min(upper, (excess+1)/2)
		upper -= cut
		lower = max(0, lower-(excess-cut))
		upper = min(upper, max(0, budget-lower))
	}
	lowerHeight := (lower + 4) * 16
	upperHeight := (upper + 2) * 16
	y = max(0, h-chatBottom-lowerHeight)
	if index == 0 {
		return max(0, y-chatPaneGap-upperHeight), upperHeight, upper + 2
	}
	return y, lowerHeight, lower + 4
}

func (c *ChatPanel) SetEntries(f *Font, entries []ChatEntry) {
	if f != nil {
		c.lineFontHeight = f.Height
	}
	if c.appliedFilters == c.Filters && slices.Equal(c.entries, entries) {
		return
	}
	var oldByPane, newByPane [2][]ChatEntry
	for _, entry := range c.entries {
		i := chatPaneIndex(entry)
		oldByPane[i] = append(oldByPane[i], entry)
	}
	for _, entry := range entries {
		i := chatPaneIndex(entry)
		newByPane[i] = append(newByPane[i], entry)
	}
	var overlap [2]int
	for i := range overlap {
		old, next := oldByPane[i], newByPane[i]
		n := min(len(old), len(next))
		for n > 0 && !slices.EqualFunc(old[len(old)-n:], next[:n], sameChatLine) {
			n--
		}
		overlap[i] = n
	}
	c.appliedFilters = c.Filters
	added := [2]int{}
	c.entries = append(c.entries[:0], entries...)
	for i := range c.panes {
		c.panes[i].lines = c.panes[i].lines[:0]
		clear(c.panes[i].runs)
		c.panes[i].runs = c.panes[i].runs[:0]
		clear(c.panes[i].senders)
		c.panes[i].senders = c.panes[i].senders[:0]
	}
	var seen [2]int
	for _, entry := range entries {
		index := chatPaneIndex(entry)
		seen[index]++
		if chatFilter(entry.Style)&c.Filters != 0 {
			continue
		}
		pane := &c.panes[index]
		links := entry.Items.Len()
		body := entry.Text
		if entry.Repetitions > 1 {
			body += " ×" + strconv.Itoa(int(entry.Repetitions))
		}
		runs, rows := wrapChatContent(f, body, entry.Color, entry.Markup, 316, entry.ItemType != 0, entry.Items[:links], c.linkedItemSuffix)
		if seen[index] > overlap[index] {
			added[index] += len(rows)
		}
		for row := range runs {
			for n := range runs[row] {
				if runs[row][n].icon && runs[row][n].item.Type == 0 {
					runs[row][n].itemType, runs[row][n].itemID = entry.ItemType, entry.ItemID
				}
			}
		}
		pane.runs = append(pane.runs, runs...)
		pane.lines = append(pane.lines, rows...)
		var firstSpan chatSenderSpan
		if entry.Sender != "" && len(rows) > 0 {
			if colon := strings.IndexByte(rows[0], ':'); colon > 0 {
				if at := strings.Index(rows[0][:colon], entry.Sender); at >= 0 {
					x0 := f.Width(rows[0][:at])
					firstSpan = chatSenderSpan{name: entry.Sender, x0: x0, x1: x0 + f.Width(entry.Sender)}
				}
			}
		}
		for row := range rows {
			if row == 0 {
				pane.senders = append(pane.senders, firstSpan)
			} else {
				pane.senders = append(pane.senders, chatSenderSpan{})
			}
		}
	}
	for i := range c.panes {
		p := &c.panes[i]
		if p.offset > 0 {
			p.offset += added[i]
		}
		p.offset = min(p.offset, max(0, len(p.lines)-c.capacity(i)))
	}
}

func chatPaneIndex(entry ChatEntry) int {
	if entry.System {
		return 0
	}
	return 1
}

func (c *ChatPanel) controls(h int) {
	for i := range c.panes {
		p := &c.panes[i]
		y, height, capacity := c.paneGeometry(h, i)
		limit := max(0, len(p.lines)-capacity)
		for iArrow := range p.arrows {
			b := &p.arrows[iArrow]
			if b.DrawW == 0 {
				*b = scrollbarArrow(c.scroll, iArrow)
			}
			span := c.scrollSpan(i, height)
			b.OriginX, b.OriginY = chatScrollX, y+4+iArrow*(span-scrollbarArrowHitH)
			b.Disabled = limit == 0 || span < 2*scrollbarArrowHitH
		}
	}
}

// Contains reports the visible chat panels, history text included.
// Geometry follows the current resized histories.
func (c *ChatPanel) Contains(mx, my, h int) bool {
	return c.Blocks(mx, my, h) || c.paneAt(mx, my, h)
}

// Blocks keeps world picking behind the chat controls from handling the same
// pointer gesture. The history text is left out: clicks on it reach the
// world, as in the original.
func (c *ChatPanel) Blocks(mx, my, h int) bool {
	if c.recipientsOpen && c.recentHit(mx, my, h) >= 0 {
		return true
	}
	if c.optionHit(mx, my, h) || c.optionButton(mx, my, h) != 0 || c.recipientHit(mx, my, h) {
		return true
	}
	if mx < 0 || mx >= chatWidth {
		return false
	}
	if c.inputShown() && my >= chatInputY(h) && my < chatInputY(h)+22 {
		return true
	}
	return mx < chatScrollX+scrollbarHitW && c.paneAt(mx, my, h)
}

func (c *ChatPanel) paneAt(mx, my, h int) bool {
	if mx < 0 || mx >= chatWidth {
		return false
	}
	for i := range c.panes {
		y, height, _ := c.paneGeometry(h, i)
		if my >= y && my < y+height {
			return true
		}
	}
	return false
}

func (c *ChatPanel) resizePaneAt(mx, my, h int) int {
	if mx < 25 || mx >= chatWidth {
		return -1
	}
	for pane := range c.panes {
		y, _, _ := c.paneGeometry(h, pane)
		if my >= y-4 && my < y+5 {
			return pane
		}
	}
	return -1
}

// Resizing reports whether the user is currently dragging a chat pane edge.
func (c *ChatPanel) Resizing() bool { return c.resizing }

// ResizeHovered reports whether the pointer is over a chat pane top resize edge.
func (c *ChatPanel) ResizeHovered(mx, my, h int) bool {
	if c.OptionsOpen() || c.recipientsOpen && c.recentHit(mx, my, h) >= 0 {
		return false
	}
	return c.resizePaneAt(mx, my, h) >= 0
}

func (c *ChatPanel) Update(in *platform.Input, h int) bool {
	c.Resized = false
	c.ChannelChanged = false
	c.FocusRequested = false
	c.OptionsChanged = false
	c.RecipientRequested = false
	c.mouseX, c.mouseY = in.MouseX, in.MouseY
	// An open mode or recent-names list lies over the filter and help
	// buttons; a click on the list must not reach them.
	overList := c.Typing && c.ModeOpen && c.modeRow(in.MouseX, in.MouseY, h) >= 0 || c.recipientsOpen && c.recentHit(in.MouseX, in.MouseY, h) >= 0
	if !overList && c.updateOptions(in, h) {
		return true
	}
	if c.updateRecipient(in, h) {
		return true
	}
	if c.resizing {
		c.Rows[c.resizePane] = min(20, max(0, c.resizeStart+(c.resizeY-in.MouseY)/16))
		if in.Clicked || !in.MouseDown {
			c.resizing = false
			c.Resized = true
		}
		return true
	}
	now := time.Now()
	if in.Pressed {
		if pane := c.resizePaneAt(in.MouseX, in.MouseY, h); pane >= 0 {
			c.resizing = true
			c.resizePane, c.resizeY, c.resizeStart = pane, in.MouseY, c.Rows[pane]
			return true
		}
	}
	c.controls(h)
	inputY := chatInputY(h)
	c.modeButton.OriginY = inputY
	if !c.inputShown() {
		c.ModeOpen, c.modeButton.held = false, false
	}
	if c.inputShown() && c.modeButton.Update(in) {
		c.ModeOpen = !c.ModeOpen
		c.modeHover = slices.Index(c.channelList(), c.Channel)
	}
	if c.ModeOpen {
		if in.HasKey(platform.KeyEscape) {
			c.ModeOpen = false
			return true
		}
		channels := c.channelList()
		// 0x477e47: the row under the pointer turns yellow and stays so.
		row := c.modeRow(in.MouseX, in.MouseY, h)
		if row >= 0 {
			c.modeHover = row
		}
		if in.Pressed {
			c.modeHeld = row
		}
		if in.Clicked && row >= 0 && c.modeHeld == row {
			// 0x477ea8 then 0x46e300: the composer gets the channel's prefix
			// and keeps the caret.
			c.Channel = channels[row]
			c.ChannelChanged = true
			c.FocusRequested = true
			c.RecipientFocus = false
			c.ModeOpen = false
		}
		if in.Pressed && row < 0 && !c.modeButton.hit(in) {
			c.ModeOpen = false
		}
		return true
	}
	if c.inputShown() && in.MouseX >= 0 && in.MouseX < chatWidth && in.MouseY >= inputY && in.MouseY < inputY+22 {
		c.FocusRequested = in.Pressed && in.MouseX >= 64
		if c.FocusRequested {
			c.RecipientFocus = false
		}
		return true
	}

	captured := false
	for i := range c.panes {
		p := &c.panes[i]
		y, height, capacity := c.paneGeometry(h, i)
		limit := max(0, len(p.lines)-capacity)
		over := in.MouseX >= 0 && in.MouseX < chatWidth && in.MouseY >= y && in.MouseY < y+height
		if in.Pressed {
			p.dragging = false
			p.held = false
		}
		if over {
			if in.Wheel > 0 {
				p.offset += 3
			} else if in.Wheel < 0 {
				p.offset -= 3
			}
			if i == 1 && in.Pressed && in.MouseX >= 25 && in.MouseX < chatWidth && len(p.senders) == len(p.lines) {
				end := max(0, len(p.lines)-p.offset)
				start := max(0, end-capacity)
				fh := max(1, c.lineFontHeight)
				row := end - 1 - (y+height-1-in.MouseY)/16
				if row >= start && row < end {
					yText := c.lineY(h, i, row, end, fh)
					if span := p.senders[row]; span.name != "" &&
						in.MouseY >= yText && in.MouseY < yText+16 &&
						in.MouseX >= 25+span.x0 && in.MouseX < 25+span.x1 {
						c.Channel = 5
						c.Recipient = span.name
						c.ChannelChanged = true
						c.FocusRequested = true
						c.RecipientFocus = false
						c.ModeOpen = false
						c.recipientsOpen = false
						p.held = true
					}
				}
			}
			// The history text lets clicks through to the world, as the
			// original does; only the scrollbar strip, a sender name and
			// the wheel belong to the chat.
			if in.Pressed && in.MouseX < chatScrollX+scrollbarHitW {
				p.held = true
			}
			// A right press on the scrollbar is the chat's click too.
			captured = captured || in.RightPressed && in.MouseX < chatScrollX+scrollbarHitW
			captured = captured || in.Wheel != 0 || p.held && (in.Pressed || in.MouseDown || in.Clicked)
		}
		if p.held && (in.Clicked || !in.MouseDown) {
			captured = captured || in.Clicked
			p.held = false
		}
		for i := range p.arrows {
			arrow := &p.arrows[i]
			if in.Pressed {
				arrow.held = false
			}
			arrow.Update(in)
			if arrow.held && arrow.hit(in) && in.MouseDown {
				if in.Pressed {
					p.offset += 1 - 2*i
					p.arrowRepeat[i] = now.Add(300 * time.Millisecond)
				} else if !now.Before(p.arrowRepeat[i]) {
					p.offset += 1 - 2*i
					p.arrowRepeat[i] = now.Add(60 * time.Millisecond)
				}
			} else if in.Pressed && in.Clicked && !arrow.Disabled && arrow.hit(in) {
				p.offset += 1 - 2*i
			}
		}
		top, travel, thumb, thumbHeight := c.scrollGeometry(i, y, height, limit, p.offset)
		if limit > 0 && travel > 0 && in.Pressed && in.MouseX >= chatScrollX && in.MouseX < chatScrollX+scrollbarHitW && in.MouseY >= top && in.MouseY < top+travel+thumbHeight {
			if in.MouseY >= thumb && in.MouseY < thumb+thumbHeight {
				p.grab, p.dragging = in.MouseY-thumb, true
			} else if in.MouseY < thumb {
				p.offset += capacity
			} else {
				p.offset -= capacity
			}
		}
		if p.dragging && travel > 0 && (in.MouseDown || in.Clicked) {
			p.offset = limit - (limit*max(0, min(travel, in.MouseY-top-p.grab))+travel/2)/travel
			captured = true
		}
		if p.dragging && (in.Clicked || !in.MouseDown) {
			p.dragging = false
			captured = true
		}
		p.offset = max(0, min(p.offset, limit))
	}
	return captured
}

func (c *ChatPanel) Draw(s render.ClippedQuadDrawer, f *Font, blank *render.Texture, h int, typing bool, text string) {
	c.Typing = typing
	c.controls(h)
	for i := range c.panes {
		p := &c.panes[i]
		y, height, capacity := c.paneGeometry(h, i)
		if !c.Transparent || c.backgroundHovered(h) {
			s.Draw(blank, 0, float32(y), chatWidth, float32(height), 0, 0, 1, 1, [4]float32{29.0 / 255, 31.0 / 255, 36.0 / 255, 154.0 / 255})
		}
		restoreClip := s.ClipRect(25, float32(y+1), 316, float32(height-2))
		p.offset = min(p.offset, max(0, len(p.lines)-capacity))
		end := max(0, len(p.lines)-p.offset)
		start := max(0, end-capacity)
		for row := start; row < end; row++ {
			yText := c.lineY(h, i, row, end, f.Height)
			for _, run := range p.runs[row] {
				if run.icon {
					if run.item.Type != 0 && c.DrawLinkedItem != nil && yText >= y+1 && yText+f.Height <= y+height-1 {
						c.drawLinkedItem(s, f, run.item, run.suffix, 25+run.x, yText, 1)
					} else if c.DrawItem != nil && run.itemType != 0 {
						c.DrawItem(run.itemType, run.itemID, 25+run.x, yText, f.Height, 1)
					}
					continue
				}
				tint := run.color
				if tint[3] == 0 {
					tint = white
				}
				f.Draw(s, run.text, 25+run.x, yText, tint, 316-run.x)
			}
		}
		restoreClip()
		c.drawScroll(s, i, y, height, max(0, len(p.lines)-capacity), 1)
	}
	c.drawOptionButtons(s, f, blank, h)
	if !c.inputShown() {
		return
	}
	y := chatInputY(h)
	c.modeButton.OriginY = y
	c.modeButton.Draw(s)
	label := c.ChannelNames[min(int(c.Channel), 6)]
	// Centre the font cell in the 22px row; a fixed +6 left the larger chat
	// font touching the bottom border.
	textY := chatEntryTextY(y, f.Height)
	f.Draw(s, label, 7, textY, white, 90) // 0x4711a5: 90 px
	// Align the composed strip to the history width and omit the language icon.
	s.Draw(c.input, 64, float32(y), 2, 22, 0, .5, 2.0/512, 150.0/256, white)
	s.Draw(c.input, 66, float32(y), chatWidth-68, 22, 2.0/512, .5, 270.0/512, 150.0/256, white)
	s.Draw(c.input, chatWidth-2, float32(y), 2, 22, 290.0/512, .5, 292.0/512, 150.0/256, white)
	shown := text
	count := c.DraftItems.Len()
	var suffixes [proto.MaxChatItems]string
	firstIconX := 331
	for i, item := range c.DraftItems[:count] {
		suffixes[i] = c.linkedItemSuffix(item)
		firstIconX -= f.Height + f.Width(suffixes[i]) + 4
	}
	available := 262
	if count > 0 {
		available = max(1, firstIconX-73)
	}
	x := firstIconX
	for i, item := range c.DraftItems[:count] {
		c.drawLinkedItem(s, f, item, suffixes[i], x, textY, 1)
		x += f.Height + f.Width(suffixes[i]) + 4
	}
	runes := []rune(shown)
	cursor := len(runes)
	if c.Caret.Position >= 0 {
		cursor = min(cursor, c.Caret.Position)
	}
	leftOfCaret := string(runes[:cursor])
	for len(leftOfCaret) > 0 && f.Width(leftOfCaret) >= available {
		leftOfCaret = textwire.DropFirst(leftOfCaret)
	}
	shown = leftOfCaret + string(runes[cursor:])
	restoreClip := s.ClipRect(69, float32(y+2), 264, 19)
	if typing && !c.RecipientFocus {
		first := cursor - len([]rune(leftOfCaret))
		drawChatSelection(s, f, blank, runes, first, c.Caret, 69, textY, available)
	}
	f.Draw(s, shown, 69, textY, white, available)
	if typing && !c.RecipientFocus && c.caretVisible() {
		f.Draw(s, "_", 69+f.Width(leftOfCaret), textY, white, 12) // the native caret is a blinking underscore
	}
	restoreClip()
}

func (c *ChatPanel) linkedItemSuffix(item proto.InventoryItem) string {
	if c.LinkedItemCount != nil {
		if count := c.LinkedItemCount(item); count > 0 {
			return " (" + strconv.Itoa(int(count)) + ")"
		}
	}
	return ""
}

func (c *ChatPanel) drawLinkedItem(s render.QuadDrawer, f *Font, item proto.InventoryItem, suffix string, x, y int, alpha float32) {
	if c.DrawLinkedItem != nil {
		c.DrawLinkedItem(item, x, y, f.Height, alpha)
	}
	if suffix != "" {
		f.DrawOutlined(s, suffix, x+f.Height, y, [4]float32{1, 1, 1, alpha})
	}
}

// chatEntryTextY centres a font cell in the 22px entry row.
func chatEntryTextY(rowY, fontHeight int) int {
	return rowY + max(0, 22-fontHeight)/2
}

// SysMsg ids of the channel names (native 5086.. and a GX row for Raid).
var ChatChannelIDs = [7]int{5086, 5089, 5088, 5087, 5388, 5377, 12294}

func chatChannelNames() (names [7]string) {
	for i, id := range ChatChannelIDs {
		names[i] = Tr(id)
	}
	return
}

var chatChannelOrder = [6]uint8{0, 5, 3, 2, 1, 4}

// channelList is the mode list in display order; Raid is last and only for a
// raid leader or sub-leader.
func (c *ChatPanel) channelList() []uint8 {
	list := chatChannelOrder[:]
	if c.RaidAllowed {
		list = append(slices.Clone(list), 6)
	}
	return list
}

const chatModePitch = 15

// chatModeWidth: the mode list is as wide as the mode button and ends 2 px
// above it, as it appears in the original client.
const chatModeWidth = 64

func chatModeFillTop(h, rows int) int { return chatInputY(h) - 2 - rows*chatModePitch }

// modeRow is the mode list row under the pointer, or -1.
func (c *ChatPanel) modeRow(mx, my, h int) int {
	rows := len(c.channelList())
	top := chatModeFillTop(h, rows)
	if mx < 0 || mx >= chatModeWidth || my < top || my >= top+rows*chatModePitch {
		return -1
	}
	return (my - top) / chatModePitch
}

// chatPopupRowY centres a name in its 15 px row of a list fill starting at
// fillTop. The native font draws higher in its cell than GX's, so the native
// text offsets would leave the last name below the fill.
func chatPopupRowY(fillTop, row, fontHeight int) int {
	return fillTop + row*chatModePitch + (chatModePitch-fontHeight)/2
}

// chatPopupFill is the native list fill 0xcd1d1f24 of the mode and the
// recent whisper names lists.
var chatPopupFill = [4]float32{0x1d / 255.0, 0x1f / 255.0, 0x24 / 255.0, 0xcd / 255.0}

func (c *ChatPanel) capacity(index int) int { _, _, n := c.paneGeometry(768, index); return n }

// DrawOverlay keeps chat popups above movable HUD panels.
func (c *ChatPanel) DrawOverlay(s render.QuadDrawer, f *Font, blank *render.Texture, h int) {
	c.drawOptions(s, f, blank, h)
	if c.inputShown() {
		c.drawRecipient(s, f, blank, h) // below the composer, over the HUD bar
	}
	c.drawRecentRecipients(s, f, blank, h)
	if !c.Typing || !c.ModeOpen {
		return
	}
	// 0x4711e3: a borderless fill as wide as the mode button less 6, from
	// 7 px above the first name; the names start at x 7, 15 px apart.
	channels := c.channelList()
	top := chatModeFillTop(h, len(channels))
	s.Draw(blank, 0, float32(top), chatModeWidth, float32(len(channels)*chatModePitch), 0, 0, 1, 1, chatPopupFill)
	for i, channel := range channels {
		tint := white
		if i == c.modeHover {
			tint = RGBColor(0xffff00)
		}
		f.Draw(s, c.ChannelNames[channel], 7, chatPopupRowY(top, i, f.Height), tint, 90)
	}
}

// The closed composer has no hit area. On opening it lines up with both
// edges of the lower history and sits directly below it, as in the
// original; a seam let the world show through as a light line.
func chatInputY(h int) int { return h - chatBottom + chatComposerGap }

// Newest lines occupy the bottom row even in a partially filled history.
// Keep a full font cell and its shadow inside the flat frame; native frames
// extend with a four-pixel border that is absent in the chosen flat style.
func (c *ChatPanel) lineY(h, index, row, end, fontHeight int) int {
	y, height, _ := c.paneGeometry(h, index)
	return y + height - max(1, fontHeight) - 1 - (end-1-row)*16
}
