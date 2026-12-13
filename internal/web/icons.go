package web

import (
	kfui "github.com/dmikalova/keyforge-ui"
	"github.com/dmikalova/keyforge-ui/cardview"

	"github.com/dmikalova/keyforge-gallery/internal/search"
)

// Icon is one icon image of the shared card view (keyforge-ui cardview). An
// SVG icon draws with currentColor, so the page shows it as a CSS mask in
// the text color. A webp icon has its own colors.
type Icon = cardview.Icon

// TextPart is a run of card text (keyforge-ui cardview). Bold runs are the
// ability triggers.
type TextPart = cardview.TextPart

// The icons that keyforge-data publishes, from the shared card view. A
// value without an icon shows its text only.
var (
	// HouseIcon returns the round house badge of a house slug, "none" or
	// "reference", or the zero Icon.
	HouseIcon = cardview.HouseIcon
	// RarityIcon returns the icon of a rarity, or the zero Icon.
	RarityIcon = cardview.RarityIcon
	// StatIcon returns the icon of power, armor, or aember.
	StatIcon = cardview.StatIcon
	// EnhanceIcon returns the icon of an enhance key: a bonus icon, or the
	// icon of a house.
	EnhanceIcon = cardview.EnhanceIcon
)

// facetIcon returns the icon of a facet value.
func facetIcon(group, key, label string) Icon {
	switch group {
	case "House":
		return HouseIcon(key, label)
	case "Type":
		return TypeIcon(key, label)
	case "Rarity":
		return RarityIcon(key)
	case "Set":
		return SetIcon(key, label)
	case "Enhance":
		return EnhanceIcon(key, label)
	case "Keyword":
		return KeywordIcon(key)
	case "Ability":
		return AbilityIcon(key)
	}

	return Icon{}
}

// KeywordIcon returns the icon of a keyword slug, or the zero Icon.
func KeywordIcon(slug string) Icon {
	if u := kfui.KeywordIcon(slug); u != "" {
		return Icon{URL: u, Mask: true}
	}

	return Icon{}
}

// AbilityIcon returns the icon of an ability trigger slug, or the zero Icon.
func AbilityIcon(slug string) Icon {
	if u := kfui.AbilityIcon(slug); u != "" {
		return Icon{URL: u, Mask: true}
	}

	return Icon{}
}

// TypeIcon returns the icon of a card type, or the zero Icon. The Community
// type has the Community set icon.
func TypeIcon(typ, label string) Icon {
	if typ == search.TypeCommunity {
		return cardview.SetIcon("community", label)
	}

	return cardview.TypeIcon(typ, label)
}

// SetIcon returns the icon of a set slug, or the zero Icon. The Community
// sets share the Community set icon. The Vault Assault set has no icon.
func SetIcon(slug, name string) Icon {
	switch slug {
	case search.SetCommunity2025, search.SetCommunity2026:
		return cardview.SetIcon("community", name)
	case search.SetCertainDarkness:
		// keyforge-data publishes this icon, but the icon list of cardview
		// does not have it yet.
		return Icon{URL: kfui.IconBase + "set/" + slug + ".svg", Mask: true, Label: name}
	}

	return cardview.SetIcon(slug, name)
}
