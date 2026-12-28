package app

import (
	"fmt"
	"github.com/Spelunkern/Shaiya-GX/internal/data/text"
	"github.com/Spelunkern/Shaiya-GX/internal/gm"
	"slices"
	"strings"
	"unicode"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// updateChat captures typing before world controls. Channel syntax is a
// delivery adaptation; encoding and opcodes use the verified 0x599a60 writer.
func (a *App) updateChat(in *platform.Input) bool {
	a.syncRaidChannel()
	if a.chatUI != nil && a.chatUI.RaidAllowed && !a.chatOpen && hasChar(in, '\'') {
		// The apostrophe key writes one raid notice. The channel is not kept;
		// picking Raid in the mode list keeps it.
		a.openChatComposer()
		a.raidOnce, a.raidReturn = true, a.chatUI.Channel
		a.chatUI.Channel = proto.ChannelRaid
		a.chatUI.RecipientFocus = false
		a.chatInput.Text = "" // a raid notice carries no channel prefix
		a.chatCaret.End("")
		return true
	}
	if a.chatUI != nil {
		for _, shortcut := range [...]struct {
			key     platform.Key
			channel uint8
		}{
			{platform.KeyChatWhisper, 5}, {platform.KeyChatParty, proto.ChannelParty},
			{platform.KeyChatGuild, proto.ChannelGuild}, {platform.KeyChatTrade, proto.ChannelTrade},
			{platform.KeyChatArea, proto.ChannelArea},
		} {
			if in.HasKey(shortcut.key) {
				if !a.chatOpen {
					a.openChatComposer()
				}
				a.chatUI.Channel = shortcut.channel
				a.writeChannelPrefix() // the hotkeys open through 0x46e300 too
				return true
			}
		}
	}
	if !a.chatOpen {
		if !in.HasKey(platform.KeyEnter) {
			return false
		}
		a.openChatComposer()
		return true
	}
	if in.HasKey(platform.KeyEscape) {
		a.chatItems = nil
		a.chatOpen = false
		a.endRaidOnce()
		return true
	}
	if a.chatUI != nil && a.chatUI.Channel == 5 {
		if in.HasKey(platform.KeyTab) {
			a.cycleWhisperRecipient()
			return true
		}
		if a.chatUI.RecipientFocus {
			recipient := ui.TextField{Text: a.chatUI.Recipient, Max: 20}
			recipient.EditAt(in, &a.recipientCaret)
			a.chatUI.Recipient = strings.TrimSpace(recipient.Text)
			if in.HasKey(platform.KeyEnter) {
				a.chatUI.RecipientFocus = false
			}
			return true
		}
	}
	if len(a.chatItems) > 0 && a.chatInput.Text == "" && in.HasKey(platform.KeyBackspace) {
		a.chatItems = a.chatItems[:len(a.chatItems)-1]
	}
	a.chatInput.EditAt(in, &a.chatCaret)
	a.followWhisperPrefix()
	if in.HasKey(platform.KeyUp) || in.HasKey(platform.KeyDown) {
		if a.chatHistoryIndex == len(a.chatHistory) {
			a.chatDraft = a.chatInput.Text
		}
		direction := -1
		if in.HasKey(platform.KeyDown) {
			direction = 1
		}
		a.chatHistoryIndex = max(0, min(len(a.chatHistory), a.chatHistoryIndex+direction))
		a.chatInput.Text = a.chatDraft
		if a.chatHistoryIndex < len(a.chatHistory) {
			a.chatInput.Text = a.chatHistory[a.chatHistoryIndex]
		}
		a.chatCaret.End(a.chatInput.Text)
	}
	if in.HasKey(platform.KeyEnter) {
		text := strings.TrimSpace(a.chatInput.Text)
		var slots [][2]uint8
		for _, draft := range a.chatItems {
			if it, ok := a.state.Inventory[draft.slot]; ok && it == draft.item {
				slots = append(slots, draft.slot)
			} else {
				a.chatItems = nil
				a.questMessageID(12023)
				return true
			}
		}
		defer func() {
			if !a.chatOpen {
				a.chatItems = nil
				a.endRaidOnce()
			}
		}()
		if text != "" {
			a.chatHistory = append(a.chatHistory, text)
			if len(a.chatHistory) > 32 {
				a.chatHistory = a.chatHistory[len(a.chatHistory)-32:]
			}
		}
		if a.dayCommand(text) || a.collisionViewCommand(text) || a.cameraLimitCommand(text) {
			a.chatOpen = false
			return true
		}
		// GX: GM commands also run behind a channel prefix, so they are never
		// read out to a party or guild.
		if command, ok := gmBehindPrefix(text); ok {
			text = command
		}
		if _, _, known := gm.Parse(text); known {
			if rewritten, ok := a.gmTargetText(text); !ok {
				a.chatOpen = false
				return true
			} else {
				text = rewritten
			}
			if a.world == nil {
				a.questMessageID(12024)
			} else if err := a.world.Send(proto.ChatPacket(proto.ChannelNormal, false, text)); err != nil {
				a.backToLoginID(12020)
			}
			a.chatOpen = false
			return true
		}
		selectedChannel, channelText, channelCommand := phoenixChannelCommand(text)
		if channelCommand {
			text = channelText
		}
		if !channelCommand && (a.townCommand(text) || a.gestureCommand(text) || a.vehicleCommand(text) || a.partyCommand(text) || a.mallCommand(text) || a.questCommand(text) || a.exchangeCommand(text) || a.duelCommand(text) || a.guildCommand(text) || a.guildDuelCommand(text)) {
			a.chatOpen = false
			return true
		}
		// A whisper prefix with no message sends nothing, as in the original.
		if rest, ok := strings.CutPrefix(text, "!"); ok && !channelCommand && len(slots) == 0 && len(strings.Fields(rest)) <= 1 {
			a.chatOpen = false
			return true
		}
		if packet, handled := whisperCommand(text, len(slots) > 0); handled && !channelCommand {
			if packet == nil {
				a.questMessageID(12025)
			} else if err := a.world.Send(proto.WithChatItemSlots(packet, slots)); err != nil {
				a.backToLoginID(12021)
			} else if rest, ok := strings.CutPrefix(text, "!"); ok && a.chatUI != nil && !a.raidOnce {
				// "! name message" keeps whisper and the name for the next
				// message, which opens as "! name ".
				name, _, _ := strings.Cut(strings.TrimSpace(rest), " ")
				a.chatUI.Channel, a.chatUI.Recipient = 5, name
			}
			a.chatOpen = false
			return true
		}
		if text != "" || len(slots) > 0 {
			channel := proto.ChannelNormal
			if a.chatUI != nil {
				channel = a.chatUI.Channel
			}
			if channelCommand {
				channel = selectedChannel
			}
			if !channelCommand {
				before := channel
				channel, text = chatPrefix(channel, strings.TrimLeftFunc(a.chatInput.Text, unicode.IsSpace))
				// A channel prefix also selects that channel for the next
				// message, as in the original: "$ text" leaves Trade chosen.
				if channel != before && a.chatUI != nil && (text != "" || len(slots) > 0) {
					if a.raidOnce {
						a.raidReturn = channel
					} else {
						a.chatUI.Channel = channel
					}
				}
			}
			if text == "" && len(slots) == 0 {
				a.chatOpen = false
				return true
			}
			packet := proto.ChatPacket(channel, false, chatBody(text, len(slots) > 0))
			if channel == 5 {
				recipient := strings.TrimSpace(a.chatUI.Recipient)
				if recipient == "" {
					recipient, text, _ = strings.Cut(text, " ")
				}
				packet = proto.WhisperPacket(recipient, chatBody(text, len(slots) > 0))
				if packet == nil {
					a.localizedNotice(1, 232, nil)
					return true
				}
			}
			if err := a.world.Send(proto.WithChatItemSlots(packet, slots)); err != nil {
				a.backToLoginID(12022)
			}
		}
		a.chatOpen = false
	}
	return true
}

func (a *App) openChatComposer() {
	a.chatOpen = true
	a.chatItems = nil
	a.chatInput = ui.TextField{Max: 120}
	a.chatCaret, a.chatRecipientIndex = ui.ChatCaret{}, -1
	if a.chatUI != nil {
		a.recipientCaret.End(a.chatUI.Recipient)
	}
	a.chatHistoryIndex, a.chatDraft = len(a.chatHistory), ""
	// 0x46e300 opens the composer with the current channel's prefix, so the
	// channel (and a whisper's name) carries over from one message to the next.
	if a.chatUI != nil {
		a.writeChannelPrefix()
	}
}

func (a *App) recentWhisperRecipients() []string {
	if a.state == nil {
		return nil
	}
	var names []string
	for i := len(a.state.Chat) - 1; i >= 0; i-- {
		line := a.state.Chat[i]
		if line.Op == proto.ChatWhisper && line.Sender != "" && !line.ChatProtected &&
			!slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(n, line.Sender) }) {
			names = append(names, line.Sender)
		}
	}
	return names
}

