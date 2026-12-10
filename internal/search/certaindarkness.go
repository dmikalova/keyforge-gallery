package search

import (
	"strings"

	"github.com/dmikalova/keyforge-data/card"
	"github.com/dmikalova/keyforge-data/derive"
	"github.com/dmikalova/keyforge-data/query"
)

// The set and the house of the Certain Darkness cards. Certain Darkness is
// an official event set, not in Master Vault. Its cards are cards of the
// game: they have a house, a type, stats, and a rarity. So the site shows
// them as cards of the Darkness house, not as variant cards.
const (
	SetCertainDarkness = card.CertainDarknessSlug
	HouseDarkness      = card.CertainDarknessHouse
)

// certainDarknessCards returns the Certain Darkness cards of the dataset as
// cards with one printing each.
func certainDarknessCards(ds *card.Dataset) []card.Card {
	out := make([]card.Card, 0, len(ds.CertainDarkness))

	for _, cd := range ds.CertainDarkness {
		c := card.Card{
			ID: titleSlug(cd.Name) + "-" + HouseDarkness, Title: cd.Name,
			Folded: query.Fold(cd.Name), House: HouseDarkness, Type: cd.Type,
			Traits: cd.Traits, Text: cd.Text, Armor: cd.Armor, Aember: cd.Aember,
			Keywords:  derive.CardKeywords(cd.Text),
			Abilities: derive.CardAbilities(cd.Text),
			Printings: []card.Printing{{
				Set: SetCertainDarkness, Number: cd.Number, Rarity: capitalize(cd.Rarity),
				Image: artURL(cd.Image), Artist: cd.Artist, Flavor: cd.Flavor,
			}},
		}

		if cd.Type == "creature" {
			c.Power = &card.Power{N: cd.Power}
		}

		out = append(out, c)
	}

	return out
}

// titleSlug returns the card ID part of a title: "Mark of the Dark" is
// "mark-of-the-dark".
func titleSlug(title string) string {
	var b strings.Builder

	dash := false

	for _, r := range query.Fold(title) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}

			b.WriteRune(r)

			dash = false
		} else {
			dash = true
		}
	}

	return b.String()
}

// IsMasterVault reports whether the card is a Master Vault card: not a
// variant card and not a Certain Darkness card.
func IsMasterVault(c *card.Card) bool {
	return !IsVariant(c) && c.House != HouseDarkness
}
