package proto

import "testing"

func TestExchangeProofBindsBothOffersAndRevision(t *testing.T) {
	token := [ExchangeTokenSize]byte{1}
	a, b := ExchangeSnapshot{Money: 50}, ExchangeSnapshot{Money: 75}
	a.Items[2] = ExchangeItem{Type: 1, TypeID: 2, Count: 3, Quality: 4, Gems: [6]uint8{1, 2}, Craft: "1234567890"}
	proof := ExchangeProof(token, 10, 20, a, b)
	if reverse := ExchangeProof(token, 20, 10, b, a); proof != reverse {
		t.Fatal("participant order changed proof")
	}
	different := b
	different.Money++
	if proof == ExchangeProof(token, 10, 20, a, different) {
		t.Fatal("money not bound")
	}
	different = a
	different.Items[2].Gems[0]++
	if proof == ExchangeProof(token, 10, 20, different, b) {
		t.Fatal("item identity not bound")
	}
	token[0]++
	if proof == ExchangeProof(token, 10, 20, a, b) {
		t.Fatal("revision not bound")
	}
}
