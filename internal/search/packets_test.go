package search

import (
	"testing"

	"github.com/dmikalova/keyforge-data/card"
)

// TestCardPacketsMember checks that each card of a rule model is in its
// packet, a member card without weight too, and that a naive Bayes model
// keeps only its signature and common cards.
func TestCardPacketsMember(t *testing.T) {
	got := cardPackets([]card.Packet{
		{Name: "Shadys", Confidence: "high", MinScore: 1, Cards: []card.PacketCard{
			{Title: "Shadys", Signature: true, Weight: 0.75},
			{Title: "Purse-a-phone", In: 0.1},
			{AnyOf: []string{"Rad Penny"}, Weight: 0.5, In: 0.1},
		}},
		{Name: "Bayes", Confidence: "high", Cards: []card.PacketCard{
			{Title: "Rare", In: 0.1}, {Title: "Sig", Signature: true},
		}},
	})
	for _, title := range []string{"Shadys", "Purse-a-phone", "Rad Penny", "Sig"} {
		if len(got[title]) != 1 {
			t.Errorf("%s: %v", title, got[title])
		}
	}
	if len(got["Rare"]) != 0 {
		t.Errorf("Rare: %v", got["Rare"])
	}
}