func (a *App) cycleWhisperRecipient() {
	names := a.recentWhisperRecipients()
	if len(names) > 0 {
		a.chatRecipientIndex = (a.chatRecipientIndex + 1) % len(names)
		a.chatUI.Recipient = names[a.chatRecipientIndex]
		a.recipientCaret.End(a.chatUI.Recipient)
		a.chatUI.RecipientFocus = false
	}
}

// gmBehindPrefix is the GM command written after a channel or whisper prefix.
func gmBehindPrefix(text string) (string, bool) {
	if text == "" || !strings.ContainsRune("!@#$~", rune(text[0])) {
		return "", false
	}
	rest := strings.TrimSpace(text[1:])
	if text[0] == '!' && !strings.HasPrefix(rest, "/") { // "! name /command"
		_, rest, _ = strings.Cut(rest, " ")
		rest = strings.TrimSpace(rest)
	}
	_, _, known := gm.Parse(rest)
	return rest, known
}

func chatBody(text string, linked bool) string {
	text = strings.TrimSpace(text)
	if text == "" && linked {
		return " "
	}
	return text
}

// unprefixed is the channel of a message whose prefix was deleted: the
// prefix in the text chooses the channel, so Party, Guild, Trade and Area
// fall back to normal chat, as in the original (0x479bed). A whisper keeps its
// name, and Raid, a GX channel without a prefix, keeps its channel.
func unprefixed(channel uint8) uint8 {
	if channel == 5 || channel == proto.ChannelRaid {
		return channel
	}
	return proto.ChannelNormal
}

