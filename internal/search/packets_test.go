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
				Name: "Clocks", Confidence: "high", MinScore: 1, Cards: []card.PacketCard{
					{Title: "Clock", Weight: 1},
					{Title: "Gear", Weight: 0.5},
					{Weight: 1},
				},
			},
			{
				Name: "Dino Piñata", Confidence: "high", MinScore: 1, Cards: []card.PacketCard{
					{AnyOf: []string{"Epic Poem", "Decadence"}, Min: 1, Weight: 1},
				},
			},
			{
				Name:       "Unknown",
				Confidence: "none",
				MinScore:   1,
				Cards:      []card.PacketCard{{Title: "Cog", Weight: 1}},
			},
			{
				Name:       "No model",
				Confidence: "high",
				Cards:      []card.PacketCard{{Title: "Exile", Weight: 1}},
			},
			{
				Name:       "Leader",
				Confidence: card.PacketLow,
				MinScore:   1,
				Cards:      []card.PacketCard{{Title: "Clock", Weight: 1}},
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

	// A packet with confidence "none" or without a model (MinScore 0)
	// names no card.
	for _, title := range []string{"Cog", "Exile"} {
		if got := names(title); len(got) != 0 {
			t.Errorf("%s = %v", title, got)
		}
	}

	// A list feature names each of its titles.
	for _, title := range []string{"Epic Poem", "Decadence"} {
		if got := names(title); len(got) != 1 || got[0] != "Dino Piñata" {
			t.Errorf("%s = %v", title, got)
		}
	}

	if got := names(""); len(got) != 0 {
		t.Errorf("a feature without a title = %v", got)
	}
}

// TestCardPacketsMember checks that each card of a rule model is in its
// packet, a member card without weight too.
func TestCardPacketsMember(t *testing.T) {
	got := cardPackets([]card.Packet{
		{Name: "Shadys", Confidence: "high", MinScore: 1, Cards: []card.PacketCard{
			{Title: "Shadys", Weight: 0.75},
			{Title: "Purse-a-phone"},
			{AnyOf: []string{"Rad Penny"}, Weight: 0.5},
		}},
	})
	for _, title := range []string{"Shadys", "Purse-a-phone", "Rad Penny"} {
		if len(got[title]) != 1 {
			t.Errorf("%s: %v", title, got[title])
		}
	}
}
