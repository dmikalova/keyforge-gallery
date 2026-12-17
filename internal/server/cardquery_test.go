package server_test

import (
	"regexp"
	"testing"

	"github.com/dmikalova/keyforge-data/cardquery"

	"github.com/dmikalova/keyforge-gallery/internal/fixture"
	"github.com/dmikalova/keyforge-gallery/internal/web"
)

// galleryOnly finds the terms that only the gallery has: the directives,
// the fields of a printing variant, and the flags of the gallery catalog.
// A deck card object has one printing and no packet, so card() lacks them.
var galleryOnly = regexp.MustCompile(
	`\b(sort|print|order|unique|seed|limit|language|lang|notes?|packet):` +
		`|\bis:(mv|packet|note|copies\d|community|vaultassault)\b`,
)

// TestSyntaxInCardQuery checks that each query of the search examples page
// also works in card() of decks.keyforge.cards, which uses the card query
// language of keyforge-data (ADR 0015).
func TestSyntaxInCardQuery(t *testing.T) {
	t.Parallel()

	ds, err := fixture.Dataset()
	if err != nil {
		t.Fatal(err)
	}

	var items []*cardquery.Item

	for i := range ds.Cards {
		c := &ds.Cards[i]
		for j := range c.Printings {
			items = append(items, &cardquery.Item{
				Card: c, Printing: &c.Printings[j], DeckHouse: cardquery.HouseOf(c),
			})
		}
	}

	var values []string
	for _, s := range ds.Sets {
		values = append(values, s.Code, s.Slug, s.Name)
	}

	reg, err := cardquery.New(items, values, func(slug string) []string {
		for _, s := range ds.Sets {
			if s.Slug == slug {
				return []string{s.Code, s.Slug, s.Name}
			}
		}

		return []string{slug}
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, q := range web.SyntaxQueries() {
		if galleryOnly.MatchString(q) {
			continue
		}

		if _, err := reg.Parse(q); err != nil {
			t.Errorf("syntax page query %q in card(): %v", q, err)
		}
	}
}
