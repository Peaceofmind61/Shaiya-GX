package proto

import (
	"crypto/sha256"
	"encoding/binary"
)

const ExchangeTokenSize = 16
const ExchangeRevisionSize = ExchangeTokenSize + 8
const ExchangeProofSize = ExchangeTokenSize + sha256.Size

type ExchangeSnapshot struct {
	Money uint32
	Items [ExchangeSlots]ExchangeItem
}

// ExchangeProof binds consent to the unique server revision and the exact
// visible offers, ordered by character ID identically on both clients.
func ExchangeProof(token [ExchangeTokenSize]byte, idA, idB uint32, a, b ExchangeSnapshot) [ExchangeProofSize]byte {
	if idA > idB {
		idA, idB, a, b = idB, idA, b, a
	}
	data := append([]byte("GX exchange offer v1\x00"), token[:]...)
	for _, entry := range []struct {
		id    uint32
		offer ExchangeSnapshot
	}{{idA, a}, {idB, b}} {
		data = binary.LittleEndian.AppendUint32(data, entry.id)
		data = binary.LittleEndian.AppendUint32(data, entry.offer.Money)
		for _, it := range entry.offer.Items {
			data = append(data, it.Type, it.TypeID)
			data = binary.LittleEndian.AppendUint16(data, it.Count)
			data = binary.LittleEndian.AppendUint16(data, it.Quality)
			data = append(data, it.Gems[:]...)
			var craft [21]byte
			copy(craft[:], it.Craft)
			data = append(data, craft[:]...)
		}
	}
	digest := sha256.Sum256(data)
	var proof [ExchangeProofSize]byte
	copy(proof[:], token[:])
	copy(proof[ExchangeTokenSize:], digest[:])
	return proof
}

func ExchangeReadyProofPacket(value uint8, proof [ExchangeProofSize]byte) []byte {
	w := NewWriter(ExchangeReady)
	w.U8(value)
	w.Raw(proof[:])
	return w.Bytes()
}
func ExchangeConfirmProofPacket(value bool, proof [ExchangeProofSize]byte) []byte {
	w := NewWriter(ExchangeConfirm)
	if value {
		w.U8(1)
	} else {
		w.U8(0)
	}
	w.Raw(proof[:])
	return w.Bytes()
}

// ExchangeUpdateRevision identifies an extended readiness/confirmation update.
func ExchangeUpdateRevision(p []byte) (uint64, bool) {
	if len(p) != 4+ExchangeRevisionSize {
		return 0, false
	}
	return binary.LittleEndian.Uint64(p[4+ExchangeTokenSize:]), true
}
