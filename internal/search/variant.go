package search

import (
	"maps"
	"slices"
	"strings"

	"github.com/dmikalova/keyforge-data/card"
	"github.com/dmikalova/keyforge-data/cardquery"
	"github.com/dmikalova/keyforge-data/query"
	"github.com/dmikalova/keyforge-data/sets"
)

// The groups of the variant cards (card.Card.Group). A variant card is a
// card of a KeyForge variant, not a Master Vault card: a Community card or
// a Vault Assault card. The site shows it as a card without a house.
const (
	GroupCommunity    = "community"
	GroupVaultAssault = "vaultassault"
)

// variantGroups are the groups of the variant cards, in sort order.
var variantGroups = []string{GroupVaultAssault, GroupCommunity}

// groupOrder is the default sort order of the cards without a house: the
// Master Vault groups (card.HouselessGroups), with the variant groups
// before the reference cards.
var groupOrder = func() []string {
	ref := slices.Index(card.HouselessGroups, "reference")
	if ref < 0 {
		return slices.Concat(card.HouselessGroups, variantGroups)
	}

	return slices.Concat(card.HouselessGroups[:ref], variantGroups, card.HouselessGroups[ref:])
}()

// FlagMV marks a Master Vault card (IsMasterVault). is:mv leaves out the
// variant cards and the Certain Darkness cards.
const FlagMV = "mv"

// TypeCommunity is the card type of a Community card. A Vault Assault card
// has its printed type: "boon" or "title".
const TypeCommunity = "community"

// The set slugs of the variant cards.
const (
	SetCommunity2025 = "community2025"
	SetCommunity2026 = "community2026"
	SetVaultAssault  = "vaultassault"
)

// variantSets are the sets that Master Vault does not have: the sets of the
// variant cards and the Certain Darkness event set. They have no release
// date, so the set facet puts them after the Master Vault sets.
var variantSets = []sets.Set{
	{Slug: SetCommunity2025, Code: "Com25", Name: "Community 2025"},
	{Slug: SetCommunity2026, Code: "Com26", Name: "Community 2026"},
	{Slug: SetVaultAssault, Code: card.VaultAssaultSet, Name: "Vault Assault"},
	{Slug: SetCertainDarkness, Code: card.CertainDarknessCode, Name: card.CertainDarknessName},
}

// variantLabels are the names of the variant values that the dataset
// labels do not have.
var variantLabels = map[string]map[string]string{
	labelGroups: {GroupCommunity: "Community", GroupVaultAssault: "Vault Assault"},
	labelTypes: {
		TypeCommunity: "Community", "boon": "Boon", "title": "Title",
		cardquery.TypeTide: "Tide", cardquery.TypeTokenCreature: "Token Creature",
		cardquery.TypeProphecy: "Prophecy", cardquery.TypeArchonPower: "Archon Power",
	},
}

// ArtBase is the public URL of the shared game art (keyforge-data ADR
// 0010). The images of the variant cards and of the Certain Darkness
// cards are under it.
var ArtBase = strings.TrimSuffix(card.ImageBase, "cards/") + "art/"

// Variant is the data of a variant card that card.Card has no field for.
// Each field is empty if the card does not print it.
type Variant struct {
	// Group is GroupCommunity or GroupVaultAssault.
	Group string
	// Category and Detail are the texts on the two ribbons of a Community
	// card, for example "Podcast" and "Est. 2019".
	Category, Detail string
	// Skip is the skip cost of a Community card.
	Skip string
	// LoreEntry is the number of a lore card, and Lore is its story text.
	LoreEntry int
	Lore      string
	// Writer is the writer of the lore.
	Writer string
	// Link is the URL of the QR code of a Community card.
	Link string
	// Initiative is the initiative of a Vault Assault boon.
	Initiative int
}

// variantCards returns the variant cards of the dataset as cards with one
// printing each, and their variant data by card ID.
func variantCards(ds *card.Dataset) ([]card.Card, map[string]*Variant) {
	out := make([]card.Card, 0, len(ds.Community)+len(ds.VaultAssault))
	data := make(map[string]*Variant, cap(out))

	for _, cc := range ds.Community {
		set := SetCommunity2025
		if cc.Year >= 2026 {
			set = SetCommunity2026
		}

		c := variantCard("community-"+cc.Number, cc.Name, TypeCommunity, GroupCommunity, cc.Text)
		c.Printings = []card.Printing{{
			Set: set, Number: cc.Number, Rarity: capitalize(cc.Rarity),
			Image: artURL(cc.Image), Artist: cc.Artist, Flavor: cc.Flavor,
		}}
		out = append(out, c)
		data[c.ID] = &Variant{
			Group: GroupCommunity, Category: cc.Category, Detail: cc.Detail, Skip: cc.Skip,
			LoreEntry: cc.LoreEntry, Lore: cc.Lore, Writer: cc.Writer, Link: cc.Link,
		}
	}

	for _, va := range ds.VaultAssault {
		c := variantCard(
			"va-"+strings.ToLower(va.Number), va.Name, va.Type, GroupVaultAssault, va.Text,
		)
		c.Printings = []card.Printing{{
			Set: SetVaultAssault, Number: va.Number,
			Image: artURL(va.Image), Artist: va.Artist, Flavor: va.Flavor,
		}}
		out = append(out, c)
		data[c.ID] = &Variant{Group: GroupVaultAssault, Initiative: va.Initiative}
	}

	return out, data
}

// variantCard returns a card without a house and without printings.
func variantCard(id, title, typ, group, text string) card.Card {
	return card.Card{
		ID: id, Title: title, Folded: query.Fold(title), Type: strings.ToLower(typ),
		Group: group, Text: text,
	}
}

// artURL returns the absolute URL of an image path under ArtBase, or "".
func artURL(path string) string {
	if path == "" {
		return ""
	}

	return ArtBase + path
}

// withVariantSets returns the sets and the variant sets that the cards
// use.
func withVariantSets(list []sets.Set, cards []card.Card) []sets.Set {
	used := map[string]bool{}

	for _, c := range cards {
		for _, p := range c.Printings {
			used[p.Set] = true
		}
	}

	out := slices.Clone(list)

	for _, s := range variantSets {
		if used[s.Slug] {
			out = append(out, s)
		}
	}

	return out
}

// withVariantLabels returns the labels with the names of the variant
// values. A dataset label wins. It does not change the dataset labels.
func withVariantLabels(l Labels) Labels {
	out := maps.Clone(l)
	if out == nil {
		out = Labels{}
	}

	for kind, names := range variantLabels {
		m := maps.Clone(out[kind])
		if m == nil {
			m = map[string]string{}
		}

		for k, v := range names {
			if m[k] == "" {
				m[k] = v
			}
		}

		out[kind] = m
	}

	return out
}

// Variant returns the variant data of the card with the ID, or nil for a
// Master Vault card.
func (e *Engine) Variant(id string) *Variant {
	return e.variants[id]
}

// IsVariant reports whether the card is a variant card, not a Master Vault
// card.
func IsVariant(c *card.Card) bool {
	return slices.Contains(variantGroups, c.Group)
}
