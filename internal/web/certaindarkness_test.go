package web

import (
	"slices"
	"strings"
	"testing"

	"github.com/dmikalova/keyforge-data/card"
	kfui "github.com/dmikalova/keyforge-ui"

	"github.com/dmikalova/keyforge-gallery/internal/fixture"
	"github.com/dmikalova/keyforge-gallery/internal/search"
)

// TestFacetsOfCertainDarkness checks that the house and the set sidebars
// list Darkness and Certain Darkness only when the results are all Darkness
// cards or the query uses the value.
func TestFacetsOfCertainDarkness(t *testing.T) {
	ds, err := fixture.WithCertainDarkness()
	if err != nil {
		t.Fatal(err)
	}

	e, err := search.New(ds)
	if err != nil {
		t.Fatal(err)
	}

	terms := func(q, group string) []string {
		r, err := e.Search(q)
		if err != nil {
			t.Fatal(err)
		}

		var out []string

		for _, g := range NewFacets(e, q, r.Facets) {
			if g.Name == group {
				for _, l := range append(g.Counts, g.More...) {
					out = append(out, strings.ToLower(l.Term))
				}
			}
		}

		return out
	}

	for _, tc := range []struct {
		q, group, term string
		want           bool
	}{
		{"", "Set", "s:cd", false},
		{"h:darkness", "Set", "s:cd", true},
		{"s:cd", "Set", "s:cd", true},
		{"", "House", "h:darkness", false},
		{"t:creature", "House", "h:darkness", false},
		{"s:cd", "House", "h:darkness", true},
		{"t:creature s:cd", "House", "h:darkness", true},
		{"h:darkness", "House", "h:darkness", true},
		{"h:darkness or h:dis", "House", "h:darkness", true},
		{"-h:darkness", "House", "h:darkness", true},
	} {
		if got := slices.Contains(terms(tc.q, tc.group), tc.term); got != tc.want {
			t.Errorf("%q: %s row %s = %t, want %t", tc.q, tc.group, tc.term, got, tc.want)
		}
	}
}

func TestSetIconOfCertainDarkness(t *testing.T) {
	i := facetIcon("Set", search.SetCertainDarkness, "Certain Darkness")
	if i.URL != kfui.Icon("set/certaindarkness.svg") || !i.Mask ||
		i.Label != "Certain Darkness" {
		t.Errorf("icon = %+v, want the Certain Darkness set icon", i)
	}
}

// TestCardViewOfACertainDarknessCard checks the house and the set of a
// Certain Darkness card, and that it has no link to the decks.
func TestCardViewOfACertainDarknessCard(t *testing.T) {
	c := &card.Card{
		ID: "black-razor-darkness", Title: "Black Razor", House: search.HouseDarkness,
		Type: "creature", Power: &card.Power{N: 3},
		Printings: []card.Printing{{
			Set: search.SetCertainDarkness, Number: "003", Rarity: "Uncommon",
			Image: kfui.ArtURL("certaindarkness/003-black-razor.webp"),
		}},
	}
	v := NewCardView(c, 0, search.Labels{},
		func(string) (string, string) { return "CD", "Certain Darkness" },
		func(string) *card.Card { return nil })

	if v.House.Value != "Darkness" || v.House.Term != "house:darkness" {
		t.Errorf("house = %+v", v.House)
	}

	if v.DecksURL != "" {
		t.Errorf("DecksURL = %q, want none", v.DecksURL)
	}

	if len(v.Prints) != 1 ||
		v.Prints[0].Set.Icon.URL != kfui.Icon("set/certaindarkness.svg") {
		t.Errorf("prints = %+v", v.Prints)
	}
}
