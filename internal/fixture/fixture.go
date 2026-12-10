// Package fixture holds a small hand-written card dataset for local work and
// tests. It is not accurate card data: some numbers, texts, and printings are
// made up to cover the special cases (X power, gigantic, evil twin, token
// creature, reference card, houseless card, anomaly printing, reprints,
// Enhance, keywords, name aliases, and Menagerie packets). WithVariants adds
// the cards of the two variants, and WithCertainDarkness adds some Certain
// Darkness cards too.
package fixture

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/dmikalova/keyforge-data/card"
	"github.com/dmikalova/keyforge-data/sets"
)

//go:embed testdata/cards.json
var cardsJSON string

// labelsJSON are the labels of the published dataset (card.Dataset.Labels).
//
//go:embed testdata/labels.json
var labelsJSON string

// packetsJSON are made-up Menagerie packets (card.Dataset.Packets) of the
// fixture cards: one packet with a rule model and one without.
//
//go:embed testdata/packets.json
var packetsJSON string

// variantsJSON are cards of the two variants (card.Dataset.Community and
// card.Dataset.VaultAssault): a Community card, a Community lore card, a
// Vault Assault title, and a Vault Assault boon.
//
//go:embed testdata/variants.json
var variantsJSON string

// Dataset returns the hand-written dataset. Its sets are the sets of
// sets.All that the cards use.
func Dataset() (*card.Dataset, error) {
	var cards []card.Card
	if err := json.NewDecoder(strings.NewReader(cardsJSON)).Decode(&cards); err != nil {
		return nil, fmt.Errorf("read the fixture: %w", err)
	}

	used := map[string]bool{}

	for _, c := range cards {
		for _, p := range c.Printings {
			used[p.Set] = true
		}
	}

	ds := &card.Dataset{Version: "fixture", Cards: cards}
	if err := json.Unmarshal([]byte(labelsJSON), &ds.Labels); err != nil {
		return nil, fmt.Errorf("read the fixture labels: %w", err)
	}

	if err := json.Unmarshal([]byte(packetsJSON), &ds.Packets); err != nil {
		return nil, fmt.Errorf("read the fixture packets: %w", err)
	}

	for _, s := range sets.All {
		if used[s.Slug] {
			ds.Sets = append(ds.Sets, s)
		}
	}

	return ds, nil
}

// WithVariants returns the hand-written dataset with the cards of the two
// variants: Community and Vault Assault.
func WithVariants() (*card.Dataset, error) {
	ds, err := Dataset()
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal([]byte(variantsJSON), ds); err != nil {
		return nil, fmt.Errorf("read the fixture variants: %w", err)
	}

	return ds, nil
}

// certainDarknessJSON are cards of the Certain Darkness event set
// (card.Dataset.CertainDarkness): a creature, an action, and an upgrade.
//
//go:embed testdata/certaindarkness.json
var certainDarknessJSON string

// WithCertainDarkness returns the dataset of WithVariants with some cards of
// the Certain Darkness event set.
func WithCertainDarkness() (*card.Dataset, error) {
	ds, err := WithVariants()
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal([]byte(certainDarknessJSON), ds); err != nil {
		return nil, fmt.Errorf("read the fixture Certain Darkness cards: %w", err)
	}

	return ds, nil
}
