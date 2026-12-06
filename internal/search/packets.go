package search

import "github.com/dmikalova/keyforge-data/card"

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

		seen := map[string]bool{}

		for _, c := range p.Cards {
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
