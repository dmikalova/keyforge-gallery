package web

import (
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
	// TypeIcon returns the icon of a card type, or the zero Icon.
	TypeIcon = cardview.TypeIcon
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
	}

	return Icon{}
}

// SetIcon returns the icon of a set slug, or the zero Icon. The Community
// sets have the Community logo. The Vault Assault set has no icon.
func SetIcon(slug, name string) Icon {
	if slug == search.SetCommunity2025 || slug == search.SetCommunity2026 {
		return Icon{URL: search.CommunityLogo, Label: name}
	}

	return cardview.SetIcon(slug, name)
}
