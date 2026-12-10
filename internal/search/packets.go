package search

import (
	"slices"
	"strings"

	"github.com/dmikalova/keyforge-data/card"
	"github.com/dmikalova/keyforge-data/query"
)

// packetNone is the confidence of a packet without a model.
const packetNone = "none"

// cardPackets maps each card title to the packets that it is a part of.
// Each card feature of a packet rule model counts: the member cards too,
// which add nothing to the score. A card feature names its title, and a
// list feature names all its titles (AnyOf). It skips the packets without
// a model (MinScore 0).
func cardPackets(ps []card.Packet) map[string][]card.Packet {
	out := map[string][]card.Packet{}

	for _, p := range ps {
		if p.Confidence == packetNone || p.MinScore == 0 {
			continue
		}

		for _, t := range PacketTitles(p) {
			out[t] = append(out[t], p)
		}
	}

	return out
}

// featureTitles returns the card titles of a packet feature. A feature
// without a title, such as a trait count, names no card.
func featureTitles(c card.PacketCard) []string {
	switch {
	case len(c.AnyOf) > 0:
		return c.AnyOf
	case c.Title == "":
		return nil
	}

	return []string{c.Title}
}

// PacketTitles returns the card titles of the features of a packet, each
// one time, in their order.
func PacketTitles(p card.Packet) []string {
	var out []string

	seen := map[string]bool{}

	for _, c := range p.Cards {
		for _, t := range featureTitles(c) {
			if !seen[t] {
				seen[t] = true
				out = append(out, t)
			}
		}
	}

	return out
}

// CardPackets returns the Menagerie packets that the card is a part of. A
// card that is not a Master Vault card is in no packet, also when a Master
// Vault card has its title.
func (e *Engine) CardPackets(c *card.Card) []card.Packet {
	if !IsMasterVault(c) {
		return nil
	}

	return e.packets[c.Title]
}

// CardByTitle returns the first card with the title, or nil.
func (e *Engine) CardByTitle(title string) *card.Card {
	return e.titles[title]
}

// packetNames returns the names of the packets that name a card, A to Z.
func (e *Engine) packetNames() []string {
	var out []string

	for _, ps := range e.packets {
		for _, p := range ps {
			out = appendNew(out, p.Name)
		}
	}

	slices.SortFunc(out, func(a, b string) int {
		return strings.Compare(query.Fold(a), query.Fold(b))
	})

	return out
}
