package web

import (
	"slices"
	"strings"
	"testing"

	"github.com/dmikalova/keyforge-gallery/internal/fixture"
	"github.com/dmikalova/keyforge-gallery/internal/search"
)

func TestFacetsMarkFilters(t *testing.T) {
	ds, err := fixture.Dataset()
	if err != nil {
		t.Fatal(err)
	}

	e, err := search.New(ds)
	if err != nil {
		t.Fatal(err)
	}

	find := func(gs []FacetGroup, group, label string) (FacetLink, bool) {
		for _, g := range gs {
			if g.Name != group {
				continue
			}

			for _, l := range append(g.Counts, g.More...) {
				if l.Label == label {
					return l, true
				}
			}
		}

		return FacetLink{}, false
	}

	q := "-h:dis s:wc"
	r, err := e.Search(q)
	if err != nil {
		t.Fatal(err)
	}

	gs := NewFacets(e, q, r.Facets)

	// The excluded house has no results, so it has a row with a count of
	// 0, and the row removes the exclusion.
	dis, ok := find(gs, "House", "Dis")
	if !ok || !dis.Excluded || dis.N != 0 || dis.URL != SearchURL("set:worldscollide") {
		t.Errorf("Dis row = %+v (found %t)", dis, ok)
	}

	wc, ok := find(gs, "Set", "Worlds Collide")
	if !ok || !wc.Active || wc.URL != SearchURL("-house:dis") {
		t.Errorf("Worlds Collide row = %+v (found %t)", wc, ok)
	}
}

// TestFacetsHideVariantValues checks that the sidebar leaves out the types
// and the sets of the variant cards, but shows one that the query uses.
func TestFacetsHideVariantValues(t *testing.T) {
	ds, err := fixture.WithVariants()
	if err != nil {
		t.Fatal(err)
	}

	e, err := search.New(ds)
	if err != nil {
		t.Fatal(err)
	}

	keys := func(q, group string) []string {
		r, err := e.Search(q)
		if err != nil {
			t.Fatal(err)
		}

		var out []string

		for _, g := range NewFacets(e, q, r.Facets) {
			if g.Name == group {
				for _, l := range append(g.Counts, g.More...) {
					out = append(out, l.Term)
				}
			}
		}

		return out
	}

	hidden := []string{"t:community", "t:boon", "t:title", "s:com25", "s:com26", "s:va"}

	for _, term := range slices.Concat(keys("", "Type"), keys("", "Set")) {
		if slices.Contains(hidden, strings.ToLower(term)) {
			t.Errorf("the sidebar shows %s", term)
		}
	}

	if !slices.ContainsFunc(keys("t:boon", "Type"), func(s string) bool {
		return strings.EqualFold(s, "t:boon")
	}) {
		t.Errorf("t:boon is in the query, but the sidebar hides it")
	}
}
