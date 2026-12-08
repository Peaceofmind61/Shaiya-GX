# Protocol: Player exchange and personal markets

> Generated from Go source by the local server reference tool.

GX secure exchange appends a revision and random token to trade updates and requires an offer proof for OK and Confirm. Both participants and the server must run compatible versions; see [the persistence audit](../../server/docs/persistence-audit.md#atomic-player-exchanges) for validation and replay behavior.

[Game packets](game-packets.md) · [All opcodes](server-opcodes.md) · [Wire conventions](server-protocol.md) · [Server architecture](server-architecture.md)

Client codecs operate on opcode + body; server packet.Writer emits length + opcode + body. Excerpts preserve the respective construction API. Go wire methods specify widths, not host struct alignment. `Count` is special: see the stack-width compatibility rules. Loops, conditions, helper calls and fixed string sizes are significant; do not flatten them into a single fixed-size struct.

## On this page

| Opcode | Source name |
|---|---|
| [`0x0A01`](#opcode-0a01) | ExchangeRequest |
| [`0x0A02`](#opcode-0a02) | ExchangeAnswer |
| [`0x0A03`](#opcode-0a03) | ExchangeStart |
| [`0x0A04`](#opcode-0a04) | ExchangeEnd |
| [`0x0A05`](#opcode-0a05) | ExchangeReady |
| [`0x0A06`](#opcode-0a06) | ExchangeAdd |
| [`0x0A07`](#opcode-0a07) | ExchangeRemove |
| [`0x0A08`](#opcode-0a08) | ExchangeAddMoney |
| [`0x0A09`](#opcode-0a09) | ExchangeAddDest |
| [`0x0A0A`](#opcode-0a0a) | ExchangeConfirm |
| [`0x2301`](#opcode-2301) | MyShopBegin |
| [`0x2302`](#opcode-2302) | MyShopCancel |
| [`0x2303`](#opcode-2303) | MyShopOpen |
| [`0x2304`](#opcode-2304) | MyShopStop |
| [`0x2305`](#opcode-2305) | MyShopAdd |
| [`0x2306`](#opcode-2306) | MyShopRemove |
| [`0x2307`](#opcode-2307) | MyShopPrice |
| [`0x2308`](#opcode-2308) | MyShopSold |
| [`0x2309`](#opcode-2309) | MyShopEnter |
| [`0x230A`](#opcode-230a) | MyShopLeave |
| [`0x230B`](#opcode-230b) | MyShopList |
| [`0x230C`](#opcode-230c) | MyShopClosed |
| [`0x230D`](#opcode-230d) | MyShopBuy |
| [`0x230E`](#opcode-230e) | MyShopStock |

## Opcode 0a01

**`0x0A01` — ExchangeRequest**

Requests player trade and forwards the invitation to the recipient.

Declarations: [packet.ExchangeRequest](../../server/internal/packet/packet.go#L228), [proto.ExchangeRequest](../../internal/proto/opcodes.go#L215).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L181)

**S→C serializers:** [handleTradeRequest (server/internal/world/trade.go)](../../server/internal/world/trade.go#L175)

**Client receive paths:** [applyExchange (internal/game/exchange.go)](../../internal/game/exchange.go#L37), [Apply (internal/game/state.go)](../../internal/game/state.go#L648)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handleTradeRequest — server/internal/world/trade.go</summary>

[Source definition](../../server/internal/world/trade.go#L175)

**Field operations in source order** — `w.U32(me.CharacterID)`.

```go
func (s *Session) handleTradeRequest(target uint32) {
	me := s.player
	if me == nil || target == me.CharacterID || tradeFor(me.CharacterID) != nil {
		return
	}
	// CUser::PacketExchange 0x0A01: a user of the same zone and country
	// that is not trading.
	other := FindPlayerByID(target)
	if other == nil || !tradePeersEligible(me, other) || tradeFor(target) != nil {
		return
	}
	tradeMu.Lock()
	reciprocal := tradeRequests[target] == me.CharacterID
	if reciprocal {
		delete(tradeRequests, target)
		delete(tradeRequests, me.CharacterID)
	} else {
		// A legacy answer carries no requester ID. Keep at most one
		// outstanding invitation per recipient so it has a single meaning.
		for _, recipient := range tradeRequests {
			if recipient == target {
				tradeMu.Unlock()
				me.Send(tradePacket(packet.ExchangeAnswer, 1), "0x0A02 exchange invitation pending")
				return
			}
		}
		tradeRequests[me.CharacterID] = target
	}
	tradeMu.Unlock()
	if reciprocal {
		startTrade(me, other)
		return
	}
	w := packet.New(packet.ExchangeRequest)
	w.U32(me.CharacterID)
	other.Send(w.MustFinish(), "0x0A01 exchange request")
}
```

</details>

<details><summary>ExchangeRequestPacket — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L64)

**Field operations in source order** — `w.U32(id)`.

```go
func ExchangeRequestPacket(id uint32) []byte {
	w := NewWriter(ExchangeRequest)
	w.U32(id)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeExchangeID — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L24)

**Field operations in source order** — `r.U32()`.

```go
func DecodeExchangeID(p []byte) (uint32, error) { r := NewReader(p); id := r.U32(); return id, r.Err() }
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:181</summary>

[Source branch](../../server/internal/world/dispatch.go#L181)

```go
case packet.ExchangeRequest:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.handleTradeRequest(id)
		}
```

</details>

<details><summary>applyExchange — internal/game/exchange.go:37</summary>

[Source branch](../../internal/game/exchange.go#L37)

```go
case proto.ExchangeRequest:
		id, err := proto.DecodeExchangeID(p)
		if err != nil {
			return err
		}
		x.InviteID = id
		x.InviteSerial++
```

</details>

<details><summary>Apply — internal/game/state.go:648</summary>

[Source branch](../../internal/game/state.go#L648)

```go
case proto.ExchangeRequest, proto.ExchangeAnswer, proto.ExchangeStart, proto.ExchangeEnd, proto.ExchangeReady, proto.ExchangeAdd, proto.ExchangeAddDest, proto.ExchangeAddMoney, proto.ExchangeConfirm:
		if err := s.applyExchange(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0a02

**`0x0A02` — ExchangeAnswer**

Answers the trade invitation and reports the decision.

Declarations: [packet.ExchangeAnswer](../../server/internal/packet/packet.go#L229), [proto.ExchangeAnswer](../../internal/proto/opcodes.go#L216).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L186)

**S→C serializers:** [tradePacket (server/internal/world/trade.go)](../../server/internal/world/trade.go#L80)

**Client receive paths:** [applyExchange (internal/game/exchange.go)](../../internal/game/exchange.go#L44), [Apply (internal/game/state.go)](../../internal/game/state.go#L648)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>tradePacket — server/internal/world/trade.go</summary>

[Source definition](../../server/internal/world/trade.go#L80)

**Field operations in source order** — `w.Bytes(b)`.

```go
func tradePacket(op packet.Opcode, b ...byte) []byte {
	w := packet.New(op)
	w.Bytes(b)
	return w.MustFinish()
}
```

</details>

<details><summary>ExchangeAnswerPacket — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L69)

**Field operations in source order** — `w.U8(0)` → `w.U8(1)`.

```go
func ExchangeAnswerPacket(accept bool) []byte {
	w := NewWriter(ExchangeAnswer)
	if accept {
		w.U8(0)
	} else {
		w.U8(1)
	}
	return w.Bytes()
}
```

</details>

<details><summary>DecodeExchangeByte — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L31)

**Field operations in source order** — `r.U8()`.

```go
func DecodeExchangeByte(p []byte) (uint8, error) { r := NewReader(p); v := r.U8(); return v, r.Err() }
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:186</summary>

[Source branch](../../server/internal/world/dispatch.go#L186)

```go
case packet.ExchangeAnswer:
		if len(p) >= 3 {
			s.handleTradeAnswer(p[2] == 0)
		}
```

</details>

<details><summary>applyExchange — internal/game/exchange.go:44</summary>

[Source branch](../../internal/game/exchange.go#L44)

```go
case proto.ExchangeAnswer:
		value, err := proto.DecodeExchangeByte(p)
		if err != nil {
			return err
		}
		x.Answer = value
		x.AnswerSerial++
```

</details>

<details><summary>Apply — internal/game/state.go:648</summary>

[Source branch](../../internal/game/state.go#L648)

```go
case proto.ExchangeRequest, proto.ExchangeAnswer, proto.ExchangeStart, proto.ExchangeEnd, proto.ExchangeReady, proto.ExchangeAdd, proto.ExchangeAddDest, proto.ExchangeAddMoney, proto.ExchangeConfirm:
		if err := s.applyExchange(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0a03

**`0x0A03` — ExchangeStart**

Opens the trade window once both participants enter the exchange.

Declarations: [packet.ExchangeStart](../../server/internal/packet/packet.go#L230), [proto.ExchangeStart](../../internal/proto/opcodes.go#L217).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildTradeStart (server/internal/world/trade.go)](../../server/internal/world/trade.go#L142)

**Client receive paths:** [applyExchange (internal/game/exchange.go)](../../internal/game/exchange.go#L51), [Apply (internal/game/state.go)](../../internal/game/state.go#L648), [confirmedExchange (internal/app/exchange_edit.go)](../../internal/app/exchange_edit.go#L27)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildTradeStart — server/internal/world/trade.go</summary>

[Source definition](../../server/internal/world/trade.go#L142)

**Field operations in source order** — `w.U32(partner)` → `w.U8(0)`.

```go
func buildTradeStart(partner uint32) []byte {
	w := packet.New(packet.ExchangeStart)
	w.U32(partner)
	w.U8(0)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeExchangeStart — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L25)

**Field operations in source order** — `r.U32()` → `r.U8()`.

```go
func DecodeExchangeStart(p []byte) (id uint32, result uint8, err error) {
	r := NewReader(p)
	id = r.U32()
	result = r.U8()
	return id, result, r.Err()
}
```

</details>

### Dispatch and client processing

<details><summary>applyExchange — internal/game/exchange.go:51</summary>

[Source branch](../../internal/game/exchange.go#L51)

```go
case proto.ExchangeStart:
		id, result, err := proto.DecodeExchangeStart(p)
		if err != nil {
			return err
		}
		if result != 0 {
			return fmt.Errorf("exchange start result %d", result)
		}
		inviteSerial, answerSerial, endSerial := x.InviteSerial, x.AnswerSerial, x.EndSerial
		*x = ExchangeState{Active: true, PartnerID: id, InviteSerial: inviteSerial, AnswerSerial: answerSerial, EndSerial: endSerial}
```

</details>

<details><summary>Apply — internal/game/state.go:648</summary>

[Source branch](../../internal/game/state.go#L648)

```go
case proto.ExchangeRequest, proto.ExchangeAnswer, proto.ExchangeStart, proto.ExchangeEnd, proto.ExchangeReady, proto.ExchangeAdd, proto.ExchangeAddDest, proto.ExchangeAddMoney, proto.ExchangeConfirm:
		if err := s.applyExchange(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedExchange — internal/app/exchange_edit.go:27</summary>

[Source branch](../../internal/app/exchange_edit.go#L27)

```go
case proto.ExchangeStart:
		if x.Active {
			a.inventory.open = true
			a.inventory.bag = max(a.inventory.bag, 1)
			a.skills.open = false
			a.status.open = false
		}
```

</details>

## Opcode 0a04

**`0x0A04` — ExchangeEnd**

Closes the trade window with the server's exchange outcome.

Declarations: [packet.ExchangeEnd](../../server/internal/packet/packet.go#L231), [proto.ExchangeEnd](../../internal/proto/opcodes.go#L218).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [tradePacket (server/internal/world/trade.go)](../../server/internal/world/trade.go#L80)

**Client receive paths:** [applyExchange (internal/game/exchange.go)](../../internal/game/exchange.go#L61), [Apply (internal/game/state.go)](../../internal/game/state.go#L648), [confirmedExchange (internal/app/exchange_edit.go)](../../internal/app/exchange_edit.go#L34)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>tradePacket — server/internal/world/trade.go</summary>

[Source definition](../../server/internal/world/trade.go#L80)

**Field operations in source order** — `w.Bytes(b)`.

```go
func tradePacket(op packet.Opcode, b ...byte) []byte {
	w := packet.New(op)
	w.Bytes(b)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeExchangeByte — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L31)

**Field operations in source order** — `r.U8()`.

```go
func DecodeExchangeByte(p []byte) (uint8, error) { r := NewReader(p); v := r.U8(); return v, r.Err() }
```

</details>

### Dispatch and client processing

<details><summary>applyExchange — internal/game/exchange.go:61</summary>

[Source branch](../../internal/game/exchange.go#L61)

```go
case proto.ExchangeEnd:
		value, err := proto.DecodeExchangeByte(p)
		if err != nil {
			return err
		}
		x.Active = false
		x.EndResult = value
		x.EndSerial++
		x.Own = [proto.ExchangeSlots]ExchangeOwnOffer{}
		x.Other = [proto.ExchangeSlots]proto.ExchangeItem{}
		x.OwnMoney, x.OtherMoney = 0, 0
		x.OwnReady, x.OtherReady, x.OwnConfirmed, x.OtherConfirmed = false, false, false, false
		x.PendingRemove = [proto.ExchangeSlots]bool{}
```

</details>

<details><summary>Apply — internal/game/state.go:648</summary>

[Source branch](../../internal/game/state.go#L648)

```go
case proto.ExchangeRequest, proto.ExchangeAnswer, proto.ExchangeStart, proto.ExchangeEnd, proto.ExchangeReady, proto.ExchangeAdd, proto.ExchangeAddDest, proto.ExchangeAddMoney, proto.ExchangeConfirm:
		if err := s.applyExchange(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedExchange — internal/app/exchange_edit.go:34</summary>

[Source branch](../../internal/app/exchange_edit.go#L34)

```go
case proto.ExchangeEnd:
		v.quantity = nil
		v.moneyOpen = false
		v.mutation = 0
		v.cancelSent = false
```

</details>

## Opcode 0a05

**`0x0A05` — ExchangeReady**

Updates readiness in the exchange window.

Declarations: [packet.ExchangeReady](../../server/internal/packet/packet.go#L232), [proto.ExchangeReady](../../internal/proto/opcodes.go#L219).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L190)

**S→C serializers:** [tradePacket (server/internal/world/trade.go)](../../server/internal/world/trade.go#L80)

**Client receive paths:** [applyExchange (internal/game/exchange.go)](../../internal/game/exchange.go#L74), [Apply (internal/game/state.go)](../../internal/game/state.go#L648), [confirmedExchange (internal/app/exchange_edit.go)](../../internal/app/exchange_edit.go#L23)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>tradePacket — server/internal/world/trade.go</summary>

[Source definition](../../server/internal/world/trade.go#L80)

**Field operations in source order** — `w.Bytes(b)`.

```go
func tradePacket(op packet.Opcode, b ...byte) []byte {
	w := packet.New(op)
	w.Bytes(b)
	return w.MustFinish()
}
```

</details>

<details><summary>ExchangeReadyPacket — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L78)

**Field operations in source order** — `w.U8(value)`.

```go
func ExchangeReadyPacket(value uint8) []byte {
	w := NewWriter(ExchangeReady)
	w.U8(value)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeExchangeUpdate — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L32)

**Field operations in source order** — `r.U8()` → `r.U8()`.

```go
func DecodeExchangeUpdate(p []byte) (u ExchangeUpdate, err error) {
	r := NewReader(p)
	u = ExchangeUpdate{r.U8(), r.U8()}
	return u, r.Err()
}
```

```go
type ExchangeUpdate struct{ Kind, Value uint8 }
```

</details>

<details><summary>Op — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L161)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func Op(payload []byte) Opcode {
	if len(payload) < 2 {
		return 0
	}
	return Opcode(itemstack.Base(binary.LittleEndian.Uint16(payload)))
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:190</summary>

[Source branch](../../server/internal/world/dispatch.go#L190)

```go
case packet.ExchangeReady:
		if len(p) >= 3 {
			s.handleTradeReady(p[2])
		}
```

</details>

<details><summary>applyExchange — internal/game/exchange.go:74</summary>

[Source branch](../../internal/game/exchange.go#L74)

```go
case proto.ExchangeReady, proto.ExchangeConfirm:
		v, err := proto.DecodeExchangeUpdate(p)
		if err != nil {
			return err
		}
		if v.Kind < 1 || v.Kind > 3 || v.Value > 1 {
			return fmt.Errorf("invalid exchange update %d/%d", v.Kind, v.Value)
		}
		if proto.Op(p) == proto.ExchangeReady {
			if v.Kind&1 != 0 {
				x.OwnReady = v.Value == 0
			}
			if v.Kind&2 != 0 {
				x.OtherReady = v.Value == 0
			}
		} else {
			if v.Kind&1 != 0 {
				x.OwnConfirmed = v.Value != 0
			}
			if v.Kind&2 != 0 {
				x.OtherConfirmed = v.Value != 0
			}
		}
```

</details>

<details><summary>Apply — internal/game/state.go:648</summary>

[Source branch](../../internal/game/state.go#L648)

```go
case proto.ExchangeRequest, proto.ExchangeAnswer, proto.ExchangeStart, proto.ExchangeEnd, proto.ExchangeReady, proto.ExchangeAdd, proto.ExchangeAddDest, proto.ExchangeAddMoney, proto.ExchangeConfirm:
		if err := s.applyExchange(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedExchange — internal/app/exchange_edit.go:23</summary>

[Source branch](../../internal/app/exchange_edit.go#L23)

```go
case proto.ExchangeReady:
		if update, err := proto.DecodeExchangeUpdate(p); err == nil && update.Kind == 3 && update.Value != 0 {
			v.pending = false
		}
```

</details>

## Opcode 0a06

**`0x0A06` — ExchangeAdd**

Offers an inventory item for exchange and acknowledges the local offer.

Declarations: [packet.ExchangeAdd](../../server/internal/packet/packet.go#L233), [proto.ExchangeAdd](../../internal/proto/opcodes.go#L220).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L194)

**S→C serializers:** [handleTradeAdd (server/internal/world/trade.go)](../../server/internal/world/trade.go#L289)

**Client receive paths:** [applyExchange (internal/game/exchange.go)](../../internal/game/exchange.go#L110), [Apply (internal/game/state.go)](../../internal/game/state.go#L648), [confirmedExchange (internal/app/exchange_edit.go)](../../internal/app/exchange_edit.go#L39)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handleTradeAdd — server/internal/world/trade.go</summary>

[Source definition](../../server/internal/world/trade.go#L289)

**Field operations in source order** — `w.U8(bag)` → `w.U8(slot)` → `w.Count(n)` → `w.U8(dest)`.

```go
func (s *Session) handleTradeAdd(bag, slot uint8, count uint16, dest uint8) {
	if dest >= tradeSlots || bag == 0 || !isValidItemPosition(bag, slot) {
		return
	}
	i := findItem(s.items, bag, slot)
	if i < 0 {
		return
	}
	// 0x0A06: count 1..stack, not a quest item (real type 27), not offered
	// twice.
	it := s.items[i]
	if count == 0 || count > it.Count || realType(it.Type) == 27 {
		return
	}
	if t := tradeFor(s.char.ID); t != nil {
		if off := t.offer(s.char.ID); off != nil {
			for _, x := range off.items {
				if x != nil && x.Item.UID == it.UID {
					return
				}
			}
		}
	}
	n := count
	o := &offeredItem{Item: it, Count: n}
	_, partner, ok := s.mutateOffer(func(off *tradeOffer) { off.items[dest] = o })
	if !ok {
		return
	}
	w := packet.New(packet.ExchangeAdd)
	w.U8(bag)
	w.U8(slot)
	w.Count(n)
	w.U8(dest)
	s.send(w.MustFinish(), "0x0A06 exchange add (self)")
	if partner != nil {
		partner.Send(buildTradeAddDest(dest, o), "0x0A09 exchange add dest")
	}
}
```

</details>

<details><summary>ExchangeAddPacket — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L83)

**Field operations in source order** — `w.Raw([]byte{bag, slot})` → `w.Count(count)` → `w.U8(dest)`.

```go
func ExchangeAddPacket(bag, slot uint8, count uint16, dest uint8) []byte {
	w := NewWriter(ExchangeAdd)
	w.Raw([]byte{bag, slot})
	w.Count(count)
	w.U8(dest)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeExchangeOwnItem — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L42)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.Count()` → `r.U8()`.

```go
func DecodeExchangeOwnItem(p []byte) (item ExchangeOwnItem, err error) {
	r := NewReader(p)
	item = ExchangeOwnItem{Bag: r.U8(), Slot: r.U8(), Count: r.Count(), Destination: r.U8()}
	if err = r.Err(); err == nil && item.Destination >= ExchangeSlots {
		err = fmt.Errorf("exchange: invalid slot %d", item.Destination)
	}
	return
}
```

```go
type ExchangeOwnItem struct {
	Bag, Slot, Destination uint8
	Count                  uint16
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:194</summary>

[Source branch](../../server/internal/world/dispatch.go#L194)

```go
case packet.ExchangeAdd:
		if len(p) >= 6 {
			r := packet.NewReader(p)
			bag, slot, count, dest := r.U8(), r.U8(), r.Count(), r.U8()
			if r.Err() == nil {
				s.handleTradeAdd(bag, slot, count, dest)
			}
		}
```

</details>

<details><summary>applyExchange — internal/game/exchange.go:110</summary>

[Source branch](../../internal/game/exchange.go#L110)

```go
case proto.ExchangeAdd:
		v, err := proto.DecodeExchangeOwnItem(p)
		if err != nil {
			return err
		}
		it, ok := s.Inventory[[2]uint8{v.Bag, v.Slot}]
		if !ok {
			return fmt.Errorf("exchange offered unknown item %d/%d", v.Bag, v.Slot)
		}
		x.Own[v.Destination] = ExchangeOwnOffer{Source: [2]uint8{v.Bag, v.Slot}, Item: proto.ExchangeItem{Type: it.Type, TypeID: it.TypeID, Count: v.Count, Quality: it.Quality, Gems: it.Gems, Craft: it.Craft}}
```

</details>

<details><summary>Apply — internal/game/state.go:648</summary>

[Source branch](../../internal/game/state.go#L648)

```go
case proto.ExchangeRequest, proto.ExchangeAnswer, proto.ExchangeStart, proto.ExchangeEnd, proto.ExchangeReady, proto.ExchangeAdd, proto.ExchangeAddDest, proto.ExchangeAddMoney, proto.ExchangeConfirm:
		if err := s.applyExchange(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedExchange — internal/app/exchange_edit.go:39</summary>

[Source branch](../../internal/app/exchange_edit.go#L39)

```go
case proto.ExchangeAdd:
		if offer, err := proto.DecodeExchangeOwnItem(p); err == nil && v.mutation == 1 && offer.Destination == v.slot {
			v.mutation = 0
		}
```

</details>

## Opcode 0a07

**`0x0A07` — ExchangeRemove**

Requests removal of an item from the exchange offer.

Declarations: [packet.ExchangeRemove](../../server/internal/packet/packet.go#L234), [proto.ExchangeRemove](../../internal/proto/opcodes.go#L221).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L202)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>ExchangeRemovePacket — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L90)

**Field operations in source order** — `w.U8(slot)`.

```go
func ExchangeRemovePacket(slot uint8) []byte {
	w := NewWriter(ExchangeRemove)
	w.U8(slot)
	return w.Bytes()
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:202</summary>

[Source branch](../../server/internal/world/dispatch.go#L202)

```go
case packet.ExchangeRemove:
		if len(p) >= 3 {
			s.handleTradeRemove(p[2])
		}
```

</details>

## Opcode 0a08

**`0x0A08` — ExchangeAddMoney**

Changes the amount of money offered in an exchange and reports the change.

Declarations: [packet.ExchangeAddMoney](../../server/internal/packet/packet.go#L235), [proto.ExchangeAddMoney](../../internal/proto/opcodes.go#L222).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L206)

**S→C serializers:** [buildTradeMoney (server/internal/world/trade.go)](../../server/internal/world/trade.go#L343)

**Client receive paths:** [applyExchange (internal/game/exchange.go)](../../internal/game/exchange.go#L97), [Apply (internal/game/state.go)](../../internal/game/state.go#L648), [confirmedExchange (internal/app/exchange_edit.go)](../../internal/app/exchange_edit.go#L47)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildTradeMoney — server/internal/world/trade.go</summary>

[Source definition](../../server/internal/world/trade.go#L343)

**Field operations in source order** — `w.U8(kind)` → `w.U32(money)`.

```go
func buildTradeMoney(kind uint8, money uint32) []byte {
	w := packet.New(packet.ExchangeAddMoney)
	w.U8(kind)
	w.U32(money)
	return w.MustFinish()
}
```

</details>

<details><summary>ExchangeMoneyPacket — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L95)

**Field operations in source order** — `w.U32(money)`.

```go
func ExchangeMoneyPacket(money uint32) []byte {
	w := NewWriter(ExchangeAddMoney)
	w.U32(money)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeExchangeMoney — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L37)

**Field operations in source order** — `r.U8()` → `r.U32()`.

```go
func DecodeExchangeMoney(p []byte) (m ExchangeMoneyUpdate, err error) {
	r := NewReader(p)
	m = ExchangeMoneyUpdate{r.U8(), r.U32()}
	return m, r.Err()
}
```

```go
type ExchangeMoneyUpdate struct {
	Kind  uint8
	Money uint32
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:206</summary>

[Source branch](../../server/internal/world/dispatch.go#L206)

```go
case packet.ExchangeAddMoney:
		if len(p) >= 6 {
			v, _ := packet.U32(p[2:])
			s.handleTradeMoney(v)
		}
```

</details>

<details><summary>applyExchange — internal/game/exchange.go:97</summary>

[Source branch](../../internal/game/exchange.go#L97)

```go
case proto.ExchangeAddMoney:
		v, err := proto.DecodeExchangeMoney(p)
		if err != nil {
			return err
		}
		switch v.Kind {
		case 1:
			x.OwnMoney = v.Money
		case 2:
			x.OtherMoney = v.Money
		default:
			return fmt.Errorf("invalid exchange money side %d", v.Kind)
		}
```

</details>

<details><summary>Apply — internal/game/state.go:648</summary>

[Source branch](../../internal/game/state.go#L648)

```go
case proto.ExchangeRequest, proto.ExchangeAnswer, proto.ExchangeStart, proto.ExchangeEnd, proto.ExchangeReady, proto.ExchangeAdd, proto.ExchangeAddDest, proto.ExchangeAddMoney, proto.ExchangeConfirm:
		if err := s.applyExchange(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedExchange — internal/app/exchange_edit.go:47</summary>

[Source branch](../../internal/app/exchange_edit.go#L47)

```go
case proto.ExchangeAddMoney:
		if money, err := proto.DecodeExchangeMoney(p); err == nil && v.mutation == 3 && money.Kind == 1 {
			v.mutation = 0
		}
```

</details>

## Opcode 0a09

**`0x0A09` — ExchangeAddDest**

Shows an inventory item offered by the other participant.

Declarations: [packet.ExchangeAddDest](../../server/internal/packet/packet.go#L236), [proto.ExchangeAddDest](../../internal/proto/opcodes.go#L223).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildTradeAddDest (server/internal/world/trade.go)](../../server/internal/world/trade.go#L260)

**Client receive paths:** [applyExchange (internal/game/exchange.go)](../../internal/game/exchange.go#L120), [Apply (internal/game/state.go)](../../internal/game/state.go#L648), [confirmedExchange (internal/app/exchange_edit.go)](../../internal/app/exchange_edit.go#L43)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildTradeAddDest — server/internal/world/trade.go</summary>

[Source definition](../../server/internal/world/trade.go#L260)

**Field operations in source order** — `w.U8(slot)`.

```go
func buildTradeAddDest(slot uint8, o *offeredItem) []byte {
	w := packet.New(packet.ExchangeAddDest)
	w.U8(slot)
	writeOffered(w, o)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeExchangePartnerItem — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L50)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()` → `r.Count()` → `r.U16()` → `r.U8()` → `r.Fixed(21)`.

```go
func DecodeExchangePartnerItem(p []byte) (slot uint8, item ExchangeItem, err error) {
	r := NewReader(p)
	slot = r.U8()
	item.Type, item.TypeID, item.Count = r.U8(), r.U8(), r.Count()
	item.Quality = r.U16()
	for i := range item.Gems {
		item.Gems[i] = r.U8()
	}
	item.Craft = r.Fixed(21)
	if err = r.Err(); err == nil && slot >= ExchangeSlots {
		err = fmt.Errorf("exchange: invalid slot %d", slot)
	}
	return
}
```

```go
type ExchangeItem struct {
	Type, TypeID uint8
	Count        uint16
	Quality      uint16
	Gems         [6]uint8
	Craft        string
}
```

</details>

### Dispatch and client processing

<details><summary>applyExchange — internal/game/exchange.go:120</summary>

[Source branch](../../internal/game/exchange.go#L120)

```go
case proto.ExchangeAddDest:
		slot, it, err := proto.DecodeExchangePartnerItem(p)
		if err != nil {
			return err
		}
		if it.Type == 0 && x.PendingRemove[slot] && x.Other[slot].Type != 0 {
			// The packet does not identify which player removed the item.
			// Preserve both offers and cancel instead of guessing.
			x.Desync = true
		} else if it.Type == 0 && x.PendingRemove[slot] {
			x.Own[slot] = ExchangeOwnOffer{}
			x.PendingRemove[slot] = false
		} else {
			x.Other[slot] = it
		}
```

</details>

<details><summary>Apply — internal/game/state.go:648</summary>

[Source branch](../../internal/game/state.go#L648)

```go
case proto.ExchangeRequest, proto.ExchangeAnswer, proto.ExchangeStart, proto.ExchangeEnd, proto.ExchangeReady, proto.ExchangeAdd, proto.ExchangeAddDest, proto.ExchangeAddMoney, proto.ExchangeConfirm:
		if err := s.applyExchange(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedExchange — internal/app/exchange_edit.go:43</summary>

[Source branch](../../internal/app/exchange_edit.go#L43)

```go
case proto.ExchangeAddDest:
		if slot, _, err := proto.DecodeExchangePartnerItem(p); err == nil && v.mutation == 2 && slot == v.slot && !x.PendingRemove[slot] {
			v.mutation = 0
		}
```

</details>

## Opcode 0a0a

**`0x0A0A` — ExchangeConfirm**

Confirms the current exchange terms. The server finalizes the exchange when the required confirmations and validation succeed.

Declarations: [packet.ExchangeConfirm](../../server/internal/packet/packet.go#L237), [proto.ExchangeConfirm](../../internal/proto/opcodes.go#L224).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L211)

**S→C serializers:** [tradePacket (server/internal/world/trade.go)](../../server/internal/world/trade.go#L80)

**Client receive paths:** [applyExchange (internal/game/exchange.go)](../../internal/game/exchange.go#L74), [Apply (internal/game/state.go)](../../internal/game/state.go#L648)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>tradePacket — server/internal/world/trade.go</summary>

[Source definition](../../server/internal/world/trade.go#L80)

**Field operations in source order** — `w.Bytes(b)`.

```go
func tradePacket(op packet.Opcode, b ...byte) []byte {
	w := packet.New(op)
	w.Bytes(b)
	return w.MustFinish()
}
```

</details>

<details><summary>ExchangeConfirmPacket — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L100)

**Field operations in source order** — `w.U8(1)` → `w.U8(0)`.

```go
func ExchangeConfirmPacket(confirm bool) []byte {
	w := NewWriter(ExchangeConfirm)
	if confirm {
		w.U8(1)
	} else {
		w.U8(0)
	}
	return w.Bytes()
}
```

</details>

<details><summary>DecodeExchangeUpdate — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L32)

**Field operations in source order** — `r.U8()` → `r.U8()`.

```go
func DecodeExchangeUpdate(p []byte) (u ExchangeUpdate, err error) {
	r := NewReader(p)
	u = ExchangeUpdate{r.U8(), r.U8()}
	return u, r.Err()
}
```

```go
type ExchangeUpdate struct{ Kind, Value uint8 }
```

</details>

<details><summary>Op — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L161)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func Op(payload []byte) Opcode {
	if len(payload) < 2 {
		return 0
	}
	return Opcode(itemstack.Base(binary.LittleEndian.Uint16(payload)))
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:211</summary>

[Source branch](../../server/internal/world/dispatch.go#L211)

```go
case packet.ExchangeConfirm:
		if len(p) >= 3 {
			s.handleTradeConfirm(p[2] != 0)
		}
```

</details>

<details><summary>applyExchange — internal/game/exchange.go:74</summary>

[Source branch](../../internal/game/exchange.go#L74)

```go
case proto.ExchangeReady, proto.ExchangeConfirm:
		v, err := proto.DecodeExchangeUpdate(p)
		if err != nil {
			return err
		}
		if v.Kind < 1 || v.Kind > 3 || v.Value > 1 {
			return fmt.Errorf("invalid exchange update %d/%d", v.Kind, v.Value)
		}
		if proto.Op(p) == proto.ExchangeReady {
			if v.Kind&1 != 0 {
				x.OwnReady = v.Value == 0
			}
			if v.Kind&2 != 0 {
				x.OtherReady = v.Value == 0
			}
		} else {
			if v.Kind&1 != 0 {
				x.OwnConfirmed = v.Value != 0
			}
			if v.Kind&2 != 0 {
				x.OtherConfirmed = v.Value != 0
			}
		}
```

</details>

<details><summary>Apply — internal/game/state.go:648</summary>

[Source branch](../../internal/game/state.go#L648)

```go
case proto.ExchangeRequest, proto.ExchangeAnswer, proto.ExchangeStart, proto.ExchangeEnd, proto.ExchangeReady, proto.ExchangeAdd, proto.ExchangeAddDest, proto.ExchangeAddMoney, proto.ExchangeConfirm:
		if err := s.applyExchange(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 2301

**`0x2301` — MyShopBegin**

Requests preparation of a personal shop and reports the transition.

Declarations: [proto.MyShopBegin](../../internal/proto/myshop.go#L12).

Source notes: Personal markets (setup market): the request and reply opcodes of CUser::PacketMyShop (0x2301-0x230e) and the bubble broadcast 0x0523. setup; the reply carries a result

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L177), [handleMyShop (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L203)

**S→C serializers:** [shopAck (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L95)

**Client receive paths:** [applyMyShop (internal/game/myshop.go)](../../internal/game/myshop.go#L39), [Apply (internal/game/state.go)](../../internal/game/state.go#L640), [confirmedPersonalMarket (internal/app/personal_market.go)](../../internal/app/personal_market.go#L101)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>shopAck — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L95)

```go
func shopAck(op packet.Opcode, body func(w *packet.Writer)) []byte {
	w := packet.New(op)
	if body != nil {
		body(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>setupPersonalMarket — internal/app/personal_market.go</summary>

[Source definition](../../internal/app/personal_market.go#L54)

```go
func (a *App) setupPersonalMarket() {
	if a.personalMarketUI == nil || a.state.Exchange.Active || a.state.ShopView.Open {
		return
	}
	if a.state.MyShop.Phase == proto.MyShopInactive {
		a.sendPersonalMarket(proto.NewWriter(proto.MyShopBegin).Bytes())
	} else {
		a.inventory.open = true
	}
}
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L198)

**Field operations in source order** — `w.U8(uint8(result))` → `packet.U32(p[5:])` → `w.U8(idx)` → `w.U8(bag)` → `w.U8(slot)` → `w.U32(price)` → `w.U8(p[2])` → `packet.U32(p[3:])` → `w.U8(p[2])` → `w.U32(price)` → `packet.U32(p[2:])`.

```go
func (s *Session) handleMyShop(op packet.Opcode, p []byte) {
	if s.char == nil || s.player == nil {
		return
	}
	switch op {
	case opMyShopBegin:
		if s.shop.status != myShopStatusNone {
			s.endMyShop() // starting again discards the previous market
		}
		result := s.canOpenMyShop()
		s.send(shopAck(opMyShopBegin, func(w *packet.Writer) { w.U8(uint8(result)) }), "0x2301 market setup")
		if result == myShopBeginOK {
			s.closeMyShopView()
			s.shop = myShop{status: myShopStatusSetup}
			// The seller sits as soon as the setup starts.
			s.cancelMove()
			if !s.player.IsSitting() {
				s.player.SetSitting(true)
				s.broadcastNear(buildCharacterMotion(s.char.ID, MotionSitDown), "0x0506 market sit", true)
			}
		}
	case opMyShopCancel:
		s.endMyShop()
	case opMyShopOpen:
		s.openMyShop(p)
	case opMyShopStop:
		if s.shop.status != myShopStatusSelling {
			return
		}
		s.stopMyShop()
		s.send(shopAck(opMyShopStop, nil), "0x2304 market stopped")
	case opMyShopAdd:
		if len(p) < 9 || s.shop.status != myShopStatusSetup {
			return
		}
		idx, bag, slot := p[2], p[3], p[4]
		price, _ := packet.U32(p[5:])
		if int(idx) >= myShopSlots || s.shop.slots[idx].used || price == 0 || price > db.MoneyCap || bag == 0 || !isValidItemPosition(bag, slot) {
			return
		}
		i := findItem(s.items, bag, slot)
		if i < 0 || realType(s.items[i].Type) == 27 || s.items[i].Count == 0 {
			return
		}
		for _, o := range s.shop.slots {
			if o.used && o.item.UID == s.items[i].UID {
				return
			}
		}
		s.shop.slots[idx] = shopSlot{used: true, item: s.items[i], price: price}
		s.send(shopAck(opMyShopAdd, func(w *packet.Writer) { w.U8(idx); w.U8(bag); w.U8(slot); w.U32(price) }), "0x2305 market item added")
	case opMyShopRemove:
		if len(p) < 3 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		s.shop.slots[p[2]] = shopSlot{}
		s.send(shopAck(opMyShopRemove, func(w *packet.Writer) { w.U8(p[2]) }), "0x2306 market item removed")
	case opMyShopPrice:
		if len(p) < 7 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		price, _ := packet.U32(p[3:])
		if price == 0 || price > db.MoneyCap {
			return
		}
		s.shop.slots[p[2]].price = price
		s.send(shopAck(opMyShopPrice, func(w *packet.Writer) { w.U8(p[2]); w.U32(price) }), "0x2307 market price changed")
	case opMyShopEnter:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.enterMyShop(id)
		}
	case opMyShopLeave:
		s.player.setViewedShop(nil)
		s.send(shopAck(opMyShopLeave, nil), "0x230a market left")
	case opMyShopBuy:
		if len(p) >= 4 {
			s.buyFromMyShop(p[2], p[3])
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:177</summary>

[Source branch](../../server/internal/world/dispatch.go#L177)

```go
case opMyShopBegin, opMyShopCancel, opMyShopOpen, opMyShopStop, opMyShopAdd, opMyShopRemove, opMyShopPrice, opMyShopEnter, opMyShopLeave, opMyShopBuy:
		s.handleMyShop(op, p)
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go:203</summary>

[Source branch](../../server/internal/world/myshop.go#L203)

```go
case opMyShopBegin:
		if s.shop.status != myShopStatusNone {
			s.endMyShop() // starting again discards the previous market
		}
		result := s.canOpenMyShop()
		s.send(shopAck(opMyShopBegin, func(w *packet.Writer) { w.U8(uint8(result)) }), "0x2301 market setup")
		if result == myShopBeginOK {
			s.closeMyShopView()
			s.shop = myShop{status: myShopStatusSetup}
			// The seller sits as soon as the setup starts.
			s.cancelMove()
			if !s.player.IsSitting() {
				s.player.SetSitting(true)
				s.broadcastNear(buildCharacterMotion(s.char.ID, MotionSitDown), "0x0506 market sit", true)
			}
		}
```

</details>

<details><summary>applyMyShop — internal/game/myshop.go:39</summary>

[Source branch](../../internal/game/myshop.go#L39)

```go
case proto.MyShopBegin:
		r := proto.NewReader(p)
		result := r.U8()
		if err := r.Err(); err != nil {
			return err
		}
		s.MyShop.BeginResult = result
		if result == proto.MyShopBeginOK {
			s.MyShop = MyShopState{Phase: proto.MyShopSetup, BeginResult: result}
		}
```

</details>

<details><summary>Apply — internal/game/state.go:640</summary>

[Source branch](../../internal/game/state.go#L640)

```go
case proto.MyShopBegin, proto.MyShopCancel, proto.MyShopOpen, proto.MyShopStop, proto.MyShopAdd, proto.MyShopRemove, proto.MyShopPrice, proto.MyShopSold, proto.MyShopEnter, proto.MyShopList, proto.MyShopStock, proto.MyShopBuy, proto.MyShopClosed, proto.MyShopLeave, proto.ShopBubble:
		if err := s.applyMyShop(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedPersonalMarket — internal/app/personal_market.go:101</summary>

[Source branch](../../internal/app/personal_market.go#L101)

```go
case proto.MyShopBegin:
		switch s.BeginResult {
		case proto.MyShopBeginOK:
			*v = personalMarketView{selected: -1, held: -1, title: ui.TextField{Max: proto.MyShopTitleBytes}}
			a.inventory.open = true
			if a.personalMarketUI != nil {
				a.personalMarketUI.CancelHeld()
			}
		case proto.MyShopBeginWrongMap:
			id := 459
			if a.state.Faction.Faction == 1 {
				id = 460
			}
			a.personalMarketNotice(id, nil)
		default:
			a.personalMarketNotice(12162, nil)
		}
```

</details>

## Opcode 2302

**`0x2302` — MyShopCancel**

Cancels personal-shop preparation and returns the result.

Declarations: [proto.MyShopCancel](../../internal/proto/myshop.go#L13).

Source notes: Personal markets (setup market): the request and reply opcodes of CUser::PacketMyShop (0x2301-0x230e) and the bubble broadcast 0x0523. cancel; also the notice that the market ended

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L177), [handleMyShop (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L219)

**S→C serializers:** [shopAck (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L95)

**Client receive paths:** [applyMyShop (internal/game/myshop.go)](../../internal/game/myshop.go#L49), [Apply (internal/game/state.go)](../../internal/game/state.go#L640), [confirmedPersonalMarket (internal/app/personal_market.go)](../../internal/app/personal_market.go#L123)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>shopAck — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L95)

```go
func shopAck(op packet.Opcode, body func(w *packet.Writer)) []byte {
	w := packet.New(op)
	if body != nil {
		body(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>updatePersonalMarket — internal/app/personal_market.go</summary>

[Source definition](../../internal/app/personal_market.go#L193)

```go
func (a *App) updatePersonalMarket(in *platform.Input, w, h int) bool {
	if !a.personalMarketOpen() {
		return false
	}
	v := &a.personalMarket
	if a.state.ShopView.Open {
		return a.updatePersonalMarketBuyer(in, w, h)
	}
	x, y := a.personalMarketUI.Origin(w, h)
	capture := panelPointer(in, x, y, ui.PersonalMarketWidth, ui.PersonalMarketHeight)
	if v.pending != 0 {
		return capture
	}
	if in.RightPressed && a.state.MyShop.Phase == proto.MyShopSetup {
		if i := ui.PersonalMarketCellAt(in.MouseX-x, in.MouseY-y); i >= 0 && a.state.MyShop.Slots[i].Used {
			a.sendPersonalMarket(proto.MyShopRemovePacket(uint8(i)))
			return true
		}
	}
	selling := a.state.MyShop.Phase == proto.MyShopSelling
	switch action := a.personalMarketUI.Update(in, w, h, selling, false); {
	case action == ui.PersonalMarketClose:
		// 0x4ec6a1: the close button stops the sale and ends the market.
		a.sendPersonalMarket(proto.NewWriter(proto.MyShopCancel).Bytes())
		return true
	case action == ui.PersonalMarketCancel:
		// 0x59bee0: Cancel stops selling and returns to setup.
		a.sendPersonalMarket(proto.NewWriter(proto.MyShopStop).Bytes())
		return true
	case selling:
		return capture
	default:
		return a.personalMarketSetupAction(action, w, h) || capture
	}
}
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L198)

**Field operations in source order** — `w.U8(uint8(result))` → `packet.U32(p[5:])` → `w.U8(idx)` → `w.U8(bag)` → `w.U8(slot)` → `w.U32(price)` → `w.U8(p[2])` → `packet.U32(p[3:])` → `w.U8(p[2])` → `w.U32(price)` → `packet.U32(p[2:])`.

```go
func (s *Session) handleMyShop(op packet.Opcode, p []byte) {
	if s.char == nil || s.player == nil {
		return
	}
	switch op {
	case opMyShopBegin:
		if s.shop.status != myShopStatusNone {
			s.endMyShop() // starting again discards the previous market
		}
		result := s.canOpenMyShop()
		s.send(shopAck(opMyShopBegin, func(w *packet.Writer) { w.U8(uint8(result)) }), "0x2301 market setup")
		if result == myShopBeginOK {
			s.closeMyShopView()
			s.shop = myShop{status: myShopStatusSetup}
			// The seller sits as soon as the setup starts.
			s.cancelMove()
			if !s.player.IsSitting() {
				s.player.SetSitting(true)
				s.broadcastNear(buildCharacterMotion(s.char.ID, MotionSitDown), "0x0506 market sit", true)
			}
		}
	case opMyShopCancel:
		s.endMyShop()
	case opMyShopOpen:
		s.openMyShop(p)
	case opMyShopStop:
		if s.shop.status != myShopStatusSelling {
			return
		}
		s.stopMyShop()
		s.send(shopAck(opMyShopStop, nil), "0x2304 market stopped")
	case opMyShopAdd:
		if len(p) < 9 || s.shop.status != myShopStatusSetup {
			return
		}
		idx, bag, slot := p[2], p[3], p[4]
		price, _ := packet.U32(p[5:])
		if int(idx) >= myShopSlots || s.shop.slots[idx].used || price == 0 || price > db.MoneyCap || bag == 0 || !isValidItemPosition(bag, slot) {
			return
		}
		i := findItem(s.items, bag, slot)
		if i < 0 || realType(s.items[i].Type) == 27 || s.items[i].Count == 0 {
			return
		}
		for _, o := range s.shop.slots {
			if o.used && o.item.UID == s.items[i].UID {
				return
			}
		}
		s.shop.slots[idx] = shopSlot{used: true, item: s.items[i], price: price}
		s.send(shopAck(opMyShopAdd, func(w *packet.Writer) { w.U8(idx); w.U8(bag); w.U8(slot); w.U32(price) }), "0x2305 market item added")
	case opMyShopRemove:
		if len(p) < 3 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		s.shop.slots[p[2]] = shopSlot{}
		s.send(shopAck(opMyShopRemove, func(w *packet.Writer) { w.U8(p[2]) }), "0x2306 market item removed")
	case opMyShopPrice:
		if len(p) < 7 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		price, _ := packet.U32(p[3:])
		if price == 0 || price > db.MoneyCap {
			return
		}
		s.shop.slots[p[2]].price = price
		s.send(shopAck(opMyShopPrice, func(w *packet.Writer) { w.U8(p[2]); w.U32(price) }), "0x2307 market price changed")
	case opMyShopEnter:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.enterMyShop(id)
		}
	case opMyShopLeave:
		s.player.setViewedShop(nil)
		s.send(shopAck(opMyShopLeave, nil), "0x230a market left")
	case opMyShopBuy:
		if len(p) >= 4 {
			s.buyFromMyShop(p[2], p[3])
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:177</summary>

[Source branch](../../server/internal/world/dispatch.go#L177)

```go
case opMyShopBegin, opMyShopCancel, opMyShopOpen, opMyShopStop, opMyShopAdd, opMyShopRemove, opMyShopPrice, opMyShopEnter, opMyShopLeave, opMyShopBuy:
		s.handleMyShop(op, p)
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go:219</summary>

[Source branch](../../server/internal/world/myshop.go#L219)

```go
case opMyShopCancel:
		s.endMyShop()
```

</details>

<details><summary>applyMyShop — internal/game/myshop.go:49</summary>

[Source branch](../../internal/game/myshop.go#L49)

```go
case proto.MyShopCancel:
		s.MyShop = MyShopState{}
```

</details>

<details><summary>Apply — internal/game/state.go:640</summary>

[Source branch](../../internal/game/state.go#L640)

```go
case proto.MyShopBegin, proto.MyShopCancel, proto.MyShopOpen, proto.MyShopStop, proto.MyShopAdd, proto.MyShopRemove, proto.MyShopPrice, proto.MyShopSold, proto.MyShopEnter, proto.MyShopList, proto.MyShopStock, proto.MyShopBuy, proto.MyShopClosed, proto.MyShopLeave, proto.ShopBubble:
		if err := s.applyMyShop(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedPersonalMarket — internal/app/personal_market.go:123</summary>

[Source branch](../../internal/app/personal_market.go#L123)

```go
case proto.MyShopCancel:
		*v = personalMarketView{selected: -1, held: -1}
		a.personalMarketNotice(410, nil)
```

</details>

## Opcode 2303

**`0x2303` — MyShopOpen**

Opens the personal shop for other players and returns the result.

Declarations: [proto.MyShopOpen](../../internal/proto/myshop.go#L14).

Source notes: Personal markets (setup market): the request and reply opcodes of CUser::PacketMyShop (0x2301-0x230e) and the bubble broadcast 0x0523. sell, with the market message

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L177), [handleMyShop (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L221)

**S→C serializers:** [shopAck (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L95)

**Client receive paths:** [applyMyShop (internal/game/myshop.go)](../../internal/game/myshop.go#L51), [Apply (internal/game/state.go)](../../internal/game/state.go#L640), [confirmedPersonalMarket (internal/app/personal_market.go)](../../internal/app/personal_market.go#L118)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>shopAck — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L95)

```go
func shopAck(op packet.Opcode, body func(w *packet.Writer)) []byte {
	w := packet.New(op)
	if body != nil {
		body(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>MyShopOpenPacket — internal/proto/myshop.go</summary>

[Source definition](../../internal/proto/myshop.go#L63)

**Field operations in source order** — `w.U8(uint8(len(text)))` → `w.Raw(text)`.

```go
func MyShopOpenPacket(title string) []byte {
	w := NewWriter(MyShopOpen)
	text := []byte(textwire.Prefix(title, MyShopTitleBytes))
	w.U8(uint8(len(text)))
	w.Raw(text)
	return w.Bytes()
}
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L198)

**Field operations in source order** — `w.U8(uint8(result))` → `packet.U32(p[5:])` → `w.U8(idx)` → `w.U8(bag)` → `w.U8(slot)` → `w.U32(price)` → `w.U8(p[2])` → `packet.U32(p[3:])` → `w.U8(p[2])` → `w.U32(price)` → `packet.U32(p[2:])`.

```go
func (s *Session) handleMyShop(op packet.Opcode, p []byte) {
	if s.char == nil || s.player == nil {
		return
	}
	switch op {
	case opMyShopBegin:
		if s.shop.status != myShopStatusNone {
			s.endMyShop() // starting again discards the previous market
		}
		result := s.canOpenMyShop()
		s.send(shopAck(opMyShopBegin, func(w *packet.Writer) { w.U8(uint8(result)) }), "0x2301 market setup")
		if result == myShopBeginOK {
			s.closeMyShopView()
			s.shop = myShop{status: myShopStatusSetup}
			// The seller sits as soon as the setup starts.
			s.cancelMove()
			if !s.player.IsSitting() {
				s.player.SetSitting(true)
				s.broadcastNear(buildCharacterMotion(s.char.ID, MotionSitDown), "0x0506 market sit", true)
			}
		}
	case opMyShopCancel:
		s.endMyShop()
	case opMyShopOpen:
		s.openMyShop(p)
	case opMyShopStop:
		if s.shop.status != myShopStatusSelling {
			return
		}
		s.stopMyShop()
		s.send(shopAck(opMyShopStop, nil), "0x2304 market stopped")
	case opMyShopAdd:
		if len(p) < 9 || s.shop.status != myShopStatusSetup {
			return
		}
		idx, bag, slot := p[2], p[3], p[4]
		price, _ := packet.U32(p[5:])
		if int(idx) >= myShopSlots || s.shop.slots[idx].used || price == 0 || price > db.MoneyCap || bag == 0 || !isValidItemPosition(bag, slot) {
			return
		}
		i := findItem(s.items, bag, slot)
		if i < 0 || realType(s.items[i].Type) == 27 || s.items[i].Count == 0 {
			return
		}
		for _, o := range s.shop.slots {
			if o.used && o.item.UID == s.items[i].UID {
				return
			}
		}
		s.shop.slots[idx] = shopSlot{used: true, item: s.items[i], price: price}
		s.send(shopAck(opMyShopAdd, func(w *packet.Writer) { w.U8(idx); w.U8(bag); w.U8(slot); w.U32(price) }), "0x2305 market item added")
	case opMyShopRemove:
		if len(p) < 3 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		s.shop.slots[p[2]] = shopSlot{}
		s.send(shopAck(opMyShopRemove, func(w *packet.Writer) { w.U8(p[2]) }), "0x2306 market item removed")
	case opMyShopPrice:
		if len(p) < 7 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		price, _ := packet.U32(p[3:])
		if price == 0 || price > db.MoneyCap {
			return
		}
		s.shop.slots[p[2]].price = price
		s.send(shopAck(opMyShopPrice, func(w *packet.Writer) { w.U8(p[2]); w.U32(price) }), "0x2307 market price changed")
	case opMyShopEnter:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.enterMyShop(id)
		}
	case opMyShopLeave:
		s.player.setViewedShop(nil)
		s.send(shopAck(opMyShopLeave, nil), "0x230a market left")
	case opMyShopBuy:
		if len(p) >= 4 {
			s.buyFromMyShop(p[2], p[3])
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:177</summary>

[Source branch](../../server/internal/world/dispatch.go#L177)

```go
case opMyShopBegin, opMyShopCancel, opMyShopOpen, opMyShopStop, opMyShopAdd, opMyShopRemove, opMyShopPrice, opMyShopEnter, opMyShopLeave, opMyShopBuy:
		s.handleMyShop(op, p)
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go:221</summary>

[Source branch](../../server/internal/world/myshop.go#L221)

```go
case opMyShopOpen:
		s.openMyShop(p)
```

</details>

<details><summary>applyMyShop — internal/game/myshop.go:51</summary>

[Source branch](../../internal/game/myshop.go#L51)

```go
case proto.MyShopOpen:
		if s.MyShop.Phase == proto.MyShopSetup {
			s.MyShop.Phase = proto.MyShopSelling
		}
```

</details>

<details><summary>Apply — internal/game/state.go:640</summary>

[Source branch](../../internal/game/state.go#L640)

```go
case proto.MyShopBegin, proto.MyShopCancel, proto.MyShopOpen, proto.MyShopStop, proto.MyShopAdd, proto.MyShopRemove, proto.MyShopPrice, proto.MyShopSold, proto.MyShopEnter, proto.MyShopList, proto.MyShopStock, proto.MyShopBuy, proto.MyShopClosed, proto.MyShopLeave, proto.ShopBubble:
		if err := s.applyMyShop(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedPersonalMarket — internal/app/personal_market.go:118</summary>

[Source branch](../../internal/app/personal_market.go#L118)

```go
case proto.MyShopOpen:
		v.editing = false
		a.personalMarketNotice(409, nil)
```

</details>

## Opcode 2304

**`0x2304` — MyShopStop**

Stops the owner's personal shop and returns the result.

Declarations: [proto.MyShopStop](../../internal/proto/myshop.go#L15).

Source notes: Personal markets (setup market): the request and reply opcodes of CUser::PacketMyShop (0x2301-0x230e) and the bubble broadcast 0x0523.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L177), [handleMyShop (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L223)

**S→C serializers:** [shopAck (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L95)

**Client receive paths:** [applyMyShop (internal/game/myshop.go)](../../internal/game/myshop.go#L55), [Apply (internal/game/state.go)](../../internal/game/state.go#L640), [confirmedPersonalMarket (internal/app/personal_market.go)](../../internal/app/personal_market.go#L121)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>shopAck — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L95)

```go
func shopAck(op packet.Opcode, body func(w *packet.Writer)) []byte {
	w := packet.New(op)
	if body != nil {
		body(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>updatePersonalMarket — internal/app/personal_market.go</summary>

[Source definition](../../internal/app/personal_market.go#L193)

```go
func (a *App) updatePersonalMarket(in *platform.Input, w, h int) bool {
	if !a.personalMarketOpen() {
		return false
	}
	v := &a.personalMarket
	if a.state.ShopView.Open {
		return a.updatePersonalMarketBuyer(in, w, h)
	}
	x, y := a.personalMarketUI.Origin(w, h)
	capture := panelPointer(in, x, y, ui.PersonalMarketWidth, ui.PersonalMarketHeight)
	if v.pending != 0 {
		return capture
	}
	if in.RightPressed && a.state.MyShop.Phase == proto.MyShopSetup {
		if i := ui.PersonalMarketCellAt(in.MouseX-x, in.MouseY-y); i >= 0 && a.state.MyShop.Slots[i].Used {
			a.sendPersonalMarket(proto.MyShopRemovePacket(uint8(i)))
			return true
		}
	}
	selling := a.state.MyShop.Phase == proto.MyShopSelling
	switch action := a.personalMarketUI.Update(in, w, h, selling, false); {
	case action == ui.PersonalMarketClose:
		// 0x4ec6a1: the close button stops the sale and ends the market.
		a.sendPersonalMarket(proto.NewWriter(proto.MyShopCancel).Bytes())
		return true
	case action == ui.PersonalMarketCancel:
		// 0x59bee0: Cancel stops selling and returns to setup.
		a.sendPersonalMarket(proto.NewWriter(proto.MyShopStop).Bytes())
		return true
	case selling:
		return capture
	default:
		return a.personalMarketSetupAction(action, w, h) || capture
	}
}
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L198)

**Field operations in source order** — `w.U8(uint8(result))` → `packet.U32(p[5:])` → `w.U8(idx)` → `w.U8(bag)` → `w.U8(slot)` → `w.U32(price)` → `w.U8(p[2])` → `packet.U32(p[3:])` → `w.U8(p[2])` → `w.U32(price)` → `packet.U32(p[2:])`.

```go
func (s *Session) handleMyShop(op packet.Opcode, p []byte) {
	if s.char == nil || s.player == nil {
		return
	}
	switch op {
	case opMyShopBegin:
		if s.shop.status != myShopStatusNone {
			s.endMyShop() // starting again discards the previous market
		}
		result := s.canOpenMyShop()
		s.send(shopAck(opMyShopBegin, func(w *packet.Writer) { w.U8(uint8(result)) }), "0x2301 market setup")
		if result == myShopBeginOK {
			s.closeMyShopView()
			s.shop = myShop{status: myShopStatusSetup}
			// The seller sits as soon as the setup starts.
			s.cancelMove()
			if !s.player.IsSitting() {
				s.player.SetSitting(true)
				s.broadcastNear(buildCharacterMotion(s.char.ID, MotionSitDown), "0x0506 market sit", true)
			}
		}
	case opMyShopCancel:
		s.endMyShop()
	case opMyShopOpen:
		s.openMyShop(p)
	case opMyShopStop:
		if s.shop.status != myShopStatusSelling {
			return
		}
		s.stopMyShop()
		s.send(shopAck(opMyShopStop, nil), "0x2304 market stopped")
	case opMyShopAdd:
		if len(p) < 9 || s.shop.status != myShopStatusSetup {
			return
		}
		idx, bag, slot := p[2], p[3], p[4]
		price, _ := packet.U32(p[5:])
		if int(idx) >= myShopSlots || s.shop.slots[idx].used || price == 0 || price > db.MoneyCap || bag == 0 || !isValidItemPosition(bag, slot) {
			return
		}
		i := findItem(s.items, bag, slot)
		if i < 0 || realType(s.items[i].Type) == 27 || s.items[i].Count == 0 {
			return
		}
		for _, o := range s.shop.slots {
			if o.used && o.item.UID == s.items[i].UID {
				return
			}
		}
		s.shop.slots[idx] = shopSlot{used: true, item: s.items[i], price: price}
		s.send(shopAck(opMyShopAdd, func(w *packet.Writer) { w.U8(idx); w.U8(bag); w.U8(slot); w.U32(price) }), "0x2305 market item added")
	case opMyShopRemove:
		if len(p) < 3 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		s.shop.slots[p[2]] = shopSlot{}
		s.send(shopAck(opMyShopRemove, func(w *packet.Writer) { w.U8(p[2]) }), "0x2306 market item removed")
	case opMyShopPrice:
		if len(p) < 7 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		price, _ := packet.U32(p[3:])
		if price == 0 || price > db.MoneyCap {
			return
		}
		s.shop.slots[p[2]].price = price
		s.send(shopAck(opMyShopPrice, func(w *packet.Writer) { w.U8(p[2]); w.U32(price) }), "0x2307 market price changed")
	case opMyShopEnter:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.enterMyShop(id)
		}
	case opMyShopLeave:
		s.player.setViewedShop(nil)
		s.send(shopAck(opMyShopLeave, nil), "0x230a market left")
	case opMyShopBuy:
		if len(p) >= 4 {
			s.buyFromMyShop(p[2], p[3])
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:177</summary>

[Source branch](../../server/internal/world/dispatch.go#L177)

```go
case opMyShopBegin, opMyShopCancel, opMyShopOpen, opMyShopStop, opMyShopAdd, opMyShopRemove, opMyShopPrice, opMyShopEnter, opMyShopLeave, opMyShopBuy:
		s.handleMyShop(op, p)
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go:223</summary>

[Source branch](../../server/internal/world/myshop.go#L223)

```go
case opMyShopStop:
		if s.shop.status != myShopStatusSelling {
			return
		}
		s.stopMyShop()
		s.send(shopAck(opMyShopStop, nil), "0x2304 market stopped")
```

</details>

<details><summary>applyMyShop — internal/game/myshop.go:55</summary>

[Source branch](../../internal/game/myshop.go#L55)

```go
case proto.MyShopStop:
		if s.MyShop.Phase == proto.MyShopSelling {
			s.MyShop.Phase = proto.MyShopSetup
		}
```

</details>

<details><summary>Apply — internal/game/state.go:640</summary>

[Source branch](../../internal/game/state.go#L640)

```go
case proto.MyShopBegin, proto.MyShopCancel, proto.MyShopOpen, proto.MyShopStop, proto.MyShopAdd, proto.MyShopRemove, proto.MyShopPrice, proto.MyShopSold, proto.MyShopEnter, proto.MyShopList, proto.MyShopStock, proto.MyShopBuy, proto.MyShopClosed, proto.MyShopLeave, proto.ShopBubble:
		if err := s.applyMyShop(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedPersonalMarket — internal/app/personal_market.go:121</summary>

[Source branch](../../internal/app/personal_market.go#L121)

```go
case proto.MyShopStop:
		a.personalMarketNotice(410, nil)
```

</details>

## Opcode 2305

**`0x2305` — MyShopAdd**

Adds an inventory item to the shop stock and reports the outcome.

Declarations: [proto.MyShopAdd](../../internal/proto/myshop.go#L16).

Source notes: Personal markets (setup market): the request and reply opcodes of CUser::PacketMyShop (0x2301-0x230e) and the bubble broadcast 0x0523.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L177), [handleMyShop (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L229)

**S→C serializers:** [shopAck (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L95)

**Client receive paths:** [applyMyShop (internal/game/myshop.go)](../../internal/game/myshop.go#L59), [Apply (internal/game/state.go)](../../internal/game/state.go#L640), [updatePersonalMarketModal (internal/app/personal_market.go)](../../internal/app/personal_market.go#L352), [drawPersonalMarketModal (internal/app/personal_market_draw.go)](../../internal/app/personal_market_draw.go#L83)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>shopAck — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L95)

```go
func shopAck(op packet.Opcode, body func(w *packet.Writer)) []byte {
	w := packet.New(op)
	if body != nil {
		body(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>MyShopAddPacket — internal/proto/myshop.go</summary>

[Source definition](../../internal/proto/myshop.go#L71)

**Field operations in source order** — `w.U8(index)` → `w.U8(bag)` → `w.U8(slot)` → `w.U32(price)`.

```go
func MyShopAddPacket(index, bag, slot uint8, price uint32) []byte {
	w := NewWriter(MyShopAdd)
	w.U8(index)
	w.U8(bag)
	w.U8(slot)
	w.U32(price)
	return w.Bytes()
}
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

<details><summary>Op — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L161)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func Op(payload []byte) Opcode {
	if len(payload) < 2 {
		return 0
	}
	return Opcode(itemstack.Base(binary.LittleEndian.Uint16(payload)))
}
```

</details>

<details><summary>MyShopPricePacket — internal/proto/myshop.go</summary>

[Source definition](../../internal/proto/myshop.go#L86)

**Field operations in source order** — `w.U8(index)` → `w.U32(price)`.

```go
func MyShopPricePacket(index uint8, price uint32) []byte {
	w := NewWriter(MyShopPrice)
	w.U8(index)
	w.U32(price)
	return w.Bytes()
}
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L198)

**Field operations in source order** — `w.U8(uint8(result))` → `packet.U32(p[5:])` → `w.U8(idx)` → `w.U8(bag)` → `w.U8(slot)` → `w.U32(price)` → `w.U8(p[2])` → `packet.U32(p[3:])` → `w.U8(p[2])` → `w.U32(price)` → `packet.U32(p[2:])`.

```go
func (s *Session) handleMyShop(op packet.Opcode, p []byte) {
	if s.char == nil || s.player == nil {
		return
	}
	switch op {
	case opMyShopBegin:
		if s.shop.status != myShopStatusNone {
			s.endMyShop() // starting again discards the previous market
		}
		result := s.canOpenMyShop()
		s.send(shopAck(opMyShopBegin, func(w *packet.Writer) { w.U8(uint8(result)) }), "0x2301 market setup")
		if result == myShopBeginOK {
			s.closeMyShopView()
			s.shop = myShop{status: myShopStatusSetup}
			// The seller sits as soon as the setup starts.
			s.cancelMove()
			if !s.player.IsSitting() {
				s.player.SetSitting(true)
				s.broadcastNear(buildCharacterMotion(s.char.ID, MotionSitDown), "0x0506 market sit", true)
			}
		}
	case opMyShopCancel:
		s.endMyShop()
	case opMyShopOpen:
		s.openMyShop(p)
	case opMyShopStop:
		if s.shop.status != myShopStatusSelling {
			return
		}
		s.stopMyShop()
		s.send(shopAck(opMyShopStop, nil), "0x2304 market stopped")
	case opMyShopAdd:
		if len(p) < 9 || s.shop.status != myShopStatusSetup {
			return
		}
		idx, bag, slot := p[2], p[3], p[4]
		price, _ := packet.U32(p[5:])
		if int(idx) >= myShopSlots || s.shop.slots[idx].used || price == 0 || price > db.MoneyCap || bag == 0 || !isValidItemPosition(bag, slot) {
			return
		}
		i := findItem(s.items, bag, slot)
		if i < 0 || realType(s.items[i].Type) == 27 || s.items[i].Count == 0 {
			return
		}
		for _, o := range s.shop.slots {
			if o.used && o.item.UID == s.items[i].UID {
				return
			}
		}
		s.shop.slots[idx] = shopSlot{used: true, item: s.items[i], price: price}
		s.send(shopAck(opMyShopAdd, func(w *packet.Writer) { w.U8(idx); w.U8(bag); w.U8(slot); w.U32(price) }), "0x2305 market item added")
	case opMyShopRemove:
		if len(p) < 3 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		s.shop.slots[p[2]] = shopSlot{}
		s.send(shopAck(opMyShopRemove, func(w *packet.Writer) { w.U8(p[2]) }), "0x2306 market item removed")
	case opMyShopPrice:
		if len(p) < 7 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		price, _ := packet.U32(p[3:])
		if price == 0 || price > db.MoneyCap {
			return
		}
		s.shop.slots[p[2]].price = price
		s.send(shopAck(opMyShopPrice, func(w *packet.Writer) { w.U8(p[2]); w.U32(price) }), "0x2307 market price changed")
	case opMyShopEnter:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.enterMyShop(id)
		}
	case opMyShopLeave:
		s.player.setViewedShop(nil)
		s.send(shopAck(opMyShopLeave, nil), "0x230a market left")
	case opMyShopBuy:
		if len(p) >= 4 {
			s.buyFromMyShop(p[2], p[3])
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:177</summary>

[Source branch](../../server/internal/world/dispatch.go#L177)

```go
case opMyShopBegin, opMyShopCancel, opMyShopOpen, opMyShopStop, opMyShopAdd, opMyShopRemove, opMyShopPrice, opMyShopEnter, opMyShopLeave, opMyShopBuy:
		s.handleMyShop(op, p)
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go:229</summary>

[Source branch](../../server/internal/world/myshop.go#L229)

```go
case opMyShopAdd:
		if len(p) < 9 || s.shop.status != myShopStatusSetup {
			return
		}
		idx, bag, slot := p[2], p[3], p[4]
		price, _ := packet.U32(p[5:])
		if int(idx) >= myShopSlots || s.shop.slots[idx].used || price == 0 || price > db.MoneyCap || bag == 0 || !isValidItemPosition(bag, slot) {
			return
		}
		i := findItem(s.items, bag, slot)
		if i < 0 || realType(s.items[i].Type) == 27 || s.items[i].Count == 0 {
			return
		}
		for _, o := range s.shop.slots {
			if o.used && o.item.UID == s.items[i].UID {
				return
			}
		}
		s.shop.slots[idx] = shopSlot{used: true, item: s.items[i], price: price}
		s.send(shopAck(opMyShopAdd, func(w *packet.Writer) { w.U8(idx); w.U8(bag); w.U8(slot); w.U32(price) }), "0x2305 market item added")
```

</details>

<details><summary>applyMyShop — internal/game/myshop.go:59</summary>

[Source branch](../../internal/game/myshop.go#L59)

```go
case proto.MyShopAdd:
		r := proto.NewReader(p)
		index, bag, slot, price := r.U8(), r.U8(), r.U8(), r.U32()
		if err := r.Err(); err != nil {
			return err
		}
		if int(index) < proto.MyShopSlots && s.MyShop.Phase == proto.MyShopSetup {
			s.MyShop.Slots[index] = MyShopSlot{Used: true, Bag: bag, Slot: slot, Price: price, Item: s.Inventory[[2]uint8{bag, slot}]}
		}
```

</details>

<details><summary>Apply — internal/game/state.go:640</summary>

[Source branch](../../internal/game/state.go#L640)

```go
case proto.MyShopBegin, proto.MyShopCancel, proto.MyShopOpen, proto.MyShopStop, proto.MyShopAdd, proto.MyShopRemove, proto.MyShopPrice, proto.MyShopSold, proto.MyShopEnter, proto.MyShopList, proto.MyShopStock, proto.MyShopBuy, proto.MyShopClosed, proto.MyShopLeave, proto.ShopBubble:
		if err := s.applyMyShop(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>updatePersonalMarketModal — internal/app/personal_market.go:352</summary>

[Source branch](../../internal/app/personal_market.go#L352)

```go
case proto.MyShopAdd, proto.MyShopPrice:
		price, done, cancel := a.marketPrice.Update(in)
		if !done {
			return true
		}
		if !cancel && price > proto.MyShopPriceMax {
			a.personalMarketNotice(468, nil) // 0x51224a
			return true
		}
		if !cancel && price == 0 {
			a.personalMarketNotice(12167, nil)
			return true
		}
		v.dialog = marketDialog{}
		if cancel || a.state.MyShop.Phase != proto.MyShopSetup {
			return true
		}
		listing := a.state.MyShop.Slots[d.index]
		if d.op == proto.MyShopAdd {
			if !listing.Used && a.state.Inventory[[2]uint8{d.item.Bag, d.item.Slot}] == d.item {
				a.sendPersonalMarket(proto.MyShopAddPacket(d.index, d.item.Bag, d.item.Slot, uint32(price)))
			}
		} else if listing.Used && listing.Item == d.item {
			a.sendPersonalMarket(proto.MyShopPricePacket(d.index, uint32(price)))
		}
```

</details>

<details><summary>drawPersonalMarketModal — internal/app/personal_market_draw.go:83</summary>

[Source branch](../../internal/app/personal_market_draw.go#L83)

```go
case proto.MyShopAdd, proto.MyShopPrice:
		a.tooltip = nil
		m := a.marketPrice
		m.Draw(a.sprites, a.font)
```

</details>

## Opcode 2306

**`0x2306` — MyShopRemove**

Removes a shop stock entry and reports the outcome.

Declarations: [proto.MyShopRemove](../../internal/proto/myshop.go#L17).

Source notes: Personal markets (setup market): the request and reply opcodes of CUser::PacketMyShop (0x2301-0x230e) and the bubble broadcast 0x0523.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L177), [handleMyShop (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L249)

**S→C serializers:** [shopAck (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L95)

**Client receive paths:** [applyMyShop (internal/game/myshop.go)](../../internal/game/myshop.go#L68), [Apply (internal/game/state.go)](../../internal/game/state.go#L640), [confirmedPersonalMarket (internal/app/personal_market.go)](../../internal/app/personal_market.go#L165)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>shopAck — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L95)

```go
func shopAck(op packet.Opcode, body func(w *packet.Writer)) []byte {
	w := packet.New(op)
	if body != nil {
		body(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>MyShopRemovePacket — internal/proto/myshop.go</summary>

[Source definition](../../internal/proto/myshop.go#L80)

**Field operations in source order** — `w.U8(index)`.

```go
func MyShopRemovePacket(index uint8) []byte {
	w := NewWriter(MyShopRemove)
	w.U8(index)
	return w.Bytes()
}
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L198)

**Field operations in source order** — `w.U8(uint8(result))` → `packet.U32(p[5:])` → `w.U8(idx)` → `w.U8(bag)` → `w.U8(slot)` → `w.U32(price)` → `w.U8(p[2])` → `packet.U32(p[3:])` → `w.U8(p[2])` → `w.U32(price)` → `packet.U32(p[2:])`.

```go
func (s *Session) handleMyShop(op packet.Opcode, p []byte) {
	if s.char == nil || s.player == nil {
		return
	}
	switch op {
	case opMyShopBegin:
		if s.shop.status != myShopStatusNone {
			s.endMyShop() // starting again discards the previous market
		}
		result := s.canOpenMyShop()
		s.send(shopAck(opMyShopBegin, func(w *packet.Writer) { w.U8(uint8(result)) }), "0x2301 market setup")
		if result == myShopBeginOK {
			s.closeMyShopView()
			s.shop = myShop{status: myShopStatusSetup}
			// The seller sits as soon as the setup starts.
			s.cancelMove()
			if !s.player.IsSitting() {
				s.player.SetSitting(true)
				s.broadcastNear(buildCharacterMotion(s.char.ID, MotionSitDown), "0x0506 market sit", true)
			}
		}
	case opMyShopCancel:
		s.endMyShop()
	case opMyShopOpen:
		s.openMyShop(p)
	case opMyShopStop:
		if s.shop.status != myShopStatusSelling {
			return
		}
		s.stopMyShop()
		s.send(shopAck(opMyShopStop, nil), "0x2304 market stopped")
	case opMyShopAdd:
		if len(p) < 9 || s.shop.status != myShopStatusSetup {
			return
		}
		idx, bag, slot := p[2], p[3], p[4]
		price, _ := packet.U32(p[5:])
		if int(idx) >= myShopSlots || s.shop.slots[idx].used || price == 0 || price > db.MoneyCap || bag == 0 || !isValidItemPosition(bag, slot) {
			return
		}
		i := findItem(s.items, bag, slot)
		if i < 0 || realType(s.items[i].Type) == 27 || s.items[i].Count == 0 {
			return
		}
		for _, o := range s.shop.slots {
			if o.used && o.item.UID == s.items[i].UID {
				return
			}
		}
		s.shop.slots[idx] = shopSlot{used: true, item: s.items[i], price: price}
		s.send(shopAck(opMyShopAdd, func(w *packet.Writer) { w.U8(idx); w.U8(bag); w.U8(slot); w.U32(price) }), "0x2305 market item added")
	case opMyShopRemove:
		if len(p) < 3 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		s.shop.slots[p[2]] = shopSlot{}
		s.send(shopAck(opMyShopRemove, func(w *packet.Writer) { w.U8(p[2]) }), "0x2306 market item removed")
	case opMyShopPrice:
		if len(p) < 7 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		price, _ := packet.U32(p[3:])
		if price == 0 || price > db.MoneyCap {
			return
		}
		s.shop.slots[p[2]].price = price
		s.send(shopAck(opMyShopPrice, func(w *packet.Writer) { w.U8(p[2]); w.U32(price) }), "0x2307 market price changed")
	case opMyShopEnter:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.enterMyShop(id)
		}
	case opMyShopLeave:
		s.player.setViewedShop(nil)
		s.send(shopAck(opMyShopLeave, nil), "0x230a market left")
	case opMyShopBuy:
		if len(p) >= 4 {
			s.buyFromMyShop(p[2], p[3])
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:177</summary>

[Source branch](../../server/internal/world/dispatch.go#L177)

```go
case opMyShopBegin, opMyShopCancel, opMyShopOpen, opMyShopStop, opMyShopAdd, opMyShopRemove, opMyShopPrice, opMyShopEnter, opMyShopLeave, opMyShopBuy:
		s.handleMyShop(op, p)
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go:249</summary>

[Source branch](../../server/internal/world/myshop.go#L249)

```go
case opMyShopRemove:
		if len(p) < 3 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		s.shop.slots[p[2]] = shopSlot{}
		s.send(shopAck(opMyShopRemove, func(w *packet.Writer) { w.U8(p[2]) }), "0x2306 market item removed")
```

</details>

<details><summary>applyMyShop — internal/game/myshop.go:68</summary>

[Source branch](../../internal/game/myshop.go#L68)

```go
case proto.MyShopRemove:
		r := proto.NewReader(p)
		index := r.U8()
		if err := r.Err(); err != nil {
			return err
		}
		if int(index) < proto.MyShopSlots {
			s.MyShop.Slots[index] = MyShopSlot{}
		}
```

</details>

<details><summary>Apply — internal/game/state.go:640</summary>

[Source branch](../../internal/game/state.go#L640)

```go
case proto.MyShopBegin, proto.MyShopCancel, proto.MyShopOpen, proto.MyShopStop, proto.MyShopAdd, proto.MyShopRemove, proto.MyShopPrice, proto.MyShopSold, proto.MyShopEnter, proto.MyShopList, proto.MyShopStock, proto.MyShopBuy, proto.MyShopClosed, proto.MyShopLeave, proto.ShopBubble:
		if err := s.applyMyShop(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedPersonalMarket — internal/app/personal_market.go:165</summary>

[Source branch](../../internal/app/personal_market.go#L165)

```go
if v.selected >= 0 && (op == proto.MyShopRemove && !s.Slots[v.selected].Used || op == proto.MyShopStock && !buyer.Present[v.selected]) {
		v.selected = -1
	}
```

</details>

## Opcode 2307

**`0x2307` — MyShopPrice**

Changes the price of a listing and reports the outcome.

Declarations: [proto.MyShopPrice](../../internal/proto/myshop.go#L18).

Source notes: Personal markets (setup market): the request and reply opcodes of CUser::PacketMyShop (0x2301-0x230e) and the bubble broadcast 0x0523.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L177), [handleMyShop (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L255)

**S→C serializers:** [shopAck (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L95)

**Client receive paths:** [applyMyShop (internal/game/myshop.go)](../../internal/game/myshop.go#L77), [Apply (internal/game/state.go)](../../internal/game/state.go#L640), [updatePersonalMarketModal (internal/app/personal_market.go)](../../internal/app/personal_market.go#L352), [drawPersonalMarketModal (internal/app/personal_market_draw.go)](../../internal/app/personal_market_draw.go#L83)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>shopAck — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L95)

```go
func shopAck(op packet.Opcode, body func(w *packet.Writer)) []byte {
	w := packet.New(op)
	if body != nil {
		body(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>MyShopPricePacket — internal/proto/myshop.go</summary>

[Source definition](../../internal/proto/myshop.go#L86)

**Field operations in source order** — `w.U8(index)` → `w.U32(price)`.

```go
func MyShopPricePacket(index uint8, price uint32) []byte {
	w := NewWriter(MyShopPrice)
	w.U8(index)
	w.U32(price)
	return w.Bytes()
}
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

<details><summary>Op — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L161)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func Op(payload []byte) Opcode {
	if len(payload) < 2 {
		return 0
	}
	return Opcode(itemstack.Base(binary.LittleEndian.Uint16(payload)))
}
```

</details>

<details><summary>MyShopAddPacket — internal/proto/myshop.go</summary>

[Source definition](../../internal/proto/myshop.go#L71)

**Field operations in source order** — `w.U8(index)` → `w.U8(bag)` → `w.U8(slot)` → `w.U32(price)`.

```go
func MyShopAddPacket(index, bag, slot uint8, price uint32) []byte {
	w := NewWriter(MyShopAdd)
	w.U8(index)
	w.U8(bag)
	w.U8(slot)
	w.U32(price)
	return w.Bytes()
}
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L198)

**Field operations in source order** — `w.U8(uint8(result))` → `packet.U32(p[5:])` → `w.U8(idx)` → `w.U8(bag)` → `w.U8(slot)` → `w.U32(price)` → `w.U8(p[2])` → `packet.U32(p[3:])` → `w.U8(p[2])` → `w.U32(price)` → `packet.U32(p[2:])`.

```go
func (s *Session) handleMyShop(op packet.Opcode, p []byte) {
	if s.char == nil || s.player == nil {
		return
	}
	switch op {
	case opMyShopBegin:
		if s.shop.status != myShopStatusNone {
			s.endMyShop() // starting again discards the previous market
		}
		result := s.canOpenMyShop()
		s.send(shopAck(opMyShopBegin, func(w *packet.Writer) { w.U8(uint8(result)) }), "0x2301 market setup")
		if result == myShopBeginOK {
			s.closeMyShopView()
			s.shop = myShop{status: myShopStatusSetup}
			// The seller sits as soon as the setup starts.
			s.cancelMove()
			if !s.player.IsSitting() {
				s.player.SetSitting(true)
				s.broadcastNear(buildCharacterMotion(s.char.ID, MotionSitDown), "0x0506 market sit", true)
			}
		}
	case opMyShopCancel:
		s.endMyShop()
	case opMyShopOpen:
		s.openMyShop(p)
	case opMyShopStop:
		if s.shop.status != myShopStatusSelling {
			return
		}
		s.stopMyShop()
		s.send(shopAck(opMyShopStop, nil), "0x2304 market stopped")
	case opMyShopAdd:
		if len(p) < 9 || s.shop.status != myShopStatusSetup {
			return
		}
		idx, bag, slot := p[2], p[3], p[4]
		price, _ := packet.U32(p[5:])
		if int(idx) >= myShopSlots || s.shop.slots[idx].used || price == 0 || price > db.MoneyCap || bag == 0 || !isValidItemPosition(bag, slot) {
			return
		}
		i := findItem(s.items, bag, slot)
		if i < 0 || realType(s.items[i].Type) == 27 || s.items[i].Count == 0 {
			return
		}
		for _, o := range s.shop.slots {
			if o.used && o.item.UID == s.items[i].UID {
				return
			}
		}
		s.shop.slots[idx] = shopSlot{used: true, item: s.items[i], price: price}
		s.send(shopAck(opMyShopAdd, func(w *packet.Writer) { w.U8(idx); w.U8(bag); w.U8(slot); w.U32(price) }), "0x2305 market item added")
	case opMyShopRemove:
		if len(p) < 3 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		s.shop.slots[p[2]] = shopSlot{}
		s.send(shopAck(opMyShopRemove, func(w *packet.Writer) { w.U8(p[2]) }), "0x2306 market item removed")
	case opMyShopPrice:
		if len(p) < 7 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		price, _ := packet.U32(p[3:])
		if price == 0 || price > db.MoneyCap {
			return
		}
		s.shop.slots[p[2]].price = price
		s.send(shopAck(opMyShopPrice, func(w *packet.Writer) { w.U8(p[2]); w.U32(price) }), "0x2307 market price changed")
	case opMyShopEnter:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.enterMyShop(id)
		}
	case opMyShopLeave:
		s.player.setViewedShop(nil)
		s.send(shopAck(opMyShopLeave, nil), "0x230a market left")
	case opMyShopBuy:
		if len(p) >= 4 {
			s.buyFromMyShop(p[2], p[3])
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:177</summary>

[Source branch](../../server/internal/world/dispatch.go#L177)

```go
case opMyShopBegin, opMyShopCancel, opMyShopOpen, opMyShopStop, opMyShopAdd, opMyShopRemove, opMyShopPrice, opMyShopEnter, opMyShopLeave, opMyShopBuy:
		s.handleMyShop(op, p)
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go:255</summary>

[Source branch](../../server/internal/world/myshop.go#L255)

```go
case opMyShopPrice:
		if len(p) < 7 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		price, _ := packet.U32(p[3:])
		if price == 0 || price > db.MoneyCap {
			return
		}
		s.shop.slots[p[2]].price = price
		s.send(shopAck(opMyShopPrice, func(w *packet.Writer) { w.U8(p[2]); w.U32(price) }), "0x2307 market price changed")
```

</details>

<details><summary>applyMyShop — internal/game/myshop.go:77</summary>

[Source branch](../../internal/game/myshop.go#L77)

```go
case proto.MyShopPrice:
		r := proto.NewReader(p)
		index, price := r.U8(), r.U32()
		if err := r.Err(); err != nil {
			return err
		}
		if int(index) < proto.MyShopSlots && s.MyShop.Slots[index].Used {
			s.MyShop.Slots[index].Price = price
		}
```

</details>

<details><summary>Apply — internal/game/state.go:640</summary>

[Source branch](../../internal/game/state.go#L640)

```go
case proto.MyShopBegin, proto.MyShopCancel, proto.MyShopOpen, proto.MyShopStop, proto.MyShopAdd, proto.MyShopRemove, proto.MyShopPrice, proto.MyShopSold, proto.MyShopEnter, proto.MyShopList, proto.MyShopStock, proto.MyShopBuy, proto.MyShopClosed, proto.MyShopLeave, proto.ShopBubble:
		if err := s.applyMyShop(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>updatePersonalMarketModal — internal/app/personal_market.go:352</summary>

[Source branch](../../internal/app/personal_market.go#L352)

```go
case proto.MyShopAdd, proto.MyShopPrice:
		price, done, cancel := a.marketPrice.Update(in)
		if !done {
			return true
		}
		if !cancel && price > proto.MyShopPriceMax {
			a.personalMarketNotice(468, nil) // 0x51224a
			return true
		}
		if !cancel && price == 0 {
			a.personalMarketNotice(12167, nil)
			return true
		}
		v.dialog = marketDialog{}
		if cancel || a.state.MyShop.Phase != proto.MyShopSetup {
			return true
		}
		listing := a.state.MyShop.Slots[d.index]
		if d.op == proto.MyShopAdd {
			if !listing.Used && a.state.Inventory[[2]uint8{d.item.Bag, d.item.Slot}] == d.item {
				a.sendPersonalMarket(proto.MyShopAddPacket(d.index, d.item.Bag, d.item.Slot, uint32(price)))
			}
		} else if listing.Used && listing.Item == d.item {
			a.sendPersonalMarket(proto.MyShopPricePacket(d.index, uint32(price)))
		}
```

</details>

<details><summary>drawPersonalMarketModal — internal/app/personal_market_draw.go:83</summary>

[Source branch](../../internal/app/personal_market_draw.go#L83)

```go
case proto.MyShopAdd, proto.MyShopPrice:
		a.tooltip = nil
		m := a.marketPrice
		m.Draw(a.sprites, a.font)
```

</details>

## Opcode 2308

**`0x2308` — MyShopSold**

Notifies the seller of a completed sale.

Declarations: [proto.MyShopSold](../../internal/proto/myshop.go#L19).

Source notes: Personal markets (setup market): the request and reply opcodes of CUser::PacketMyShop (0x2301-0x230e) and the bubble broadcast 0x0523. to the seller: index, count, gold

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [shopAck (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L95)

**Client receive paths:** [applyMyShop (internal/game/myshop.go)](../../internal/game/myshop.go#L86), [Apply (internal/game/state.go)](../../internal/game/state.go#L640), [confirmedPersonalMarket (internal/app/personal_market.go)](../../internal/app/personal_market.go#L138)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>shopAck — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L95)

```go
func shopAck(op packet.Opcode, body func(w *packet.Writer)) []byte {
	w := packet.New(op)
	if body != nil {
		body(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

### Dispatch and client processing

<details><summary>applyMyShop — internal/game/myshop.go:86</summary>

[Source branch](../../internal/game/myshop.go#L86)

```go
case proto.MyShopSold:
		r := proto.NewReader(p)
		index, count, gold := r.U8(), r.U8(), r.U32()
		if err := r.Err(); err != nil {
			return err
		}
		s.MyShop.SoldCount, s.MyShop.SoldGold = count, gold
		s.MyShop.SoldItem = proto.InventoryItem{}
		if int(index) < proto.MyShopSlots {
			s.MyShop.SoldItem = s.MyShop.Slots[index].Item
		}
```

</details>

<details><summary>Apply — internal/game/state.go:640</summary>

[Source branch](../../internal/game/state.go#L640)

```go
case proto.MyShopBegin, proto.MyShopCancel, proto.MyShopOpen, proto.MyShopStop, proto.MyShopAdd, proto.MyShopRemove, proto.MyShopPrice, proto.MyShopSold, proto.MyShopEnter, proto.MyShopList, proto.MyShopStock, proto.MyShopBuy, proto.MyShopClosed, proto.MyShopLeave, proto.ShopBubble:
		if err := s.applyMyShop(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedPersonalMarket — internal/app/personal_market.go:138</summary>

[Source branch](../../internal/app/personal_market.go#L138)

```go
case proto.MyShopSold:
		name := a.personalMarketItemName(s.SoldItem)
		gold := fmt.Sprint(s.SoldGold)
		a.personalMarketNotice(412, map[string]string{"p": fmt.Sprintf("%d × %s", s.SoldCount, name), "b": gold})
```

</details>

## Opcode 2309

**`0x2309` — MyShopEnter**

Requests opening another player's shop and reports the entry result.

Declarations: [proto.MyShopEnter](../../internal/proto/myshop.go#L20).

Source notes: Personal markets (setup market): the request and reply opcodes of CUser::PacketMyShop (0x2301-0x230e) and the bubble broadcast 0x0523.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L177), [handleMyShop (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L265)

**S→C serializers:** [shopAck (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L95)

**Client receive paths:** [applyMyShop (internal/game/myshop.go)](../../internal/game/myshop.go#L97), [Apply (internal/game/state.go)](../../internal/game/state.go#L640), [confirmedPersonalMarket (internal/app/personal_market.go)](../../internal/app/personal_market.go#L126)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>shopAck — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L95)

```go
func shopAck(op packet.Opcode, body func(w *packet.Writer)) []byte {
	w := packet.New(op)
	if body != nil {
		body(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>MyShopEnterPacket — internal/proto/myshop.go</summary>

[Source definition](../../internal/proto/myshop.go#L93)

**Field operations in source order** — `w.U32(seller)`.

```go
func MyShopEnterPacket(seller uint32) []byte {
	w := NewWriter(MyShopEnter)
	w.U32(seller)
	return w.Bytes()
}
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L198)

**Field operations in source order** — `w.U8(uint8(result))` → `packet.U32(p[5:])` → `w.U8(idx)` → `w.U8(bag)` → `w.U8(slot)` → `w.U32(price)` → `w.U8(p[2])` → `packet.U32(p[3:])` → `w.U8(p[2])` → `w.U32(price)` → `packet.U32(p[2:])`.

```go
func (s *Session) handleMyShop(op packet.Opcode, p []byte) {
	if s.char == nil || s.player == nil {
		return
	}
	switch op {
	case opMyShopBegin:
		if s.shop.status != myShopStatusNone {
			s.endMyShop() // starting again discards the previous market
		}
		result := s.canOpenMyShop()
		s.send(shopAck(opMyShopBegin, func(w *packet.Writer) { w.U8(uint8(result)) }), "0x2301 market setup")
		if result == myShopBeginOK {
			s.closeMyShopView()
			s.shop = myShop{status: myShopStatusSetup}
			// The seller sits as soon as the setup starts.
			s.cancelMove()
			if !s.player.IsSitting() {
				s.player.SetSitting(true)
				s.broadcastNear(buildCharacterMotion(s.char.ID, MotionSitDown), "0x0506 market sit", true)
			}
		}
	case opMyShopCancel:
		s.endMyShop()
	case opMyShopOpen:
		s.openMyShop(p)
	case opMyShopStop:
		if s.shop.status != myShopStatusSelling {
			return
		}
		s.stopMyShop()
		s.send(shopAck(opMyShopStop, nil), "0x2304 market stopped")
	case opMyShopAdd:
		if len(p) < 9 || s.shop.status != myShopStatusSetup {
			return
		}
		idx, bag, slot := p[2], p[3], p[4]
		price, _ := packet.U32(p[5:])
		if int(idx) >= myShopSlots || s.shop.slots[idx].used || price == 0 || price > db.MoneyCap || bag == 0 || !isValidItemPosition(bag, slot) {
			return
		}
		i := findItem(s.items, bag, slot)
		if i < 0 || realType(s.items[i].Type) == 27 || s.items[i].Count == 0 {
			return
		}
		for _, o := range s.shop.slots {
			if o.used && o.item.UID == s.items[i].UID {
				return
			}
		}
		s.shop.slots[idx] = shopSlot{used: true, item: s.items[i], price: price}
		s.send(shopAck(opMyShopAdd, func(w *packet.Writer) { w.U8(idx); w.U8(bag); w.U8(slot); w.U32(price) }), "0x2305 market item added")
	case opMyShopRemove:
		if len(p) < 3 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		s.shop.slots[p[2]] = shopSlot{}
		s.send(shopAck(opMyShopRemove, func(w *packet.Writer) { w.U8(p[2]) }), "0x2306 market item removed")
	case opMyShopPrice:
		if len(p) < 7 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		price, _ := packet.U32(p[3:])
		if price == 0 || price > db.MoneyCap {
			return
		}
		s.shop.slots[p[2]].price = price
		s.send(shopAck(opMyShopPrice, func(w *packet.Writer) { w.U8(p[2]); w.U32(price) }), "0x2307 market price changed")
	case opMyShopEnter:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.enterMyShop(id)
		}
	case opMyShopLeave:
		s.player.setViewedShop(nil)
		s.send(shopAck(opMyShopLeave, nil), "0x230a market left")
	case opMyShopBuy:
		if len(p) >= 4 {
			s.buyFromMyShop(p[2], p[3])
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:177</summary>

[Source branch](../../server/internal/world/dispatch.go#L177)

```go
case opMyShopBegin, opMyShopCancel, opMyShopOpen, opMyShopStop, opMyShopAdd, opMyShopRemove, opMyShopPrice, opMyShopEnter, opMyShopLeave, opMyShopBuy:
		s.handleMyShop(op, p)
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go:265</summary>

[Source branch](../../server/internal/world/myshop.go#L265)

```go
case opMyShopEnter:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.enterMyShop(id)
		}
```

</details>

<details><summary>applyMyShop — internal/game/myshop.go:97</summary>

[Source branch](../../internal/game/myshop.go#L97)

```go
case proto.MyShopEnter:
		r := proto.NewReader(p)
		result, id := r.U8(), r.U32()
		if err := r.Err(); err != nil {
			return err
		}
		s.ShopView.EnterResult = result
		if result == proto.MyShopEnterOK {
			s.ShopView = ShopViewState{Seller: id, Open: true, EnterResult: result}
		}
```

</details>

<details><summary>Apply — internal/game/state.go:640</summary>

[Source branch](../../internal/game/state.go#L640)

```go
case proto.MyShopBegin, proto.MyShopCancel, proto.MyShopOpen, proto.MyShopStop, proto.MyShopAdd, proto.MyShopRemove, proto.MyShopPrice, proto.MyShopSold, proto.MyShopEnter, proto.MyShopList, proto.MyShopStock, proto.MyShopBuy, proto.MyShopClosed, proto.MyShopLeave, proto.ShopBubble:
		if err := s.applyMyShop(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedPersonalMarket — internal/app/personal_market.go:126</summary>

[Source branch](../../internal/app/personal_market.go#L126)

```go
case proto.MyShopEnter:
		if buyer.EnterResult == proto.MyShopEnterOK {
			*v = personalMarketView{selected: -1, held: -1}
			a.inventory.open = true
			if a.personalMarketUI != nil {
				a.personalMarketUI.CancelHeld()
			}
		} else if buyer.EnterResult == proto.MyShopEnterFull {
			a.personalMarketNotice(12163, nil)
		} else {
			a.personalMarketNotice(12164, nil)
		}
```

</details>

## Opcode 230a

**`0x230A` — MyShopLeave**

Leaves a visited personal shop and returns the result.

Declarations: [proto.MyShopLeave](../../internal/proto/myshop.go#L21).

Source notes: Personal markets (setup market): the request and reply opcodes of CUser::PacketMyShop (0x2301-0x230e) and the bubble broadcast 0x0523.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L177), [handleMyShop (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L270)

**S→C serializers:** [shopAck (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L95)

**Client receive paths:** [applyMyShop (internal/game/myshop.go)](../../internal/game/myshop.go#L139), [Apply (internal/game/state.go)](../../internal/game/state.go#L640), [confirmedPersonalMarket (internal/app/personal_market.go)](../../internal/app/personal_market.go#L162)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>shopAck — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L95)

```go
func shopAck(op packet.Opcode, body func(w *packet.Writer)) []byte {
	w := packet.New(op)
	if body != nil {
		body(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>updatePersonalMarketBuyer — internal/app/personal_market.go</summary>

[Source definition](../../internal/app/personal_market.go#L385)

```go
func (a *App) updatePersonalMarketBuyer(in *platform.Input, w, h int) bool {
	v := &a.personalMarket
	x, y := a.personalMarketUI.Origin(w, h)
	capture := panelPointer(in, x, y, ui.PersonalMarketWidth, ui.PersonalMarketHeight)
	if v.pending != 0 {
		return capture
	}
	switch a.personalMarketUI.Update(in, w, h, true, true) {
	case ui.PersonalMarketClose, ui.PersonalMarketCancel:
		v.held = -1
		a.sendPersonalMarket(proto.NewWriter(proto.MyShopLeave).Bytes())
		return true
	}
	b := &a.state.ShopView
	if in.Pressed && v.held < 0 {
		if cell := ui.PersonalMarketCellAt(in.MouseX-x, in.MouseY-y); cell >= 0 && b.Present[cell] {
			v.held = cell
			return true
		}
	}
	if v.held >= 0 && in.Clicked {
		cell := v.held
		v.held = -1
		ix, iy := a.inventoryUI.Origin(w, h)
		if a.inventory.open && pointInside(in, ix, iy, ui.InventoryWidth, ui.InventoryHeight) && b.Present[cell] {
			entry := b.Items[cell]
			v.selected = cell
			v.dialog = marketDialog{op: proto.MyShopBuy, index: entry.Index, price: entry.Price, item: entry.Item, seller: b.Seller}
			if entry.Item.Count > 1 {
				a.quantityUI.OpenWithValue(in.MouseX, in.MouseY, w, h, int(entry.Item.Count), 1)
			} else {
				a.confirmPersonalMarketPurchase()
			}
		}
		return true
	}
	return capture || v.held >= 0
}
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L198)

**Field operations in source order** — `w.U8(uint8(result))` → `packet.U32(p[5:])` → `w.U8(idx)` → `w.U8(bag)` → `w.U8(slot)` → `w.U32(price)` → `w.U8(p[2])` → `packet.U32(p[3:])` → `w.U8(p[2])` → `w.U32(price)` → `packet.U32(p[2:])`.

```go
func (s *Session) handleMyShop(op packet.Opcode, p []byte) {
	if s.char == nil || s.player == nil {
		return
	}
	switch op {
	case opMyShopBegin:
		if s.shop.status != myShopStatusNone {
			s.endMyShop() // starting again discards the previous market
		}
		result := s.canOpenMyShop()
		s.send(shopAck(opMyShopBegin, func(w *packet.Writer) { w.U8(uint8(result)) }), "0x2301 market setup")
		if result == myShopBeginOK {
			s.closeMyShopView()
			s.shop = myShop{status: myShopStatusSetup}
			// The seller sits as soon as the setup starts.
			s.cancelMove()
			if !s.player.IsSitting() {
				s.player.SetSitting(true)
				s.broadcastNear(buildCharacterMotion(s.char.ID, MotionSitDown), "0x0506 market sit", true)
			}
		}
	case opMyShopCancel:
		s.endMyShop()
	case opMyShopOpen:
		s.openMyShop(p)
	case opMyShopStop:
		if s.shop.status != myShopStatusSelling {
			return
		}
		s.stopMyShop()
		s.send(shopAck(opMyShopStop, nil), "0x2304 market stopped")
	case opMyShopAdd:
		if len(p) < 9 || s.shop.status != myShopStatusSetup {
			return
		}
		idx, bag, slot := p[2], p[3], p[4]
		price, _ := packet.U32(p[5:])
		if int(idx) >= myShopSlots || s.shop.slots[idx].used || price == 0 || price > db.MoneyCap || bag == 0 || !isValidItemPosition(bag, slot) {
			return
		}
		i := findItem(s.items, bag, slot)
		if i < 0 || realType(s.items[i].Type) == 27 || s.items[i].Count == 0 {
			return
		}
		for _, o := range s.shop.slots {
			if o.used && o.item.UID == s.items[i].UID {
				return
			}
		}
		s.shop.slots[idx] = shopSlot{used: true, item: s.items[i], price: price}
		s.send(shopAck(opMyShopAdd, func(w *packet.Writer) { w.U8(idx); w.U8(bag); w.U8(slot); w.U32(price) }), "0x2305 market item added")
	case opMyShopRemove:
		if len(p) < 3 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		s.shop.slots[p[2]] = shopSlot{}
		s.send(shopAck(opMyShopRemove, func(w *packet.Writer) { w.U8(p[2]) }), "0x2306 market item removed")
	case opMyShopPrice:
		if len(p) < 7 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		price, _ := packet.U32(p[3:])
		if price == 0 || price > db.MoneyCap {
			return
		}
		s.shop.slots[p[2]].price = price
		s.send(shopAck(opMyShopPrice, func(w *packet.Writer) { w.U8(p[2]); w.U32(price) }), "0x2307 market price changed")
	case opMyShopEnter:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.enterMyShop(id)
		}
	case opMyShopLeave:
		s.player.setViewedShop(nil)
		s.send(shopAck(opMyShopLeave, nil), "0x230a market left")
	case opMyShopBuy:
		if len(p) >= 4 {
			s.buyFromMyShop(p[2], p[3])
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:177</summary>

[Source branch](../../server/internal/world/dispatch.go#L177)

```go
case opMyShopBegin, opMyShopCancel, opMyShopOpen, opMyShopStop, opMyShopAdd, opMyShopRemove, opMyShopPrice, opMyShopEnter, opMyShopLeave, opMyShopBuy:
		s.handleMyShop(op, p)
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go:270</summary>

[Source branch](../../server/internal/world/myshop.go#L270)

```go
case opMyShopLeave:
		s.player.setViewedShop(nil)
		s.send(shopAck(opMyShopLeave, nil), "0x230a market left")
```

</details>

<details><summary>applyMyShop — internal/game/myshop.go:139</summary>

[Source branch](../../internal/game/myshop.go#L139)

```go
case proto.MyShopClosed, proto.MyShopLeave:
		s.ShopView = ShopViewState{}
```

</details>

<details><summary>Apply — internal/game/state.go:640</summary>

[Source branch](../../internal/game/state.go#L640)

```go
case proto.MyShopBegin, proto.MyShopCancel, proto.MyShopOpen, proto.MyShopStop, proto.MyShopAdd, proto.MyShopRemove, proto.MyShopPrice, proto.MyShopSold, proto.MyShopEnter, proto.MyShopList, proto.MyShopStock, proto.MyShopBuy, proto.MyShopClosed, proto.MyShopLeave, proto.ShopBubble:
		if err := s.applyMyShop(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedPersonalMarket — internal/app/personal_market.go:162</summary>

[Source branch](../../internal/app/personal_market.go#L162)

```go
case proto.MyShopLeave:
		*v = personalMarketView{selected: -1, held: -1}
```

</details>

## Opcode 230b

**`0x230B` — MyShopList**

Sends a visited shop's item listings to the buyer.

Declarations: [proto.MyShopList](../../internal/proto/myshop.go#L22).

Source notes: Personal markets (setup market): the request and reply opcodes of CUser::PacketMyShop (0x2301-0x230e) and the bubble broadcast 0x0523.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [myShopList (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L420)

**Client receive paths:** [applyMyShop (internal/game/myshop.go)](../../internal/game/myshop.go#L107), [Apply (internal/game/state.go)](../../internal/game/state.go#L640)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>myShopList — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L420)

**Field operations in source order** — `w.U8(uint8(count))` → `w.U8(uint8(idx))` → `w.U32(sl.price)` → `w.U8(it.Type)` → `w.U8(it.TypeID)` → `w.U8(uint8(min(it.Count, 255)))` → `w.U16(it.Quality)` → `w.Bytes(it.Gems[:])` → `w.FixedString(it.CraftName, 21)`.

```go
func (s *Session) myShopList() []byte {
	count := 0
	for _, sl := range s.shop.slots {
		if sl.used {
			count++
		}
	}
	w := packet.New(opMyShopList)
	w.U8(uint8(count))
	for idx, sl := range s.shop.slots {
		if !sl.used {
			continue
		}
		it := sl.item
		w.U8(uint8(idx))
		w.U32(sl.price)
		w.U8(it.Type)
		w.U8(it.TypeID)
		w.U8(uint8(min(it.Count, 255)))
		w.U16(it.Quality)
		w.Bytes(it.Gems[:])
		w.FixedString(it.CraftName, 21)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeMyShopList — internal/proto/myshop.go</summary>

[Source definition](../../internal/proto/myshop.go#L113)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U32()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U16()` → `r.U8()` → `r.Fixed(21)`.

```go
func DecodeMyShopList(p []byte) ([]MyShopItem, error) {
	r := NewReader(p)
	n := int(r.U8())
	if err := r.Err(); err != nil {
		return nil, err
	}
	const recordSize = 37
	if Op(p) != MyShopList || n > MyShopSlots || n*recordSize != r.Remaining() {
		return nil, fmt.Errorf("market list: invalid count %d", n)
	}
	out := make([]MyShopItem, n)
	var seen [MyShopSlots]bool
	for i := range out {
		e := &out[i]
		e.Index, e.Price = r.U8(), r.U32()
		e.Item.Type, e.Item.TypeID, e.Item.Count = r.U8(), r.U8(), uint16(r.U8())
		e.Item.Quality = r.U16()
		for j := range e.Item.Gems {
			e.Item.Gems[j] = r.U8()
		}
		e.Item.Craft = r.Fixed(21)
		if int(e.Index) >= MyShopSlots || seen[e.Index] || e.Price == 0 || e.Price > MyShopPriceMax || e.Item.Type == 0 || e.Item.Count == 0 {
			return nil, fmt.Errorf("market list: invalid item at index %d", e.Index)
		}
		seen[e.Index] = true
	}
	return out, r.Err()
}
```

```go
type MyShopItem struct {
	Index byte
	Price uint32
	Item  InventoryItem
}
```

</details>

### Dispatch and client processing

<details><summary>applyMyShop — internal/game/myshop.go:107</summary>

[Source branch](../../internal/game/myshop.go#L107)

```go
case proto.MyShopList:
		items, err := proto.DecodeMyShopList(p)
		if err != nil {
			return err
		}
		if !s.ShopView.Open {
			return nil
		}
		s.ShopView.Items, s.ShopView.Present = [proto.MyShopSlots]proto.MyShopItem{}, [proto.MyShopSlots]bool{}
		for _, it := range items {
			s.ShopView.Items[it.Index], s.ShopView.Present[it.Index] = it, true
		}
```

</details>

<details><summary>Apply — internal/game/state.go:640</summary>

[Source branch](../../internal/game/state.go#L640)

```go
case proto.MyShopBegin, proto.MyShopCancel, proto.MyShopOpen, proto.MyShopStop, proto.MyShopAdd, proto.MyShopRemove, proto.MyShopPrice, proto.MyShopSold, proto.MyShopEnter, proto.MyShopList, proto.MyShopStock, proto.MyShopBuy, proto.MyShopClosed, proto.MyShopLeave, proto.ShopBubble:
		if err := s.applyMyShop(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 230c

**`0x230C` — MyShopClosed**

Tells viewers that the shop has closed.

Declarations: [proto.MyShopClosed](../../internal/proto/myshop.go#L23).

Source notes: Personal markets (setup market): the request and reply opcodes of CUser::PacketMyShop (0x2301-0x230e) and the bubble broadcast 0x0523. to buyers

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [shopAck (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L95)

**Client receive paths:** [applyMyShop (internal/game/myshop.go)](../../internal/game/myshop.go#L139), [Apply (internal/game/state.go)](../../internal/game/state.go#L640), [confirmedPersonalMarket (internal/app/personal_market.go)](../../internal/app/personal_market.go#L159)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>shopAck — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L95)

```go
func shopAck(op packet.Opcode, body func(w *packet.Writer)) []byte {
	w := packet.New(op)
	if body != nil {
		body(w)
	}
	return w.MustFinish()
}
```

</details>

### Dispatch and client processing

<details><summary>applyMyShop — internal/game/myshop.go:139</summary>

[Source branch](../../internal/game/myshop.go#L139)

```go
case proto.MyShopClosed, proto.MyShopLeave:
		s.ShopView = ShopViewState{}
```

</details>

<details><summary>Apply — internal/game/state.go:640</summary>

[Source branch](../../internal/game/state.go#L640)

```go
case proto.MyShopBegin, proto.MyShopCancel, proto.MyShopOpen, proto.MyShopStop, proto.MyShopAdd, proto.MyShopRemove, proto.MyShopPrice, proto.MyShopSold, proto.MyShopEnter, proto.MyShopList, proto.MyShopStock, proto.MyShopBuy, proto.MyShopClosed, proto.MyShopLeave, proto.ShopBubble:
		if err := s.applyMyShop(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedPersonalMarket — internal/app/personal_market.go:159</summary>

[Source branch](../../internal/app/personal_market.go#L159)

```go
case proto.MyShopClosed:
		*v = personalMarketView{selected: -1, held: -1}
		a.personalMarketNotice(447, nil)
```

</details>

## Opcode 230d

**`0x230D` — MyShopBuy**

Requests a purchase and reports the result after server stock and balance validation.

Declarations: [proto.MyShopBuy](../../internal/proto/myshop.go#L24).

Source notes: Personal markets (setup market): the request and reply opcodes of CUser::PacketMyShop (0x2301-0x230e) and the bubble broadcast 0x0523.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L177), [handleMyShop (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L273)

**S→C serializers:** [shopAck (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L95)

**Client receive paths:** [applyMyShop (internal/game/myshop.go)](../../internal/game/myshop.go#L132), [Apply (internal/game/state.go)](../../internal/game/state.go#L640), [confirmedPersonalMarket (internal/app/personal_market.go)](../../internal/app/personal_market.go#L142), [updatePersonalMarketModal (internal/app/personal_market.go)](../../internal/app/personal_market.go#L321), [drawPersonalMarketModal (internal/app/personal_market_draw.go)](../../internal/app/personal_market_draw.go#L75)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>shopAck — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L95)

```go
func shopAck(op packet.Opcode, body func(w *packet.Writer)) []byte {
	w := packet.New(op)
	if body != nil {
		body(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>MyShopBuyPacket — internal/proto/myshop.go</summary>

[Source definition](../../internal/proto/myshop.go#L99)

**Field operations in source order** — `w.U8(index)` → `w.U8(count)`.

```go
func MyShopBuyPacket(index, count uint8) []byte {
	w := NewWriter(MyShopBuy)
	w.U8(index)
	w.U8(count)
	return w.Bytes()
}
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

<details><summary>Op — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L161)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func Op(payload []byte) Opcode {
	if len(payload) < 2 {
		return 0
	}
	return Opcode(itemstack.Base(binary.LittleEndian.Uint16(payload)))
}
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L198)

**Field operations in source order** — `w.U8(uint8(result))` → `packet.U32(p[5:])` → `w.U8(idx)` → `w.U8(bag)` → `w.U8(slot)` → `w.U32(price)` → `w.U8(p[2])` → `packet.U32(p[3:])` → `w.U8(p[2])` → `w.U32(price)` → `packet.U32(p[2:])`.

```go
func (s *Session) handleMyShop(op packet.Opcode, p []byte) {
	if s.char == nil || s.player == nil {
		return
	}
	switch op {
	case opMyShopBegin:
		if s.shop.status != myShopStatusNone {
			s.endMyShop() // starting again discards the previous market
		}
		result := s.canOpenMyShop()
		s.send(shopAck(opMyShopBegin, func(w *packet.Writer) { w.U8(uint8(result)) }), "0x2301 market setup")
		if result == myShopBeginOK {
			s.closeMyShopView()
			s.shop = myShop{status: myShopStatusSetup}
			// The seller sits as soon as the setup starts.
			s.cancelMove()
			if !s.player.IsSitting() {
				s.player.SetSitting(true)
				s.broadcastNear(buildCharacterMotion(s.char.ID, MotionSitDown), "0x0506 market sit", true)
			}
		}
	case opMyShopCancel:
		s.endMyShop()
	case opMyShopOpen:
		s.openMyShop(p)
	case opMyShopStop:
		if s.shop.status != myShopStatusSelling {
			return
		}
		s.stopMyShop()
		s.send(shopAck(opMyShopStop, nil), "0x2304 market stopped")
	case opMyShopAdd:
		if len(p) < 9 || s.shop.status != myShopStatusSetup {
			return
		}
		idx, bag, slot := p[2], p[3], p[4]
		price, _ := packet.U32(p[5:])
		if int(idx) >= myShopSlots || s.shop.slots[idx].used || price == 0 || price > db.MoneyCap || bag == 0 || !isValidItemPosition(bag, slot) {
			return
		}
		i := findItem(s.items, bag, slot)
		if i < 0 || realType(s.items[i].Type) == 27 || s.items[i].Count == 0 {
			return
		}
		for _, o := range s.shop.slots {
			if o.used && o.item.UID == s.items[i].UID {
				return
			}
		}
		s.shop.slots[idx] = shopSlot{used: true, item: s.items[i], price: price}
		s.send(shopAck(opMyShopAdd, func(w *packet.Writer) { w.U8(idx); w.U8(bag); w.U8(slot); w.U32(price) }), "0x2305 market item added")
	case opMyShopRemove:
		if len(p) < 3 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		s.shop.slots[p[2]] = shopSlot{}
		s.send(shopAck(opMyShopRemove, func(w *packet.Writer) { w.U8(p[2]) }), "0x2306 market item removed")
	case opMyShopPrice:
		if len(p) < 7 || s.shop.status != myShopStatusSetup || int(p[2]) >= myShopSlots || !s.shop.slots[p[2]].used {
			return
		}
		price, _ := packet.U32(p[3:])
		if price == 0 || price > db.MoneyCap {
			return
		}
		s.shop.slots[p[2]].price = price
		s.send(shopAck(opMyShopPrice, func(w *packet.Writer) { w.U8(p[2]); w.U32(price) }), "0x2307 market price changed")
	case opMyShopEnter:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.enterMyShop(id)
		}
	case opMyShopLeave:
		s.player.setViewedShop(nil)
		s.send(shopAck(opMyShopLeave, nil), "0x230a market left")
	case opMyShopBuy:
		if len(p) >= 4 {
			s.buyFromMyShop(p[2], p[3])
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:177</summary>

[Source branch](../../server/internal/world/dispatch.go#L177)

```go
case opMyShopBegin, opMyShopCancel, opMyShopOpen, opMyShopStop, opMyShopAdd, opMyShopRemove, opMyShopPrice, opMyShopEnter, opMyShopLeave, opMyShopBuy:
		s.handleMyShop(op, p)
```

</details>

<details><summary>handleMyShop — server/internal/world/myshop.go:273</summary>

[Source branch](../../server/internal/world/myshop.go#L273)

```go
case opMyShopBuy:
		if len(p) >= 4 {
			s.buyFromMyShop(p[2], p[3])
		}
```

</details>

<details><summary>applyMyShop — internal/game/myshop.go:132</summary>

[Source branch](../../internal/game/myshop.go#L132)

```go
case proto.MyShopBuy:
		r := proto.NewReader(p)
		result := r.U8()
		if err := r.Err(); err != nil {
			return err
		}
		s.ShopView.BuyResult = result
```

</details>

<details><summary>Apply — internal/game/state.go:640</summary>

[Source branch](../../internal/game/state.go#L640)

```go
case proto.MyShopBegin, proto.MyShopCancel, proto.MyShopOpen, proto.MyShopStop, proto.MyShopAdd, proto.MyShopRemove, proto.MyShopPrice, proto.MyShopSold, proto.MyShopEnter, proto.MyShopList, proto.MyShopStock, proto.MyShopBuy, proto.MyShopClosed, proto.MyShopLeave, proto.ShopBubble:
		if err := s.applyMyShop(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedPersonalMarket — internal/app/personal_market.go:142</summary>

[Source branch](../../internal/app/personal_market.go#L142)

```go
case proto.MyShopBuy:
		buy := v.purchase
		v.purchase = marketDialog{}
		switch buyer.BuyResult {
		case proto.MyShopBuyOK:
			name := a.personalMarketItemName(buy.item)
			gold := fmt.Sprint(uint64(buy.price) * uint64(buy.item.Count))
			a.personalMarketNotice(415, map[string]string{"p": fmt.Sprintf("%d × %s", buy.item.Count, name), "b": gold})
		case proto.MyShopBuyNoMoney:
			a.personalMarketNotice(12165, nil)
		case proto.MyShopBuySellerCap:
			a.personalMarketNotice(469, nil)
		case proto.MyShopBuyNoRoom:
			a.personalMarketNotice(406, nil)
		default:
			a.personalMarketNotice(413, nil)
		}
```

</details>

<details><summary>updatePersonalMarketModal — internal/app/personal_market.go:321</summary>

[Source branch](../../internal/app/personal_market.go#L321)

```go
case proto.MyShopBuy:
		b := &a.state.ShopView
		entry := b.Items[d.index]
		if !b.Open || b.Seller != d.seller || !b.Present[d.index] || entry.Price != d.price || entry.Item.Type != d.item.Type || entry.Item.TypeID != d.item.TypeID {
			v.dialog, v.confirming = marketDialog{}, false
			a.marketConfirm.Visible = false
			a.personalMarketNotice(413, nil)
			return true
		}
		if v.confirming {
			result := a.marketConfirm.Update(in, w, h)
			if result == ui.MessageNone {
				return true
			}
			v.dialog, v.confirming = marketDialog{}, false
			if result == ui.MessageOK {
				v.purchase = d
				a.sendPersonalMarket(proto.MyShopBuyPacket(d.index, uint8(d.item.Count)))
			}
			return true
		}
		count := a.quantityUI.Update(in)
		if count == 0 {
			return true
		}
		if count < 0 {
			v.dialog = marketDialog{}
			return true
		}
		v.dialog.item.Count = uint16(count)
		a.confirmPersonalMarketPurchase()
```

</details>

<details><summary>drawPersonalMarketModal — internal/app/personal_market_draw.go:75</summary>

[Source branch](../../internal/app/personal_market_draw.go#L75)

```go
case proto.MyShopBuy:
		a.tooltip = nil
		if a.personalMarket.confirming {
			a.marketConfirm.Draw(a.sprites, a.font, w, h)
			return
		}
		q := a.quantityUI
		q.Draw(a.sprites, a.font)
```

</details>

## Opcode 230e

**`0x230E` — MyShopStock**

Updates the owner's shop stock view.

Declarations: [proto.MyShopStock](../../internal/proto/myshop.go#L25).

Source notes: Personal markets (setup market): the request and reply opcodes of CUser::PacketMyShop (0x2301-0x230e) and the bubble broadcast 0x0523. to buyers: index, new count

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [shopAck (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L95)

**Client receive paths:** [applyMyShop (internal/game/myshop.go)](../../internal/game/myshop.go#L119), [Apply (internal/game/state.go)](../../internal/game/state.go#L640), [confirmedPersonalMarket (internal/app/personal_market.go)](../../internal/app/personal_market.go#L165)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>shopAck — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L95)

```go
func shopAck(op packet.Opcode, body func(w *packet.Writer)) []byte {
	w := packet.New(op)
	if body != nil {
		body(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

### Dispatch and client processing

<details><summary>applyMyShop — internal/game/myshop.go:119</summary>

[Source branch](../../internal/game/myshop.go#L119)

```go
case proto.MyShopStock:
		r := proto.NewReader(p)
		index, count := r.U8(), r.U8()
		if err := r.Err(); err != nil {
			return err
		}
		if int(index) < proto.MyShopSlots && s.ShopView.Present[index] {
			if count == 0 {
				s.ShopView.Present[index] = false
			} else {
				s.ShopView.Items[index].Item.Count = uint16(count)
			}
		}
```

</details>

<details><summary>Apply — internal/game/state.go:640</summary>

[Source branch](../../internal/game/state.go#L640)

```go
case proto.MyShopBegin, proto.MyShopCancel, proto.MyShopOpen, proto.MyShopStop, proto.MyShopAdd, proto.MyShopRemove, proto.MyShopPrice, proto.MyShopSold, proto.MyShopEnter, proto.MyShopList, proto.MyShopStock, proto.MyShopBuy, proto.MyShopClosed, proto.MyShopLeave, proto.ShopBubble:
		if err := s.applyMyShop(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedPersonalMarket — internal/app/personal_market.go:165</summary>

[Source branch](../../internal/app/personal_market.go#L165)

```go
if v.selected >= 0 && (op == proto.MyShopRemove && !s.Slots[v.selected].Used || op == proto.MyShopStock && !buyer.Present[v.selected]) {
		v.selected = -1
	}
```

</details>
