package search

import (
	"testing"

	"github.com/dmikalova/keyforge-data/card"
	"github.com/dmikalova/keyforge-data/sets"
)

// TestSetFacetIsInSetNumberOrder checks that the set facet follows the set
// number, not the release date: Vault Masters 2023 came out before Winds of
// Exchange, but its number is higher.
func TestSetFacetIsInSetNumberOrder(t *testing.T) {
	woe, _ := sets.BySlug("windsofexchange")
	vm23, _ := sets.BySlug("vaultmasters2023")
	if vm23.Released >= woe.Released {
		t.Fatalf(
			"the test needs VM23 (%s) to come out before WoE (%s)",
			vm23.Released,
			woe.Released,
		)
	}

	e, err := New(&card.Dataset{
		Version: "test",
		Sets:    []sets.Set{woe, vm23},
		Cards: []card.Card{{
			ID: "troll", Title: "Troll", Folded: "troll", House: "brobnar", Type: "creature",
			Printings: []card.Printing{
				{Set: vm23.Slug, Number: "1", Rarity: "Rare"},
				{Set: woe.Slug, Number: "1", Rarity: "Rare"},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	res, err := e.Search("troll")
	if err != nil {
		t.Fatal(err)
	}

	var got []string
	for _, c := range res.Facets.Sets {
		got = append(got, c.Value)
	}

	if len(got) != 2 || got[0] != woe.Code || got[1] != vm23.Code {
		t.Errorf("sets = %v, want %s then %s", got, woe.Code, vm23.Code)
	}
}