// EP5.4 matches the two-byte Area prefix "~ ". Party, Guild and Trade also
// accept the compact syntax previously documented by GX.
func chatPrefix(channel uint8, text string) (uint8, string) {
	if text == "" {
		return channel, text
	}
	switch text[0] {
	case '@':
		channel = proto.ChannelParty
	case '#':
		channel = proto.ChannelGuild
	case '$':
		channel = proto.ChannelTrade
	case '~':
		body, ok := strings.CutPrefix(text, "~ ")
		if !ok {
			return unprefixed(channel), strings.TrimSpace(text)
		}
		return proto.ChannelArea, strings.TrimSpace(body)
	default:
		return unprefixed(channel), strings.TrimSpace(text)
	}
	return channel, strings.TrimSpace(text[1:])
}

func whisperCommand(text string, linked ...bool) ([]byte, bool) {
	hasItems := len(linked) > 0 && linked[0]
	if strings.HasPrefix(text, "!") {
		name, message, _ := strings.Cut(strings.TrimSpace(text[1:]), " ")
		return proto.WhisperPacket(name, chatBody(message, hasItems)), true
	}
	command, rest, _ := strings.Cut(strings.TrimSpace(text), " ")
	if !strings.EqualFold(command, "/w") && !strings.EqualFold(command, "/whisper") && !strings.EqualFold(command, "/t") && !strings.EqualFold(command, "/tell") {
		return nil, false
	}
	name, message, _ := strings.Cut(strings.TrimSpace(rest), " ")
	return proto.WhisperPacket(name, chatBody(message, hasItems)), true
}

