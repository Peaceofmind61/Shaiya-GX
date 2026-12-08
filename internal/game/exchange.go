package game

import (
	"encoding/binary"
	"fmt"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

type ExchangeOwnOffer struct {
	Source [2]uint8
	Item   proto.ExchangeItem
}
type ExchangeState struct {
	InviteID                                           uint32
	InviteSerial, AnswerSerial, EndSerial              uint64
	Answer, EndResult                                  uint8
	Active                                             bool
	PartnerID                                          uint32
	Token                                              [proto.ExchangeTokenSize]byte
	TokenValid                                         bool
	Revision                                           uint64
	Own                                                [proto.ExchangeSlots]ExchangeOwnOffer
	Other                                              [proto.ExchangeSlots]proto.ExchangeItem
	OwnMoney, OtherMoney                               uint32
	OwnReady, OtherReady, OwnConfirmed, OtherConfirmed bool
	PendingRemove                                      [proto.ExchangeSlots]bool
	Desync                                             bool
}

// ExchangeProof covers exactly the offers currently represented on screen.
func (s *State) ExchangeProof() ([proto.ExchangeProofSize]byte, bool) {
	x := &s.Exchange
	if !x.Active || !x.TokenValid || s.SelfID == 0 || x.PartnerID == 0 {
		return [proto.ExchangeProofSize]byte{}, false
	}
	own, other := proto.ExchangeSnapshot{Money: x.OwnMoney}, proto.ExchangeSnapshot{Money: x.OtherMoney}
	for i := range own.Items {
		own.Items[i] = x.Own[i].Item
		other.Items[i] = x.Other[i]
	}
	return proto.ExchangeProof(x.Token, s.SelfID, x.PartnerID, own, other), true
}

// MarkExchangeRemove records only the in-flight request, never the offered item.
// Rapture's removal acknowledgement carries a slot but no side; this identifies
// the local removal in the common nonconcurrent case.
func (s *State) MarkExchangeRemove(slot uint8) {
	if slot < proto.ExchangeSlots {
		s.Exchange.PendingRemove[slot] = true
	}
}
func (s *State) applyExchange(p []byte) error {
	x := &s.Exchange
	switch proto.Op(p) {
	case proto.ExchangeRequest:
		id, err := proto.DecodeExchangeID(p)
		if err != nil {
			return err
		}
		x.InviteID = id
		x.InviteSerial++
	case proto.ExchangeAnswer:
		value, err := proto.DecodeExchangeByte(p)
		if err != nil {
			return err
		}
		x.Answer = value
		x.AnswerSerial++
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
		if len(p) == 7+proto.ExchangeRevisionSize {
			copy(x.Token[:], p[7:7+proto.ExchangeTokenSize])
			x.Revision = binary.LittleEndian.Uint64(p[7+proto.ExchangeTokenSize:])
			x.TokenValid = x.Revision != 0
		}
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
	case proto.ExchangeReady, proto.ExchangeConfirm:
		if revision, ok := proto.ExchangeUpdateRevision(p); ok && revision < x.Revision {
			return nil
		}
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
	case proto.ExchangeRemove:
		v, err := proto.DecodeExchangeUpdate(p)
		if err != nil {
			return err
		}
		if v.Value >= proto.ExchangeSlots || (v.Kind != 1 && v.Kind != 2) {
			return fmt.Errorf("invalid exchange removal %d/%d", v.Kind, v.Value)
		}
		if v.Kind == 1 {
			x.Own[v.Value] = ExchangeOwnOffer{}
			x.PendingRemove[v.Value] = false
		} else {
			x.Other[v.Value] = proto.ExchangeItem{}
		}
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
	}
	if op := proto.Op(p); (op == proto.ExchangeReady || op == proto.ExchangeConfirm) && len(p) == 4+proto.ExchangeRevisionSize {
		revision := binary.LittleEndian.Uint64(p[4+proto.ExchangeTokenSize:])
		if revision > x.Revision {
			copy(x.Token[:], p[4:4+proto.ExchangeTokenSize])
			x.Revision, x.TokenValid = revision, true
		}
	}
	if op := proto.Op(p); op == proto.ExchangeAdd || op == proto.ExchangeRemove || op == proto.ExchangeAddMoney || op == proto.ExchangeAddDest {
		// GX appends a token to each complete offer update. Legacy/short
		// updates cannot safely authorize readiness or confirmation.
		base := 0
		switch op {
		case proto.ExchangeAdd:
			r := proto.NewReader(p)
			r.U8()
			r.U8()
			r.Count()
			r.U8()
			base = len(p) - r.Remaining()
		case proto.ExchangeRemove:
			base = 4
		case proto.ExchangeAddMoney:
			base = 7
		case proto.ExchangeAddDest:
			r := proto.NewReader(p)
			r.U8()
			r.U8()
			r.U8()
			r.Count()
			r.U16()
			r.Fixed(6)
			r.Fixed(21)
			base = len(p) - r.Remaining()
		}
		if len(p) == base+proto.ExchangeRevisionSize {
			revision := binary.LittleEndian.Uint64(p[base+proto.ExchangeTokenSize:])
			if revision > x.Revision {
				copy(x.Token[:], p[base:base+proto.ExchangeTokenSize])
				x.Revision, x.TokenValid = revision, true
			} else if revision == 0 {
				x.TokenValid = false
			}
		} else {
			x.TokenValid = false
		}
	}
	return nil
}
