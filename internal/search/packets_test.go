package search

import (
	"testing"

	"github.com/dmikalova/keyforge-data/card"
)

func TestCardPackets(t *testing.T) {
	e, err := New(&card.Dataset{
		Cards: []card.Card{
			{ID: "clock-logos", Title: "Clock", House: "logos", Type: "artifact"},
			{ID: "gear-logos", Title: "Gear", House: "logos", Type: "artifact"},
			{ID: "cog-logos", Title: "Cog", House: "logos", Type: "artifact"},
			{ID: "epic-poem-saurian", Title: "Epic Poem", House: "saurian", Type: "action"},
			{ID: "decadence-saurian", Title: "Decadence", House: "saurian", Type: "action"},
			{ID: "exile-saurian", Title: "Exile", House: "saurian", Type: "action"},
		},
		Packets: []card.Packet{
			{
				Name: "Clocks", Confidence: "high", Cards: []card.PacketCard{
					{Title: "Clock", Signature: true, In: 0.1},
					{Title: "Gear", In: 0.25},
					{Title: "Cog", In: 0.24},
					{Signature: true, In: 0.9},
				},
			},
			{
				Name: "Dino Piñata", Confidence: "high", Cards: []card.PacketCard{
					{AnyOf: []string{"Epic Poem", "Decadence"}, Min: 1, Signature: true, In: 0.7},
					{AnyOf: []string{"Epic Poem", "Decadence", "Exile"}, Min: 2, In: 0.1},
				},
			},
			{
				Name:       "Unknown",
				Confidence: "none",
				Cards:      []card.PacketCard{{Title: "Cog", Signature: true}},
			},
			{
				Name:       "Leader",
				Confidence: card.PacketLow,
				Cards:      []card.PacketCard{{Title: "Clock", In: 0.9}},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	names := func(title string) []string {
		var out []string
		for _, p := range e.CardPackets(&card.Card{Title: title}) {
			out = append(out, p.Name)
		}

		return out
	}

	if got := names("Clock"); len(got) != 2 || got[0] != "Clocks" || got[1] != "Leader" {
		t.Errorf("Clock = %v", got)
	}

	if got := names("Gear"); len(got) != 1 {
		t.Errorf("Gear = %v", got)
	}

	if got := names("Cog"); len(got) != 0 {
		t.Errorf("Cog = %v", got)
	}

	// A list feature names each of its titles. A rare list feature names
	// none.
	for _, title := range []string{"Epic Poem", "Decadence"} {
		if got := names(title); len(got) != 1 || got[0] != "Dino Piñata" {
			t.Errorf("%s = %v", title, got)
		}
	}

	if got := names("Exile"); len(got) != 0 {
		t.Errorf("Exile = %v", got)
	}

	if got := names(""); len(got) != 0 {
		t.Errorf("a feature without a title = %v", got)
	}
}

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
