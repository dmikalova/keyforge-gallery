package search

import (
	"slices"
	"testing"

	kfui "github.com/dmikalova/keyforge-ui"

	"github.com/dmikalova/keyforge-gallery/internal/fixture"
)

func darknessEngine(t *testing.T) *Engine {
	t.Helper()

	ds, err := fixture.WithCertainDarkness()
	if err != nil {
		t.Fatal(err)
	}

	e, err := New(ds)
	if err != nil {
		t.Fatal(err)
	}

	return e
}

var darknessIDs = []string{
	"black-razor-darkness", "mark-of-the-dark-darkness", "seething-corruption-darkness",
}

func TestCertainDarknessSearch(t *testing.T) {
	e := darknessEngine(t)
	cases := []struct {
		q    string
		want []string
	}{
		{"set:cd", darknessIDs},
		{`set:"Certain Darkness"`, darknessIDs},
		{"s:certaindarkness", darknessIDs},
		{"house:darkness", darknessIDs},
		{"t:creature set:cd", []string{"black-razor-darkness"}},
		{"h:darkness t:upgrade", []string{"mark-of-the-dark-darkness"}},
		{"h:darkness p:3", []string{"black-razor-darkness"}},
		{"h:darkness a:1", []string{"mark-of-the-dark-darkness", "seething-corruption-darkness"}},
		{"h:darkness tr:nothing", []string{"black-razor-darkness"}},
		{"h:darkness k:skirmish", []string{"black-razor-darkness"}},
		{"h:darkness ab:fate", []string{"seething-corruption-darkness"}},
		{"r:rare s:cd", []string{"mark-of-the-dark-darkness"}},
		{`art:"Marko Fiedler"`, []string{"seething-corruption-darkness"}},
		{`fl:inevitability`, []string{"seething-corruption-darkness"}},
		{"is:mv s:cd", nil},
		{"is:mv h:darkness", nil},
	}

	for _, c := range cases {
		r, err := e.Search(c.q)
		if err != nil {
			t.Errorf("%q: %v", c.q, err)

			continue
		}

		var got []string
		for _, it := range r.Items {
			got = append(got, it.Card.ID)
		}

		slices.Sort(got)

		if !slices.Equal(got, c.want) {
			t.Errorf("%q = %v, want %v", c.q, got, c.want)
		}
	}
}

// TestCertainDarknessCard checks that a Certain Darkness card is a card of
// the game with a house, and not a Master Vault card.
func TestCertainDarknessCard(t *testing.T) {
	e := darknessEngine(t)
	r := mustSearch(t, e, "n:\"black razor\"")

	if len(r.Items) != 1 {
		t.Fatalf("n:\"black razor\" = %d results, want 1", len(r.Items))
	}

	c := r.Items[0].Card
	p := r.Items[0].Printing

	if c.House != HouseDarkness || c.Type != "creature" || c.Power == nil || c.Power.N != 3 ||
		c.Keywords["splash-attack"] != 3 || !slices.Contains(c.Abilities, "fight") {
		t.Errorf("card = %+v", c)
	}

	if p.Set != SetCertainDarkness || p.Number != "003" || p.Rarity != "Uncommon" ||
		p.Image != kfui.ArtURL(
			"certaindarkness/003-black-razor.webp",
		) || p.Artist != "Arthur Magalhaes" {
		t.Errorf("printing = %+v", p)
	}

	if IsVariant(c) || IsMasterVault(c) {
		t.Errorf(
			"IsVariant = %t, IsMasterVault = %t, want both false",
			IsVariant(c),
			IsMasterVault(c),
		)
	}

	if e.Variant(c.ID) != nil || e.CardPackets(c) != nil {
		t.Error("a Certain Darkness card has variant data or packets")
	}
}

// TestCertainDarknessFacets checks the set after the variant sets, the
// Darkness house after the Master Vault houses, and the Master Vault flag.
func TestCertainDarknessFacets(t *testing.T) {
	e := darknessEngine(t)
	f := mustSearch(t, e, "").Facets

	last := f.Sets[len(f.Sets)-1]
	if last.Value != "CD" || last.Label != "Certain Darkness" || last.Key != SetCertainDarkness ||
		last.N != len(darknessIDs) {
		t.Errorf("last set = %+v, want Certain Darkness", last)
	}

	var houses []string
	for _, c := range f.Houses {
		houses = append(houses, c.Value)
	}

	if i := slices.Index(houses, HouseDarkness); i < 0 || i != len(houses)-2 ||
		houses[len(houses)-1] != HouseNone {
		t.Errorf("houses = %v, want darkness before none", houses)
	}

	i := slices.IndexFunc(f.Flags, func(c Count) bool { return c.Value == FlagMV })
	if i < 0 || f.Flags[i].N != e.Len()-len(variantIDs)-len(darknessIDs) {
		t.Errorf("flags = %+v, want Master Vault without the Certain Darkness cards", f.Flags)
	}
}

// TestCertainDarknessSortsAfterTheHouses checks the default sort: the
// Darkness cards come after the cards of the Master Vault houses and before
// the cards without a house.
func TestCertainDarknessSortsAfterTheHouses(t *testing.T) {
	e := darknessEngine(t)
	items := mustSearch(t, e, "").Items

	first := slices.IndexFunc(items, func(it Item) bool { return it.Card.House == HouseDarkness })
	lastHouse := -1
	firstNone := len(items)

	for i, it := range items {
		switch {
		case it.Card.House == "":
			firstNone = min(firstNone, i)
		case it.Card.House != HouseDarkness:
			lastHouse = i
		}
	}

	if first < 0 || first < lastHouse || first > firstNone {
		t.Errorf("first Darkness card at %d, last house card at %d, first houseless at %d",
			first, lastHouse, firstNone)
	}
}
