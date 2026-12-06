package search

import "github.com/dmikalova/keyforge-data/card"

// The packet models of the dataset (card.Packet).
const (
	// packetNone is the confidence of a packet without a model.
	packetNone = "none"
	// packetShare is the least share of the packet decks that have a card,
	// for a card that is not a signature card.
	packetShare = 0.25
)

// cardPackets maps each card title to the packets that it is a part of. Of a
// rule model (MinScore), each card feature counts: the member cards too,
// which add nothing to the score. Of a naive Bayes model, a signature
// feature counts, or a feature of at least packetShare of the packet decks. A card feature names its title, and a list feature names all its
// titles (AnyOf). It skips the packets without a model.
func cardPackets(ps []card.Packet) map[string][]card.Packet {
	out := map[string][]card.Packet{}

	for _, p := range ps {
		if p.Confidence == packetNone {
			continue
		}

		seen := map[string]bool{}

		for _, c := range p.Cards {
			if p.MinScore == 0 && !c.Signature && c.In < packetShare {
				continue
			}

			for _, t := range featureTitles(c) {
				if !seen[t] {
					seen[t] = true
					out[t] = append(out[t], p)
				}
			}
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

// CardPackets returns the Menagerie packets that the card is a part of.
func (e *Engine) CardPackets(c *card.Card) []card.Packet {
	return e.packets[c.Title]
}
