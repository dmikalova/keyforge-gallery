package search

import (
	"slices"
	"testing"

	"github.com/dmikalova/keyforge-data/card"

	"github.com/dmikalova/keyforge-gallery/internal/fixture"
)

// TestShownRarity checks that a skybeast is rarity:skybeast, not
// rarity:special, and that the site no longer offers is:skybeast.
func TestShownRarity(t *testing.T) {
	ds, err := fixture.Dataset()
	if err != nil {
		t.Fatal(err)
	}

	c := ds.Cards[0]
	c.ID, c.Title, c.Group, c.House = "sky", "Sky Test Beast", "skybeast", ""
	c.Printings = []card.Printing{{Set: c.Printings[0].Set, Number: "S1", Rarity: "Special"}}
	ds.Cards = append(ds.Cards, c)

	e, err := New(ds)
	if err != nil {
		t.Fatal(err)
	}

	for q, want := range map[string]bool{
		"rarity:skybeast": true, "rarity:special": false, "is:skybeast": true,
	} {
		res, err := e.Search(q)
		if err != nil {
			t.Fatal(q, err)
		}

		found := slices.ContainsFunc(res.Items, func(it Item) bool { return it.Card.ID == "sky" })
		if found != want {
			t.Errorf("%s finds the skybeast: %v, want %v", q, found, want)
		}
	}

	if slices.Contains(OfferedFlags(), "skybeast") || slices.Contains(OfferedFlags(), FlagAnomaly) {
		t.Errorf("offered flags = %v", OfferedFlags())
	}
}