func (a *App) drawChat(w, h int) {
	f := a.chatFont()
	a.chatUI.ViewportWidth = w
	a.chatUI.Caret, a.chatUI.RecipientCaret = a.chatCaret, a.recipientCaret

	for i, id := range ui.ChatChannelIDs {
		if label := a.tr(id); label != "" {
			a.chatUI.ChannelNames[i] = label
		}
	}
	a.chatUI.DrawItem = a.drawChatItem
	a.chatUI.LinkedItemCount = func(it proto.InventoryItem) uint16 {
		return a.itemCount(it.Type, it.TypeID, it.Count)
	}
	a.chatUI.DrawLinkedItem = func(it proto.InventoryItem, x, y, size int, alpha float32) {
		if def := a.itemsItem(it.Type, it.TypeID); def != nil {
			a.drawItemIcon(def, x, y, size, [4]float32{1, 1, 1, alpha}, &it)
			if a.lastMouseX >= x && a.lastMouseX < x+size && a.lastMouseY >= y && a.lastMouseY < y+size {
				a.drawItemDetails(def, &it, it.Count, x, y, w, h, "")
			}
		}
	}
	a.chatUI.DraftItems = proto.ChatItems{}
	if a.chatOpen {
		for i, draft := range a.chatItems {
			a.chatUI.DraftItems[i] = draft.item
		}
	}
	a.chatUI.SetEntries(f, a.formattedChat())
	shown := ""
	if a.chatOpen {
		shown = a.chatInput.Text
	}
	a.chatUI.Draw(a.sprites, f, a.white, h, a.chatOpen, shown)
}

func (a *App) formattedChat() []ui.ChatEntry {
	filter := a.chatFilter != nil && a.clientSettings().BannedWords
	if filter == a.chatFilterApplied && slices.Equal(a.chatCache, a.state.Chat) {
		return a.chatEntries
	}
	a.chatFilterApplied = filter
	a.chatUI.Recent = a.recentWhisperRecipients()
	clear(a.chatCache)
	a.chatCache = append(a.chatCache[:0], a.state.Chat...)
	clear(a.chatEntries)
	a.chatEntries = a.chatEntries[:0]
	for _, line := range a.state.Chat {
		if filter && line.Op != 0 && line.Op != proto.ChatError && line.Direction != 1 {
			line.Text = a.chatFilter.Censor(line.Text)
		}
		entry := chatEntry(a.msg, line)
		if a.ownChatName(entry.Sender) {
			entry.Sender = "" // Your own nickname never starts a whisper.
		}
		a.chatEntries = append(a.chatEntries, entry)
	}
	return a.chatEntries
}

func (a *App) ownChatName(name string) bool {
	for _, slot := range a.state.Slots {
		if slot.ID == a.state.SelfID {
			return name != "" && strings.EqualFold(slot.Name, name)
		}
	}
	return false
}

// Native prefixes use the runtime message table, never a translated copy.
func chatEntry(messages text.SysMsg, c game.ChatLine) ui.ChatEntry {
	name := c.Sender
	if name == "" && c.SenderID != 0 {
		name = messages.Format(12296, map[string]string{"v": fmt.Sprint(c.SenderID)})
	}
	style := c.Style
	body := c.Text
	if c.Op == proto.ChatError && c.MessageID != 0 && messages.Get(c.MessageID) != "" {
		body = messages.Format(c.MessageID, map[string]string{"p": name, "b": c.Text})
	} else if c.Op != 0 && c.Op != proto.ChatError {
		id := 0
		style = 9
		switch c.Op {
		case proto.ChatParty:
			id, style = 353, 10
		case proto.ChatWhisper:
			style = 11
			direction := "from"
			if c.Direction == 1 {
				direction = "to"
			}
			body = "Whisper " + direction + " " + name + ": " + c.Text
		case proto.ChatGuild:
			id, style = 370, 12
		case proto.ChatWorld:
			id, style = 355, 13
		case proto.ChatShout, proto.ChatWorldShout:
			style = 14
		case proto.ChatMap:
			// Game.exe 0x566d60: SysMsg 482 "[area]<p> : <b>" with style 31, not the shout style.
			id, style = 482, 31
		case proto.ChatNormalAdmin:
			style = 16
		case proto.ChatWorldAdmin:
			id, style = 356, 15
		}
		if id != 0 && messages.Get(id) != "" {
			body = messages.Format(id, map[string]string{"p": name, "b": c.Text})
		} else if c.Op != proto.ChatWhisper {
			body = name + " : " + c.Text
		}
	}
	rgb := ui.ChatRGB(style)
	sender := ""
	if c.Op != 0 && c.Op != proto.ChatError && c.Sender != "" && !c.ChatProtected {
		sender = c.Sender
	}

	return ui.ChatEntry{Items: c.Items, ItemType: c.ItemType, ItemID: c.ItemID, Sender: sender, Text: body, Repetitions: c.Repetitions, System: c.SystemPane(), Color: ui.RGBColor(rgb), Style: style, Markup: c.Op == 0}
}

