# Protocol: Characters and account selection

> Generated from Go source by the local server reference tool.

[Game packets](game-packets.md) · [All opcodes](server-opcodes.md) · [Wire conventions](server-protocol.md) · [Server architecture](server-architecture.md)

Client codecs operate on opcode + body; server packet.Writer emits length + opcode + body. Excerpts preserve the respective construction API. Go wire methods specify widths, not host struct alignment. `Count` is special: see the stack-width compatibility rules. Loops, conditions, helper calls and fixed string sizes are significant; do not flatten them into a single fixed-size struct.

## On this page

| Opcode | Source name |
|---|---|
| [`0x0101`](#opcode-0101) | CharacterList |
| [`0x0102`](#opcode-0102) | CreateCharacter |
| [`0x0103`](#opcode-0103) | DeleteCharacter |
| [`0x0104`](#opcode-0104) | SelectCharacter |
| [`0x0105`](#opcode-0105) | CharacterDetails |
| [`0x0106`](#opcode-0106) | CharacterItems |
| [`0x0107`](#opcode-0107) | Logout |
| [`0x0108`](#opcode-0108) | CharacterSkills |
| [`0x0109`](#opcode-0109) | AccountFaction |
| [`0x010A`](#opcode-010a) | CharacterActiveBuffs |
| [`0x010B`](#opcode-010b) | CharacterSkillBar |
| [`0x010E`](#opcode-010e) | RenameCharacter |
| [`0x010F`](#opcode-010f) | RestoreCharacter |

## Opcode 0101

**`0x0101` — CharacterList**

The world sends the account's character selection roster, including the appearance and equipment preview for each slot.

Declarations: [packet.CharacterList](../../server/internal/packet/packet.go#L22), [proto.CharacterList](../../internal/proto/opcodes.go#L9).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildEmptyCharacterListSlot (server/internal/world/character.go)](../../server/internal/world/character.go#L665), [buildCharacterListSlot (server/internal/world/character.go)](../../server/internal/world/character.go#L672)

**Client receive paths:** [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [Apply (internal/game/state.go)](../../internal/game/state.go#L1167)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildEmptyCharacterListSlot — server/internal/world/character.go</summary>

[Source definition](../../server/internal/world/character.go#L665)

**Field operations in source order** — `w.U8(slot)` → `w.U32(0)`.

```go
func buildEmptyCharacterListSlot(slot uint8) []byte {
	w := packet.New(packet.CharacterList)
	w.U8(slot)
	w.U32(0)
	return w.MustFinish()
}
```

</details>

<details><summary>buildCharacterListSlot — server/internal/world/character.go</summary>

[Source definition](../../server/internal/world/character.go#L672)

**Field operations in source order** — `w.U8(ch.Slot)` → `w.U32(ch.ID)` → `w.U32(0)` → `w.U16(ch.Level)` → `w.Bytes([]byte{ch.Race, 0, ch.Hair, ch.Face, ch.Height, ch.Class, ch.Gender})` → `w.U16(ch.MapID)` → `w.U16(v)` → `w.U16(uint16(ch.MaxHP))` → `w.U16(uint16(ch.MaxMP))` → `w.U16(uint16(ch.MaxSP))` → `w.U8(it.Type)` → `w.U8(0)` → `w.U8(it.TypeID)` → `w.U8(0)` → `w.FixedString(ch.Name, 19)` → `w.Bool(ch.PendingDelete)` → `w.Bool(ch.RenamePending)` → `w.Bytes(make([]byte, 6))`.

```go
func buildCharacterListSlot(ch *db.Character, items []db.Item) []byte {
	w := packet.New(packet.CharacterList)
	w.U8(ch.Slot)
	w.U32(ch.ID)
	w.U32(0)
	w.U16(ch.Level)
	w.Bytes([]byte{ch.Race, 0, ch.Hair, ch.Face, ch.Height, ch.Class, ch.Gender})
	w.U16(ch.MapID)
	for _, v := range []uint16{ch.Str, ch.Rec, ch.Int, ch.Wis, ch.Dex, ch.Luc} {
		w.U16(v)
	}
	w.U16(uint16(ch.MaxHP))
	w.U16(uint16(ch.MaxMP))
	w.U16(uint16(ch.MaxSP))
	for slot := uint8(0); slot < 8; slot++ {
		if it := equippedItem(items, slot); it != nil {
			w.U8(it.Type)
		} else {
			w.U8(0)
		}
	}
	for slot := uint8(0); slot < 8; slot++ {
		if it := equippedItem(items, slot); it != nil {
			w.U8(it.TypeID)
		} else {
			w.U8(0)
		}
	}
	w.FixedString(ch.Name, 19)
	w.Bool(ch.PendingDelete)
	w.Bool(ch.RenamePending)
	w.Bytes(make([]byte, 6))
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeCharacterSlot — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L175)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U32()` → `r.U16()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U8()` → `r.U8()` → `r.Fixed(19)` → `r.Bool()` → `r.Bool()`.

```go
func DecodeCharacterSlot(p []byte) (m CharacterSlot, err error) {
	r := NewReader(p)
	m.Slot, m.ID = r.U8(), r.U32()
	if m.ID == 0 {
		return m, r.Err()
	}
	m.Unk, m.Level = r.U32(), r.U16()
	m.Race, m.Mode, m.Hair, m.Face, m.Height, m.Class, m.Gender = r.U8(), r.U8(), r.U8(), r.U8(), r.U8(), r.U8(), r.U8()
	m.MapID = r.U16()
	m.Str, m.Rec, m.Int, m.Wis, m.Dex, m.Luc = r.U16(), r.U16(), r.U16(), r.U16(), r.U16(), r.U16()
	m.MaxHP, m.MaxMP, m.MaxSP = r.U16(), r.U16(), r.U16()
	for i := range m.EquipType {
		m.EquipType[i] = r.U8()
	}
	for i := range m.EquipTypeID {
		m.EquipTypeID[i] = r.U8()
	}
	m.Name = r.Fixed(19)
	m.PendingDelete, m.RenamePending = r.Bool(), r.Bool()
	return m, r.Err()
}
```

```go
type CharacterSlot struct {
	Slot                                          uint8
	ID                                            uint32
	Unk                                           uint32
	Level                                         uint16
	Race, Mode, Hair, Face, Height, Class, Gender uint8
	MapID                                         uint16
	Str, Rec, Int, Wis, Dex, Luc                  uint16
	MaxHP, MaxMP, MaxSP                           uint16
	EquipType, EquipTypeID                        [8]uint8
	Costume, Pet, Wings, Aura                     [2]uint8 // Populated by separate equipment updates.
	Cloak                                         [6]uint8 // gem bytes of the equipped cloak: its emblem
	Name                                          string
	PendingDelete, RenamePending                  bool
}
```

</details>

### Dispatch and client processing

<details><summary>questMapStateChanged — internal/game/quest_map.go:13</summary>

[Source branch](../../internal/game/quest_map.go#L13)

```go
case proto.CharacterList, proto.CharacterDetails, proto.LevelUpSelf, proto.CharacterMapTeleport,
		proto.QuestList, proto.QuestFinishedList, proto.QuestStart, proto.QuestCounter, proto.QuestChoose, proto.QuestEnd,
		proto.PartyRoster, proto.PartyJoined, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeaveAlt,
		proto.RaidRoster, proto.RaidJoined, proto.RaidDisband, proto.RaidExpel:
		return true
```

</details>

<details><summary>Apply — internal/game/state.go:1167</summary>

[Source branch](../../internal/game/state.go#L1167)

```go
case proto.CharacterList:
		c, err := proto.DecodeCharacterSlot(p)
		if err != nil {
			return fail(err)
		}
		if c.ID == 0 {
			delete(s.Slots, c.Slot)
		} else {
			s.Slots[c.Slot] = c
			ev.Text = fmt.Sprintf("slot %d: %s lv%d id=%d", c.Slot, c.Name, c.Level, c.ID)
		}
```

</details>

## Opcode 0102

**`0x0102` — CreateCharacter**

Creates a character in an account slot and returns the creation result.

Declarations: [packet.CreateCharacter](../../server/internal/packet/packet.go#L23), [proto.CreateCharacter](../../internal/proto/opcodes.go#L10).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L54)

**S→C serializers:** [buildCreateCharacterResult (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L41)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1178), [confirmedAccount (internal/app/account_actions.go)](../../internal/app/account_actions.go#L81)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCreateCharacterResult — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L41)

**Field operations in source order** — `w.U8(resultByte(ok))`.

```go
func buildCreateCharacterResult(ok bool) []byte {
	w := packet.New(packet.CreateCharacter)
	w.U8(resultByte(ok))
	return w.MustFinish()
}
```

</details>

<details><summary>CreateCharacterPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L26)

**Field operations in source order** — `w.U8(v)` → `w.Raw(append(name, 0))`.

```go
func CreateCharacterPacket(c NewCharacter) []byte {
	w := NewWriter(CreateCharacter)
	for _, v := range []uint8{c.Slot, c.Race, c.Mode, c.Hair, c.Face, c.Height, c.Class, c.Gender} {
		w.U8(v)
	}
	name := EncodeText(c.Name)
	if len(name) > 18 {
		name = []byte(textwire.Prefix(string(name), 18))
	}
	w.Raw(append(name, 0))
	return w.Bytes()
}
```

```go
type NewCharacter struct {
	Slot, Race, Mode, Hair, Face, Height, Class, Gender uint8
	Name                                                string
}
```

</details>

<details><summary>DecodeU8 — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L210)

**Field operations in source order** — `r.U8()`.

```go
func DecodeU8(p []byte) (uint8, error) { r := NewReader(p); v := r.U8(); return v, r.Err() }
```

</details>

<details><summary>handleCreateCharacter — server/internal/world/session.go</summary>

[Source definition](../../server/internal/world/session.go#L784)

```go
func (s *Session) handleCreateCharacter(p []byte) {
	if len(p) < 10 {
		return
	}
	nc := db.NewCharacter{Slot: p[2], Race: p[3], Hair: p[5], Face: p[6], Height: p[7], Class: p[8],
		Gender: p[9], Name: packet.FixedText(p[10:])}
	s.createCharacter(nc)
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:54</summary>

[Source branch](../../server/internal/world/dispatch.go#L54)

```go
case packet.CreateCharacter:
		s.handleCreateCharacter(p)
```

</details>

<details><summary>Apply — internal/game/state.go:1178</summary>

[Source branch](../../internal/game/state.go#L1178)

```go
case proto.CreateCharacter:
		v, err := proto.DecodeU8(p)
		if err != nil {
			return fail(err)
		}
		ev.Text = fmt.Sprintf("create result=%d", v)
```

</details>

<details><summary>confirmedAccount — internal/app/account_actions.go:81</summary>

[Source branch](../../internal/app/account_actions.go#L81)

```go
if op == proto.CreateCharacter && a.creating {
		result, err := proto.DecodeU8(p)
		if err != nil {
			return // State.Apply already reports malformed packets.
		}
		a.create.Busy = false
		if result == 0 {
			a.creating, a.actor = false, nil
		} else {
			a.accountMessage.Open(a.tr(5046), false)
		}
		return
	}
```

</details>

## Opcode 0103

**`0x0103` — DeleteCharacter**

Requests soft deletion of the selected account character and returns the result.

Declarations: [packet.DeleteCharacter](../../server/internal/packet/packet.go#L26), [proto.DeleteCharacter](../../internal/proto/opcodes.go#L11).

Source notes: Request charId:u32; response result:u8 (0=ok), charId:u32. Soft delete, restorable for 2 hours.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L56)

**S→C serializers:** [buildCharResult (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L47)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1184), [sendAccountAction (internal/app/account_actions.go)](../../internal/app/account_actions.go#L31), [confirmedAccount (internal/app/account_actions.go)](../../internal/app/account_actions.go#L110)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharResult — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L47)

**Field operations in source order** — `w.U8(resultByte(ok))` → `w.U32(characterID)`.

```go
func buildCharResult(op packet.Opcode, ok bool, characterID uint32) []byte {
	w := packet.New(op)
	w.U8(resultByte(ok))
	w.U32(characterID)
	return w.MustFinish()
}
```

</details>

<details><summary>idPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L48)

**Field operations in source order** — `w.U32(id)`.

```go
func idPacket(op Opcode, id uint32) []byte {
	w := NewWriter(op)
	w.U32(id)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeIDResult — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L203)

**Field operations in source order** — `r.U8()` → `r.U32()`.

```go
func DecodeIDResult(p []byte) (m IDResult, err error) {
	r := NewReader(p)
	m.Result, m.ID = r.U8(), r.U32()
	return m, r.Err()
}
```

```go
type IDResult struct {
	Result uint8
	ID     uint32
}
```

</details>

<details><summary>DeleteCharacterPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L57)

```go
func DeleteCharacterPacket(id uint32) []byte { return idPacket(DeleteCharacter, id) }
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:56</summary>

[Source branch](../../server/internal/world/dispatch.go#L56)

```go
case packet.DeleteCharacter:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			ok, err := db.DeleteCharacter(s.accountID, id)
			s.logErr("delete character", err)
			s.send(buildCharResult(packet.DeleteCharacter, ok, id), "0x0103 delete character")
		}
```

</details>

<details><summary>Apply — internal/game/state.go:1184</summary>

[Source branch](../../internal/game/state.go#L1184)

```go
case proto.DeleteCharacter, proto.RestoreCharacter:
		r, err := proto.DecodeIDResult(p)
		if err != nil {
			return fail(err)
		}
		if r.Result == 0 {
			for slot, ch := range s.Slots {
				if ch.ID == r.ID {
					ch.PendingDelete = op == proto.DeleteCharacter
					s.Slots[slot] = ch
				}
			}
		}
		ev.Text = fmt.Sprintf("result=%d id=%d", r.Result, r.ID)
```

</details>

<details><summary>sendAccountAction — internal/app/account_actions.go:31</summary>

[Source branch](../../internal/app/account_actions.go#L31)

```go
case proto.DeleteCharacter:
		packet = proto.DeleteCharacterPacket(id)
```

</details>

<details><summary>confirmedAccount — internal/app/account_actions.go:110</summary>

[Source branch](../../internal/app/account_actions.go#L110)

```go
if op == proto.DeleteCharacter {
		// 0x46bcea..0x46bd87: the preview is dropped and nothing stays selected.
		if a.chars != nil {
			a.chars.ClearSelection()
		}
		a.actor = nil
		a.accountMessage.Open(a.tr(10092), false)
	}
```

</details>

## Opcode 0104

**`0x0104` — SelectCharacter**

Selects an account character, then starts the world-entry sequence on success.

Declarations: [packet.SelectCharacter](../../server/internal/packet/packet.go#L27), [proto.SelectCharacter](../../internal/proto/opcodes.go#L12).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L72)

**S→C serializers:** [buildCharResult (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L47)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1198), [confirmedQuest (internal/app/quests.go)](../../internal/app/quests.go#L107)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharResult — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L47)

**Field operations in source order** — `w.U8(resultByte(ok))` → `w.U32(characterID)`.

```go
func buildCharResult(op packet.Opcode, ok bool, characterID uint32) []byte {
	w := packet.New(op)
	w.U8(resultByte(ok))
	w.U32(characterID)
	return w.MustFinish()
}
```

</details>

<details><summary>idPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L48)

**Field operations in source order** — `w.U32(id)`.

```go
func idPacket(op Opcode, id uint32) []byte {
	w := NewWriter(op)
	w.U32(id)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeIDResult — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L203)

**Field operations in source order** — `r.U8()` → `r.U32()`.

```go
func DecodeIDResult(p []byte) (m IDResult, err error) {
	r := NewReader(p)
	m.Result, m.ID = r.U8(), r.U32()
	return m, r.Err()
}
```

```go
type IDResult struct {
	Result uint8
	ID     uint32
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:72</summary>

[Source branch](../../server/internal/world/dispatch.go#L72)

```go
case packet.SelectCharacter:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.selectCharacter(id)
		}
```

</details>

<details><summary>Apply — internal/game/state.go:1198</summary>

[Source branch](../../internal/game/state.go#L1198)

```go
case proto.SelectCharacter:
		r, err := proto.DecodeIDResult(p)
		if err != nil {
			return fail(err)
		}
		if r.Result == 0 {
			s.SelfID, s.Phase = r.ID, PhaseLoading
			s.Chat = nil // every chat pane, combat and system line belongs to the previous character
			s.StatsKnown = false
			s.DeathLossFree = false
			s.Blessing = BlessingState{}
			s.Weather = proto.Weather{}
			s.PvPCountsKnown = [4]bool{}
			s.PvPRewards = proto.PvPRewards{}
			s.LastPvPReward = proto.PvPRewardResult{}
			s.Mall = MallState{}
			s.Exchange = ExchangeState{}
			s.Duel = DuelState{}
			s.Guild = GuildState{}
			s.Relics = nil
			s.LastRelicNotice = proto.RelicDestroyed{}
			s.LastPortalNotice = proto.PortalOwnerNotice{}
			s.GuildDuel = GuildDuelState{}
			s.Quests, s.FinishedQuests = nil, nil
			s.QuestChoosing, s.QuestChoice = false, 0
			s.Buffs = nil
			s.Inventory = map[[2]uint8]proto.InventoryItem{}
			s.LastVehicle, s.VehicleSerial, s.vehicleShapeExpected = proto.VehicleResult{}, 0, false
			s.LastGatekeeper, s.GatekeeperSerial = proto.GatekeeperResult{}, 0
			s.LastCompose, s.ComposeSerial = proto.ComposeResult{}, 0
			s.LastEnchant, s.EnchantSerial = proto.EnchantResult{}, 0
			s.LastGemAdd, s.GemAddSerial = proto.GemAddResult{}, 0
			s.LastGemRemove, s.GemRemoveSerial = proto.GemRemoveResult{}, 0
			s.LastEmblem, s.EmblemSerial, s.EmblemRemoveSerial = proto.EmblemResult{}, 0, 0
			s.InventoryReady = false
			s.Warehouse, s.WarehouseReady = nil, false
			s.Skills = map[uint8]proto.LearnedSkill{}
			s.QuickSlots = nil
			s.SkillBarReady = false
			s.MapQuestNPCs, s.MapQuestNPCsReady = nil, false
			s.questNPCStaging, s.questNPCStagingActive = nil, false
			s.resetQuestMobs()
			s.GroundItems = map[uint32]proto.GroundItem{}
			s.Entities = map[uint32]*Entity{}
			s.MyShop, s.ShopView, s.ShopSigns = MyShopState{}, ShopViewState{}, nil
		}
		ev.Text = fmt.Sprintf("select result=%d id=%d", r.Result, r.ID)
```

</details>

<details><summary>confirmedQuest — internal/app/quests.go:107</summary>

[Source branch](../../internal/app/quests.go#L107)

```go
case proto.SelectCharacter:
		if a.state.Phase == game.PhaseLoading {
			a.questStartedAt = nil
			a.questSnapshotAt = nil
		}
```

</details>

## Opcode 0105

**`0x0105` — CharacterDetails**

Initializes the selected character's identity, stats, progression and resource state.

Declarations: [packet.CharacterDetails](../../server/internal/packet/packet.go#L32), [proto.CharacterDetails](../../internal/proto/opcodes.go#L15).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildCharacterDetails (server/internal/world/character.go)](../../server/internal/world/character.go#L418)

**Client receive paths:** [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [Apply (internal/game/state.go)](../../internal/game/state.go#L1245)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharacterDetails — server/internal/world/character.go</summary>

[Source definition](../../server/internal/world/character.go#L418)

**Field operations in source order** — `w.U16(statPoint)` → `w.U16(skillPoint)` → `w.U32(s.MaxHP)` → `w.U32(s.MaxMP)` → `w.U32(s.MaxSP)` → `w.U16(dir)` → `w.U32(prev)` → `w.U32(next)` → `w.U32(exp)` → `w.U32(money)` → `w.F32(x)` → `w.F32(y)` → `w.F32(z)` → `w.U32(k1)` → `w.U32(k2)` → `w.U32(k3)` → `w.U32(k4)` → `w.FixedString(guildName, 25)`.

```go
func buildCharacterDetails(ch *db.Character, s *CharacterStats) []byte {
	guildName := ""
	if ch != nil {
		guildName = guildNameFor(ch.ID)
	}
	w := packet.New(packet.CharacterDetails)
	var statPoint, skillPoint uint16
	var exp, money, k1, k2, k3, k4 uint32
	if ch != nil {
		statPoint, skillPoint, exp, money = ch.StatPoint, ch.SkillPoint, ch.Exp, ch.Money
		k1, k2, k3, k4 = ch.Kills, ch.Deaths, ch.Victories, ch.Defeats
	}
	x, y, z := charPos(ch)
	var dir uint16
	var prev, next uint32
	if ch != nil {
		dir = uint16(ch.Dir)
		prev, next = expBounds(ch)
	}
	w.U16(statPoint)
	w.U16(skillPoint)
	w.U32(s.MaxHP)
	w.U32(s.MaxMP)
	w.U32(s.MaxSP)
	w.U16(dir)
	w.U32(prev)
	w.U32(next)
	w.U32(exp)
	w.U32(money)
	w.F32(x)
	w.F32(y)
	w.F32(z)
	w.U32(k1)
	w.U32(k2)
	w.U32(k3)
	w.U32(k4)
	w.FixedString(guildName, 25)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeDetails — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L226)

**Field operations in source order** — `r.U16()` → `r.U16()` → `r.U32()` → `r.U32()` → `r.U32()` → `r.U16()` → `r.U32()` → `r.U32()` → `r.U32()` → `r.U32()` → `r.F32()` → `r.F32()` → `r.F32()` → `r.U32()` → `r.U32()` → `r.U32()` → `r.U32()` → `r.Fixed(25)`.

```go
func DecodeDetails(p []byte) (m Details, err error) {
	r := NewReader(p)
	m.StatPoint, m.SkillPoint = r.U16(), r.U16()
	m.MaxHP, m.MaxMP, m.MaxSP = r.U32(), r.U32(), r.U32()
	m.Dir = r.U16()
	m.PrevExp, m.NextExp, m.Exp, m.Money = r.U32(), r.U32(), r.U32(), r.U32()
	m.X, m.Y, m.Z = r.F32(), r.F32(), r.F32()
	m.Kills, m.Deaths, m.Wins, m.Losses = r.U32(), r.U32(), r.U32(), r.U32()
	m.Guild = r.Fixed(25)
	return m, r.Err()
}
```

```go
type Details struct {
	StatPoint, SkillPoint        uint16
	MaxHP, MaxMP, MaxSP          uint32
	Dir                          uint16
	PrevExp, NextExp, Exp, Money uint32
	X, Y, Z                      float32
	Kills, Deaths, Wins, Losses  uint32
	Guild                        string
}
```

</details>

### Dispatch and client processing

<details><summary>questMapStateChanged — internal/game/quest_map.go:13</summary>

[Source branch](../../internal/game/quest_map.go#L13)

```go
case proto.CharacterList, proto.CharacterDetails, proto.LevelUpSelf, proto.CharacterMapTeleport,
		proto.QuestList, proto.QuestFinishedList, proto.QuestStart, proto.QuestCounter, proto.QuestChoose, proto.QuestEnd,
		proto.PartyRoster, proto.PartyJoined, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeaveAlt,
		proto.RaidRoster, proto.RaidJoined, proto.RaidDisband, proto.RaidExpel:
		return true
```

</details>

<details><summary>Apply — internal/game/state.go:1245</summary>

[Source branch](../../internal/game/state.go#L1245)

```go
case proto.CharacterDetails:
		d, err := proto.DecodeDetails(p)
		if err != nil {
			return fail(err)
		}
		d.Money = min(d.Money, proto.MoneyCap)
		s.Details = d
		s.Guild.Name = d.Guild
		s.Self.Kind, s.Self.ID = KindUser, s.SelfID
		s.Self.X, s.Self.Y, s.Self.Z, s.Self.Dir = d.X, d.Y, d.Z, d.Dir
		ev.Text = fmt.Sprintf("details hp=%d pos=(%.1f,%.1f,%.1f) money=%d", d.MaxHP, d.X, d.Y, d.Z, d.Money)
```

</details>

## Opcode 0106

**`0x0106` — CharacterItems**

Sends the selected character's initial inventory and equipment contents.

Declarations: [packet.CharacterItems](../../server/internal/packet/packet.go#L33), [proto.CharacterItems](../../internal/proto/opcodes.go#L16).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildInventoryPackets (server/internal/world/inventory.go)](../../server/internal/world/inventory.go#L17), [buildZeroCount (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L82)

**Client receive paths:** [questMapInventoryChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L48), [Apply (internal/game/state.go)](../../internal/game/state.go#L1043), [applyInventoryPacket (internal/game/state_inventory_packets.go)](../../internal/game/state_inventory_packets.go#L22)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildInventoryPackets — server/internal/world/inventory.go</summary>

[Source definition](../../server/internal/world/inventory.go#L17)

**Field operations in source order** — `w.U8(uint8(len(chunk)))` → `w.U8(it.Bag)` → `w.U8(it.Slot)` → `w.U8(it.Type)` → `w.U8(it.TypeID)` → `w.U16(it.Quality)` → `w.Bytes(it.Gems[:])` → `w.Count(it.Count)` → `w.FixedString(it.CraftName, 21)`.

```go
func buildInventoryPackets(items []db.Item) [][]byte {
	if len(items) == 0 {
		return [][]byte{buildZeroCount(packet.CharacterItems)}
	}
	var out [][]byte
	for start := 0; start < len(items); start += inventoryChunk {
		chunk := items[start:min(start+inventoryChunk, len(items))]
		w := packet.New(packet.CharacterItems)
		w.U8(uint8(len(chunk)))
		for i := range chunk {
			it := &chunk[i]
			w.U8(it.Bag)
			w.U8(it.Slot)
			w.U8(it.Type)
			w.U8(it.TypeID)
			w.U16(it.Quality)
			w.Bytes(it.Gems[:])
			w.Count(it.Count)
			w.FixedString(it.CraftName, 21)
		}
		out = append(out, w.MustFinish())
	}
	return out
}
```

</details>

<details><summary>buildZeroCount — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L82)

**Field operations in source order** — `w.U8(0)`.

```go
func buildZeroCount(op packet.Opcode) []byte {
	w := packet.New(op)
	w.U8(0)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeInventory — internal/proto/inventory.go</summary>

[Source definition](../../internal/proto/inventory.go#L14)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U16()` → `r.U8()` → `r.Count()` → `r.Fixed(21)`.

```go
func DecodeInventory(p []byte) ([]InventoryItem, error) {
	r := NewReader(p)
	n := int(r.U8())
	if n > r.Remaining()/34 {
		return nil, ErrShort
	}
	items := make([]InventoryItem, n)
	for i := range items {
		m := &items[i]
		m.Bag, m.Slot, m.Type, m.TypeID = r.U8(), r.U8(), r.U8(), r.U8()
		m.Quality = r.U16()
		for j := range m.Gems {
			m.Gems[j] = r.U8()
		}
		m.Count = r.Count()
		m.Craft = r.Fixed(21)
		if m.Bag > 5 || m.Slot >= 24 {
			return nil, fmt.Errorf("inventory: invalid position %d/%d", m.Bag, m.Slot)
		}
	}
	return items, r.Err()
}
```

```go
type InventoryItem struct {
	Bag, Slot, Type, TypeID uint8
	Quality                 uint16
	Gems                    [6]uint8
	Count                   uint16
	Craft                   string
}
```

</details>

### Dispatch and client processing

<details><summary>questMapInventoryChanged — internal/game/quest_map.go:48</summary>

[Source branch](../../internal/game/quest_map.go#L48)

```go
case proto.CharacterItems, proto.AddItem, proto.RemoveItem, proto.ItemBagToBag:
		return true
```

</details>

<details><summary>Apply — internal/game/state.go:1043</summary>

[Source branch](../../internal/game/state.go#L1043)

```go
case proto.MapAddItem, proto.MapRemoveItem, proto.CharacterItems, proto.ItemBagToBag, proto.WarehouseItemList, proto.AddItem, proto.RemoveItem, proto.SetMoney:
		return s.applyInventoryPacket(p, ev)
```

</details>

<details><summary>applyInventoryPacket — internal/game/state_inventory_packets.go:22</summary>

[Source branch](../../internal/game/state_inventory_packets.go#L22)

```go
case proto.CharacterItems:
		items, err := proto.DecodeInventory(p)
		if err != nil {
			return ev.packetError(err)
		}
		for _, it := range items {
			s.applyItem(it)
		}
		s.InventoryReady = true
```

</details>

## Opcode 0107

**`0x0107` — Logout**

Leaves the current character session and returns the client to character selection.

Declarations: [packet.Logout](../../server/internal/packet/packet.go#L34), [proto.Logout](../../internal/proto/opcodes.go#L17).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L311)

**S→C serializers:** [buildLeaveWorldAck (server/internal/world/character.go)](../../server/internal/world/character.go#L561)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1352), [confirmedBlessing (internal/app/blessing.go)](../../internal/app/blessing.go#L10), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L184)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildLeaveWorldAck — server/internal/world/character.go</summary>

[Source definition](../../server/internal/world/character.go#L561)

**Field operations in source order** — `w.U32(characterID)`.

```go
func buildLeaveWorldAck(characterID uint32) []byte {
	w := packet.New(packet.Logout)
	w.U32(characterID)
	return w.MustFinish()
}
```

</details>

<details><summary>LogoutPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L68)

```go
func LogoutPacket() []byte    { return NewWriter(Logout).Bytes() }
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:311</summary>

[Source branch](../../server/internal/world/dispatch.go#L311)

```go
case packet.Logout:
		s.requestLogout()
```

</details>

<details><summary>Apply — internal/game/state.go:1352</summary>

[Source branch](../../internal/game/state.go#L1352)

```go
case proto.Logout:
		s.CompulsionSource, s.CompulsionSourceIsMob = 0, false
		s.Party = PartyState{}
		s.Guild = GuildState{}
		s.Relics = nil
		s.LastRelicNotice = proto.RelicDestroyed{}
		s.LastPortalNotice = proto.PortalOwnerNotice{}
		s.GuildDuel = GuildDuelState{}
		s.Phase, s.SelfID, s.MapID = PhaseCharSelect, 0, 0
		s.PlayerForms, s.Transforms, s.Evolution = nil, nil, proto.EvolutionBar{}
		s.Target, s.UserHealth = 0, nil
		s.Entities = map[uint32]*Entity{}
		s.GroundItems = map[uint32]proto.GroundItem{}
		s.chatGuard.senders = nil
		s.MyShop, s.ShopView, s.ShopSigns = MyShopState{}, ShopViewState{}, nil
		ev.Text = "back to character select"
```

</details>

<details><summary>confirmedBlessing — internal/app/blessing.go:10</summary>

[Source branch](../../internal/app/blessing.go#L10)

```go
if op == proto.Logout {
		a.blessingBannerUntil = 0
		a.blessingFeedbackActive = false
		return
	}
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:184</summary>

[Source branch](../../internal/app/world_packets.go#L184)

```go
if ev.Op == proto.Logout && a.state.Phase == game.PhaseCharSelect {
		a.teleportArrivalEcho = proto.MapPosition{}
		a.gmMapArrival = gmClickArrival{}
		a.playerFeedback = a.playerFeedback[:0]
		if a.menuPending && a.menuIntent == ui.MenuExit || a.relog.active && a.relog.intent == ui.MenuExit {
			a.Quit = true
		}
		a.relog, a.rename.seen = relogState{}, 0
		if a.relogMessage != nil {
			a.relogMessage.Visible = false
		}
		a.menuOpen, a.menuPending = false, false
		a.clearMapLoading()
		a.screen = screenCharacters
		a.releaseWorld()
		a.resetCharacterViews()
		a.sweepActorAssets(true)
	}
```

</details>

## Opcode 0108

**`0x0108` — CharacterSkills**

Loads the character's learned skills into the client skill book.

Declarations: [packet.CharacterSkills](../../server/internal/packet/packet.go#L35), [proto.CharacterSkills](../../internal/proto/opcodes.go#L18).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildCharacterSkills (server/internal/world/skills.go)](../../server/internal/world/skills.go#L25)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L802), [confirmedSkills (internal/app/skill_cooldowns.go)](../../internal/app/skill_cooldowns.go#L28)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharacterSkills — server/internal/world/skills.go</summary>

[Source definition](../../server/internal/world/skills.go#L25)

**Field operations in source order** — `w.U8(uint8(len(skills)))` → `w.U16(s.SkillID)` → `w.U8(s.Level)` → `w.U8(s.Number)` → `w.I32(int32(s.Delay))`.

```go
func buildCharacterSkills(skills []db.CharacterSkill) []byte {
	w := packet.New(packet.CharacterSkills)
	skills = skills[:min(len(skills), 255)]
	w.U8(uint8(len(skills)))
	for _, s := range skills {
		w.U16(s.SkillID)
		w.U8(s.Level)
		w.U8(s.Number)
		w.I32(int32(s.Delay))
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeSkills — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L18)

**Field operations in source order** — `r.U8()` → `r.U16()` → `r.U8()` → `r.U8()` → `r.I32()`.

```go
func DecodeSkills(p []byte) ([]LearnedSkill, error) {
	r := NewReader(p)
	n := int(r.U8())
	if n > r.Remaining()/8 {
		return nil, ErrShort
	}
	out := make([]LearnedSkill, n)
	for i := range out {
		out[i] = LearnedSkill{r.U16(), r.U8(), r.U8(), r.I32()}
	}
	return out, r.Err()
}
```

```go
type LearnedSkill struct {
	ID            uint16
	Level, Number uint8
	Delay         int32
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:802</summary>

[Source branch](../../internal/game/state.go#L802)

```go
case proto.CharacterSkills:
		skills, err := proto.DecodeSkills(p)
		if err != nil {
			return fail(err)
		}
		s.Skills = map[uint8]proto.LearnedSkill{}
		for _, k := range skills {
			s.Skills[k.Number] = k
		}
```

</details>

<details><summary>confirmedSkills — internal/app/skill_cooldowns.go:28</summary>

[Source branch](../../internal/app/skill_cooldowns.go#L28)

```go
if op == proto.CharacterSkills {
		a.revolver.cast = revolverCast{}
		a.loadSkills()
		v.queuedSkill = nil
		v.cooldowns = map[uint16]float64{}
		v.cooldownTotal = nil
		v.assign = nil
		v.editing = false
		for _, k := range a.state.Skills {
			delay := max(k.Delay, 0)
			if d, ok := a.skillDefs[sdata.SkillKey{ID: k.ID, Level: k.Level}]; ok && skilltiming.ReuseSeconds(d.ResetTime) == 0 {
				delay = 0
			}
			v.cooldowns[k.ID] = a.clock + float64(delay)
		}
		return
	}
```

</details>

## Opcode 0109

**`0x0109` — AccountFaction**

Sends the account faction during character selection. The request body contains one faction byte. The world accepts the original faction, or either one for an unassigned account and for an account with no live character (picking then makes pending deletions final). The client offers that choice as the original does: with no live character, closing a character window message asks to return to the country selection.

Declarations: [packet.AccountFaction](../../server/internal/packet/packet.go#L36), [proto.AccountFaction](../../internal/proto/opcodes.go#L19).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L41)

**S→C serializers:** [buildAccountFaction (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L24)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1155), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L202)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildAccountFaction — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L24)

**Field operations in source order** — `w.U8(faction)` → `w.U8(0)`.

```go
func buildAccountFaction(faction uint8) []byte {
	w := packet.New(packet.AccountFaction)
	w.U8(faction)
	w.U8(0)
	return w.MustFinish()
}
```

</details>

<details><summary>FactionPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L13)

**Field operations in source order** — `w.U8(faction)`.

```go
func FactionPacket(faction uint8) []byte {
	w := NewWriter(AccountFaction)
	w.U8(faction)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeFaction — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L150)

**Field operations in source order** — `r.U8()` → `r.U8()`.

```go
func DecodeFaction(p []byte) (m Faction, err error) {
	r := NewReader(p)
	m.Faction = r.U8()
	r.U8() // reserved byte
	return m, r.Err()
}
```

```go
type Faction struct{ Faction uint8 }
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:41</summary>

[Source branch](../../server/internal/world/dispatch.go#L41)

```go
case packet.AccountFaction:
		if len(p) >= 3 && p[2] <= FactionDark && (s.faction == FactionNone || s.faction == p[2]) {
			if s.faction == p[2] {
				s.send(buildAccountFaction(s.faction), "0x0109 account faction selected")
				return nil
			}
			if err := db.SaveCountry(int32(s.accountID), p[2]); err != nil {
				s.logErr("choose faction", err)
				return nil
			}
			s.faction = p[2]
			s.send(buildAccountFaction(s.faction), "0x0109 account faction selected")
		}
```

</details>

<details><summary>Apply — internal/game/state.go:1155</summary>

[Source branch](../../internal/game/state.go#L1155)

```go
case proto.AccountFaction:
		f, err := proto.DecodeFaction(p)
		if err != nil {
			return fail(err)
		}
		s.Faction = f
		if f.Faction > 1 {
			s.Phase = PhaseFaction
		} else if s.Phase < PhaseLoading {
			s.Phase = PhaseCharSelect
		}
		ev.Text = fmt.Sprintf("faction=%d", f.Faction)
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:202</summary>

[Source branch](../../internal/app/world_packets.go#L202)

```go
if ev.Op == proto.AccountFaction && a.factionUI != nil {
		a.factionUI.Busy = false
	}
```

</details>

## Opcode 010a

**`0x010A` — CharacterActiveBuffs**

Sends the character's active buffs when joining the world.

Declarations: [packet.CharacterActiveBuffs](../../server/internal/packet/packet.go#L37), [proto.CharacterActiveBuffs](../../internal/proto/opcodes.go#L20).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildCharacterActiveBuffs (server/internal/world/skillcast.go)](../../server/internal/world/skillcast.go#L110)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L695), [confirmedBuffs (internal/app/buffs.go)](../../internal/app/buffs.go#L44)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharacterActiveBuffs — server/internal/world/skillcast.go</summary>

[Source definition](../../server/internal/world/skillcast.go#L110)

**Field operations in source order** — `w.U8(uint8(len(buffs)))` → `w.U32(b.ID)` → `w.U16(b.SkillID)` → `w.U8(b.SkillLevel)` → `w.U32(0)` → `w.U32(uint32(max(time.Until(b.EndsAt), 0) / time.Second))`.

```go
func buildCharacterActiveBuffs(buffs []ActiveBuff) []byte {
	w := packet.New(packet.CharacterActiveBuffs)
	buffs = buffs[:min(len(buffs), 255)]
	w.U8(uint8(len(buffs)))
	for _, b := range buffs {
		w.U32(b.ID)
		w.U16(b.SkillID)
		w.U8(b.SkillLevel)
		if b.MapCurse {
			w.U32(0)
		} else {
			w.U32(uint32(max(time.Until(b.EndsAt), 0) / time.Second))
		}
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeActiveBuffs — internal/proto/buffs.go</summary>

[Source definition](../../internal/proto/buffs.go#L14)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U16()` → `r.U8()` → `r.U32()`.

```go
func DecodeActiveBuffs(p []byte) (out []ActiveBuff, err error) {
	r := NewReader(p)
	n := int(r.U8())
	if n > r.Remaining()/11 {
		return nil, ErrShort
	}
	out = make([]ActiveBuff, n)
	for i := range out {
		out[i] = ActiveBuff{Instance: r.U32(), Skill: r.U16(), Level: r.U8(), Remaining: r.U32(), HasRemaining: true}
	}
	return out, r.Err()
}
```

```go
type ActiveBuff struct {
	Instance     uint32
	Skill        uint16
	Level        uint8
	Remaining    uint32
	HasRemaining bool
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:695</summary>

[Source branch](../../internal/game/state.go#L695)

```go
case proto.CharacterActiveBuffs:
		buffs, err := proto.DecodeActiveBuffs(p)
		if err != nil {
			return fail(err)
		}
		s.Buffs = nil
		for _, b := range buffs {
			if err := s.addBuff(b); err != nil {
				return fail(err)
			}
		}
```

</details>

<details><summary>confirmedBuffs — internal/app/buffs.go:44</summary>

[Source branch](../../internal/app/buffs.go#L44)

```go
if !exists || op == proto.CharacterActiveBuffs || op == proto.BuffAdd && b.Instance == a.state.LastBuff.Instance {
			def, _ := a.skillDefinition(b.Skill, b.Level)
			seconds := def.KeepSeconds()
			if b.HasRemaining {
				seconds = b.Remaining
			}
			badge = buffBadge{buff: b, def: def, until: a.clock + float64(seconds), timed: b.HasRemaining || seconds > 0, duration: max(seconds, def.KeepSeconds())}
		}
```

</details>

## Opcode 010b

**`0x010B` — CharacterSkillBar**

Loads the saved skill bar and accepts updates to its bindings.

Declarations: [packet.CharacterSkillBar](../../server/internal/packet/packet.go#L38), [proto.CharacterSkillBar](../../internal/proto/opcodes.go#L21).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L240)

**S→C serializers:** [buildCharacterSkillBar (server/internal/world/skills.go)](../../server/internal/world/skills.go#L65)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L811), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L283)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharacterSkillBar — server/internal/world/skills.go</summary>

[Source definition](../../server/internal/world/skills.go#L65)

**Field operations in source order** — `w.U8(uint8(len(valid)))` → `w.U8(q.QuickBar)` → `w.U8(q.QuickSlot)` → `w.U8(q.Bag)` → `w.U16(q.Number)`.

```go
func buildCharacterSkillBar(slots []db.QuickSlot) []byte {
	var valid []db.QuickSlot
	for _, q := range slots {
		if isValidQuickSlot(q) && len(valid) < maxQuickSlots {
			valid = append(valid, q)
		}
	}
	w := packet.New(packet.CharacterSkillBar)
	w.U8(uint8(len(valid)))
	for _, q := range valid {
		w.U8(q.QuickBar)
		w.U8(q.QuickSlot)
		w.U8(q.Bag)
		w.U16(q.Number)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>SkillBarPacket — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L50)

**Field operations in source order** — `w.U8(uint8(len(slots)))` → `w.U8(q.Bar)` → `w.U8(q.Slot)` → `w.U8(q.Bag)` → `w.U16(q.Number)`.

```go
func SkillBarPacket(slots []QuickSlot) ([]byte, error) {
	if len(slots) > 128 {
		return nil, fmt.Errorf("skill bar: too many slots")
	}
	w := NewWriter(CharacterSkillBar)
	w.U8(uint8(len(slots)))
	for _, q := range slots {
		if q.Bar >= 5 || q.Slot >= 10 || !((q.Bag <= 5 && q.Number < 24) || (q.Bag == 100 && q.Number > 0)) {
			return nil, fmt.Errorf("skill bar: invalid slot %+v", q)
		}
		w.U8(q.Bar)
		w.U8(q.Slot)
		w.U8(q.Bag)
		w.U16(q.Number)
	}
	return w.Bytes(), nil
}
```

```go
type QuickSlot struct {
	Bar, Slot, Bag uint8
	Number         uint16
}
```

</details>

<details><summary>DecodeQuickSlots — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L36)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U16()`.

```go
func DecodeQuickSlots(p []byte) ([]QuickSlot, error) {
	r := NewReader(p)
	n := int(r.U8())
	if n > r.Remaining()/5 {
		return nil, ErrShort
	}
	out := make([]QuickSlot, n)
	for i := range out {
		out[i] = QuickSlot{r.U8(), r.U8(), r.U8(), r.U16()}
	}
	return out, r.Err()
}
```

</details>

<details><summary>handleSkillBar — server/internal/world/skills.go</summary>

[Source definition](../../server/internal/world/skills.go#L104)

```go
func (s *Session) handleSkillBar(p []byte) {
	if s.char == nil {
		return
	}
	if len(p) < 3 || int(p[2]) > maxQuickSlots || len(p) != 3+int(p[2])*5 {
		return
	}
	slots := parseSkillBar(p)
	count := len(slots)
	slots = s.discardEmptyItemShortcuts(slots)
	changed := !slices.Equal(slots, s.quickSlots)
	if changed {
		if err := db.SaveQuickSlots(s.char.ID, slots); err != nil {
			s.log.Printf("GX Server World failed to save quick slots: %v", err)
			return
		}
		s.quickSlots = slots
	}
	// A bar edit can cross a depletion update in flight. Publish the saved
	// bar so the client converges on the last request in packet order.
	if changed || len(slots) != count {
		s.send(buildCharacterSkillBar(s.quickSlots), "0x010B saved shortcuts")
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:240</summary>

[Source branch](../../server/internal/world/dispatch.go#L240)

```go
case packet.CharacterSkillBar:
		s.handleSkillBar(p)
```

</details>

<details><summary>Apply — internal/game/state.go:811</summary>

[Source branch](../../internal/game/state.go#L811)

```go
case proto.CharacterSkillBar:
		slots, err := proto.DecodeQuickSlots(p)
		if err != nil {
			return fail(err)
		}
		s.QuickSlots = slots
		s.SkillBarReady = true
		ev.MapLoadAck = s.Phase == PhaseLoading
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:283</summary>

[Source branch](../../internal/app/world_packets.go#L283)

```go
if proto.Op(p) == proto.CharacterSkillBar && a.screen == screenWorld {
		a.reconcileLocalActions()
	}
```

</details>

## Opcode 010e

**`0x010E` — RenameCharacter**

Requests a character rename and reports the server's result.

Declarations: [packet.RenameCharacter](../../server/internal/packet/packet.go#L31), [proto.RenameCharacter](../../internal/proto/opcodes.go#L14).

Source notes: Request charId:u32, newName; response result:u8 with 1 = ok, 0 = fail.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L70)

**S→C serializers:** [buildRenameResult (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L63)

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildRenameResult — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L63)

**Field operations in source order** — `w.U8(result)`.

```go
func buildRenameResult(result uint8) []byte {
	w := packet.New(packet.RenameCharacter)
	w.U8(result)
	return w.MustFinish()
}
```

</details>

<details><summary>RenameCharacterPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L41)

**Field operations in source order** — `w.U32(id)` → `w.Fixed(name, 21, true)`.

```go
func RenameCharacterPacket(id uint32, name string) []byte {
	w := NewWriter(RenameCharacter)
	w.U32(id)
	w.Fixed(name, 21, true)
	return w.Bytes()
}
```

</details>

<details><summary>handleRename — server/internal/world/session.go</summary>

[Source definition](../../server/internal/world/session.go#L839)

**Field operations in source order** — `packet.U32(p[2:])`.

```go
func (s *Session) handleRename(p []byte) {
	if len(p) < 6 {
		return
	}
	id, _ := packet.U32(p[2:])
	name := packet.FixedText(p[6:])
	result := uint8(renameRejected)
	for i := range s.characters {
		c := &s.characters[i]
		if c.ID != id || !c.RenamePending || !validRename(name) {
			continue
		}
		taken, err := db.NameTaken(name)
		s.logErr("rename name check", err)
		if err != nil {
			break
		}
		if taken {
			result = renameNameUsed
			break
		}
		ok, err := db.RenameCharacter(s.accountID, id, c.Name, name)
		s.logErr("rename character", err)
		if ok {
			c.Name, c.RenamePending, result = name, false, renameOK
		}
	}
	s.log.Printf("GX Server World rename character id=%d name=%q result=%d", id, name, result)
	s.send(buildRenameResult(result), "0x010E rename character")
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:70</summary>

[Source branch](../../server/internal/world/dispatch.go#L70)

```go
case packet.RenameCharacter:
		s.handleRename(p)
```

</details>

## Opcode 010f

**`0x010F` — RestoreCharacter**

Requests restoration of a soft-deleted account character and reports the result.

Declarations: [packet.RestoreCharacter](../../server/internal/packet/packet.go#L29), [proto.RestoreCharacter](../../internal/proto/opcodes.go#L13).

Source notes: Same shape as DeleteCharacter.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L63)

**S→C serializers:** [buildCharResult (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L47)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1184), [sendAccountAction (internal/app/account_actions.go)](../../internal/app/account_actions.go#L33), [confirmedAccount (internal/app/account_actions.go)](../../internal/app/account_actions.go#L117)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharResult — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L47)

**Field operations in source order** — `w.U8(resultByte(ok))` → `w.U32(characterID)`.

```go
func buildCharResult(op packet.Opcode, ok bool, characterID uint32) []byte {
	w := packet.New(op)
	w.U8(resultByte(ok))
	w.U32(characterID)
	return w.MustFinish()
}
```

</details>

<details><summary>idPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L48)

**Field operations in source order** — `w.U32(id)`.

```go
func idPacket(op Opcode, id uint32) []byte {
	w := NewWriter(op)
	w.U32(id)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeIDResult — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L203)

**Field operations in source order** — `r.U8()` → `r.U32()`.

```go
func DecodeIDResult(p []byte) (m IDResult, err error) {
	r := NewReader(p)
	m.Result, m.ID = r.U8(), r.U32()
	return m, r.Err()
}
```

```go
type IDResult struct {
	Result uint8
	ID     uint32
}
```

</details>

<details><summary>RestoreCharacterPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L60)

```go
func RestoreCharacterPacket(id uint32) []byte { return idPacket(RestoreCharacter, id) }
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:63</summary>

[Source branch](../../server/internal/world/dispatch.go#L63)

```go
case packet.RestoreCharacter:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			ok, err := db.RestoreCharacter(s.accountID, id)
			s.logErr("restore character", err)
			s.send(buildCharResult(packet.RestoreCharacter, ok, id), "0x010F restore character")
		}
```

</details>

<details><summary>Apply — internal/game/state.go:1184</summary>

[Source branch](../../internal/game/state.go#L1184)

```go
case proto.DeleteCharacter, proto.RestoreCharacter:
		r, err := proto.DecodeIDResult(p)
		if err != nil {
			return fail(err)
		}
		if r.Result == 0 {
			for slot, ch := range s.Slots {
				if ch.ID == r.ID {
					ch.PendingDelete = op == proto.DeleteCharacter
					s.Slots[slot] = ch
				}
			}
		}
		ev.Text = fmt.Sprintf("result=%d id=%d", r.Result, r.ID)
```

</details>

<details><summary>sendAccountAction — internal/app/account_actions.go:33</summary>

[Source branch](../../internal/app/account_actions.go#L33)

```go
case proto.RestoreCharacter:
		packet = proto.RestoreCharacterPacket(id)
```

</details>

<details><summary>confirmedAccount — internal/app/account_actions.go:117</summary>

[Source branch](../../internal/app/account_actions.go#L117)

```go
if op == proto.RestoreCharacter {
		a.accountMessage.Open(a.tr(10094), false)
	}
```

</details>
