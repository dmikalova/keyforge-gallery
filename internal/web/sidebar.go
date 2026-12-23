package web

import (
	"github.com/a-h/templ"
	"github.com/dmikalova/mklv-ui/facets"
)

// facetAction is the Datastar action of a facet value: it toggles the term
// of the value, negated for an Alt-click or a long press (facets.js).
const facetAction = "@get('/results?op=toggle&term=' + encodeURIComponent(mkfacets.term(el, evt)))"

// facetStore is the localStorage key of the facet orders. The About dialog
// names it.
const facetStore = "kfsearch.facetsort"

// sidebar is the facet sidebar of the results: the count and the size
// slider (head), the sort chips, and the facets. The mklv-ui facets
// package draws it.
func sidebar(r Results, head templ.Component) facets.Sidebar {
	secs := make([]facets.Section, 0, len(r.Facets)+1)

	if len(r.Sort) > 0 {
		secs = append(secs, sortSection(r.Sort))
	}

	for _, g := range r.Facets {
		secs = append(secs, facetSection(g))
	}

	return facets.Sidebar{
		Class:    "facets",
		Label:    "Filters",
		Action:   facetAction,
		Store:    facetStore,
		Head:     head,
		Sections: secs,
	}
}

// sortSection is the sort panel: one chip for each sort key. It is wide,
// so on a phone it sits above the row of filters that scrolls sideways.
func sortSection(rows []SortLink) facets.Section {
	vs := make([]facets.Value, 0, len(rows))

	for _, s := range rows {
		v := facets.Value{
			Label:  s.Label,
			N:      -1,
			URL:    s.URL,
			Active: s.Active,
			Action: action("sort", "value", s.Value),
			Place:  s.Place,
		}
		if s.Active {
			v.Mode = s.Mode
		}

		vs = append(vs, v)
	}

	return facets.Section{Key: "Sort", Wide: true, Chips: true, Values: vs}
}

// facetSection is one facet.
func facetSection(g FacetGroup) facets.Section {
	return facets.Section{
		Key:    g.Name,
		Icon:   facetIconOf(g.Icon),
		Order:  g.Sort,
		Values: facetValues(g.Counts),
		More:   facetValues(g.More),
	}
}

func facetValues(ls []FacetLink) []facets.Value {
	if len(ls) == 0 {
		return nil
	}

	vs := make([]facets.Value, 0, len(ls))

	for _, c := range ls {
		vs = append(vs, facets.Value{
			Label:    c.Label,
			N:        c.N,
			URL:      c.URL,
			Term:     c.Term,
			Active:   c.Active,
			Excluded: c.Excluded,
			Percent:  c.Percent,
			Icon:     facetIconOf(c.Icon),
			Order:    c.Order,
			Last:     c.Last,
			Title:    toggleTitle(c),
		})
	}

	return vs
}

func facetIconOf(i Icon) facets.Icon {
	return facets.Icon{URL: i.URL, Mask: i.Mask, Blank: i.Blank}
}