// chatWorldInput keeps pointer routing and automatic travel active while the
// composer owns keyboard input.
func chatWorldInput(in platform.Input) platform.Input {
	return in.WithoutKeyboard()
}

func (a *App) updateChatPointer(in *platform.Input, w, h int) bool {
	if a.chatUI == nil {
		return false
	}
	a.chatUI.Typing = a.chatOpen
	a.chatUI.ViewportWidth = w
	captured := a.chatUI.Update(in, h)
	if a.chatUI.ChannelChanged && a.chatOpen {
		a.writeChannelPrefix()
	}
	if (a.chatUI.FocusRequested || a.chatUI.RecipientRequested) && a.auction.modal == "" {
		a.auction.focus = -1
	}
	if a.chatUI.FocusRequested && !a.chatOpen {
		a.updateChat(&platform.Input{Keys: []platform.Key{platform.KeyEnter}})
	}
	if a.chatUI.RecipientRequested {
		a.chatUI.RecipientFocus = true
		a.recipientCaret.End(a.chatUI.Recipient)
	}
	if (a.chatUI.Resized || a.chatUI.OptionsChanged) && a.gameMenu != nil {
		a.gameMenu.SetChatRows(a.chatUI.Rows)
		a.gameMenu.SetChatOptions(a.chatUI.Filters, a.chatUI.Transparent)
		a.saveClientSettings()
	}
	return captured
}

// followWhisperPrefix keeps the whisper row on the name typed after "!": once
// the name is followed by a space, the row below the composer shows it, as
// the original does while "! name " is typed.
func (a *App) followWhisperPrefix() {
	if a.chatUI == nil {
		return
	}
	rest, ok := strings.CutPrefix(strings.TrimLeftFunc(a.chatInput.Text, unicode.IsSpace), "!")
	if !ok {
		return
	}
	name, _, spaced := strings.Cut(strings.TrimLeft(rest, " "), " ")
	if spaced && name != "" {
		a.chatUI.Recipient = name
	}
}

// writeChannelPrefix is 0x46e300: choosing a channel writes its prefix into
// the composer ("! name " or "! " for whisper, "@ ", "# ", "$ ", "~ "), which
// the send path reads back; normal clears it. Raid, a GX channel, keeps the
// text.
func (a *App) writeChannelPrefix() {
	var prefix string
	switch a.chatUI.Channel {
	case proto.ChannelNormal:
	case 5:
		prefix = "! "
		if name := strings.TrimSpace(a.chatUI.Recipient); name != "" {
			prefix = "! " + name + " "
		}
	case proto.ChannelParty:
		prefix = "@ "
	case proto.ChannelGuild:
		prefix = "# "
	case proto.ChannelTrade:
		prefix = "$ "
	case proto.ChannelArea:
		prefix = "~ "
	default:
		return
	}
	a.chatInput.Text = prefix
	a.chatCaret.End(prefix)
	a.chatUI.RecipientFocus = false
}

func (a *App) chatFont() *ui.Font {
	if a.chatTextFont != nil {
		return a.chatTextFont
	}
	if a.tooltipFont != nil {
		return a.tooltipFont
	}
	return a.font
}

// Phoenix aliases take precedence over delivery-only diagnostic commands.
func phoenixChannelCommand(value string) (uint8, string, bool) {
	command, body, _ := strings.Cut(value, " ")
	channels := map[string]uint8{"/s": proto.ChannelNormal, "/say": proto.ChannelNormal,
		"/p": proto.ChannelParty, "/party": proto.ChannelParty, "/g": proto.ChannelGuild, "/guild": proto.ChannelGuild,
		"/1": proto.ChannelArea, "/area": proto.ChannelArea, "/shout": proto.ChannelShout, "/yelling": proto.ChannelShout, // SysMsg 5078, the original command
		"/2": proto.ChannelTrade, "/trade": proto.ChannelTrade}
	if strings.EqualFold(command, "/party") && isPartyInviteName(body) {
		return 0, "", false // /party <name> invites; /party with text is still party chat
	}
	channel, ok := channels[strings.ToLower(command)]
	return channel, strings.TrimSpace(body), ok
}

// isPartyInviteName reports whether the text after /party is a lone character
// name. Names have no spaces, so several words remain party chat.
func isPartyInviteName(body string) bool {
	fields := strings.Fields(body)
	return len(fields) == 1
}

func (a *App) drawChatItem(typ, id uint8, x, y, size int, alpha float32) {
	if a.assets == nil {
		return
	}
	if d := a.itemsItem(typ, id); d != nil {
		a.drawItemIcon(d, x, y, size, [4]float32{1, 1, 1, alpha})
	}
}

type chatItemDraft struct {
	slot [2]uint8
	item proto.InventoryItem
}

func (a *App) updateChatItemDrag(in *platform.Input, w, h int) bool {
	v := &a.inventory
	if a.chatUI == nil || a.inventoryUI == nil || v.pending || a.shop.pending || a.state.Self.Dead {
		return false
	}
	v.advanceItemDrag(in)
	if v.open && in.Clicked && v.dragging && v.selected && a.chatUI.Contains(in.MouseX, in.MouseY, h) {
		v.cancelItemPointer()
		it, ok := a.state.Inventory[v.source]
		if !ok {
			return true
		}
		if a.auction.modal == "" {
			a.auction.focus = -1
		}
		if !a.chatOpen {
			a.updateChat(&platform.Input{Keys: []platform.Key{platform.KeyEnter}})
		}
		for _, draft := range a.chatItems {
			if draft.slot == v.source {
				return true
			}
		}
		if len(a.chatItems) < proto.MaxChatItems {
			a.chatItems = append(a.chatItems, chatItemDraft{v.source, it})
		}
		return true
	}
	if !a.chatOpen {
		return false
	}
	if v.open {
		if v.bag < 1 || v.bag > 5 {
			v.bag = 1
		}
		var closed bool
		v.bag, closed = a.inventoryUI.Update(in, w, h, v.bag)
		if closed {
			v.open = false
			v.cancelItemPointer()
			return true
		}
		if in.Pressed && !in.Clicked {
			x, y := a.inventoryUI.Origin(w, h)
			if key, hit := ui.InventoryHit(in.MouseX-x, in.MouseY-y, v.bag); hit {
				if it, ok := a.state.Inventory[key]; ok {
					a.playItemSound(it.Type)
					v.pressItem(key, in)
					return true
				}
			}
		}
		if (v.pressedItem || v.dragging) && (in.Clicked || !in.MouseDown) {
			v.cancelItemPointer()
			return true
		}
	}
	if a.bottom != nil && a.bottom.UpdateInventoryButton(in, w, h, v.open) {
		a.toggleInventory()
		return true
	}
	return false
}

// raidChatAllowed: only a raid leader or sub-leader has the Raid channel.
func (a *App) raidChatAllowed() bool {
	return a.state != nil && a.state.Party.Raid && a.unionRole() <= 1
}

// syncRaidChannel shows or hides the Raid entry as the role changes. Losing the
// role while Raid is selected drops back to the normal channel.
func (a *App) syncRaidChannel() {
	if a.chatUI == nil {
		return
	}
	a.chatUI.RaidAllowed = a.raidChatAllowed()
	if !a.chatUI.RaidAllowed && a.chatUI.Channel == proto.ChannelRaid {
		a.chatUI.Channel = a.raidReturn
		if a.raidReturn == proto.ChannelRaid {
			a.chatUI.Channel = proto.ChannelNormal
		}
		a.raidOnce = false
	}
}

// endRaidOnce restores the channel after the one-shot raid composer closes.
func (a *App) endRaidOnce() {
	if a.raidOnce && a.chatUI != nil && a.chatUI.Channel == proto.ChannelRaid {
		a.chatUI.Channel = a.raidReturn
	}
	a.raidOnce = false
}

// showRaidNotice prints a received 0x1112 notice: SysMsg 6606 "[Union] <b>" on
// screen in violet (style 0x20, 0x567980).
func (a *App) showRaidNotice(body string) {
	if a.chatFilter != nil && a.clientSettings().BannedWords {
		body = a.chatFilter.Censor(body)
	}
	if a.msg.Get(6606) != "" {
		a.systemMessage(32, 6606, map[string]string{"b": body})
	} else {
		a.addSystemText(32, 0, "[Union] "+body)
	}
}
