package search

import (
	"slices"
	"strings"

	"github.com/dmikalova/keyforge-data/card"
	"github.com/dmikalova/keyforge-data/query"
)

// Terms returns the top-level terms of a query in canonical form: each
// child of the top AND (a term, a negated term, a comma list, or a group in
// parentheses), then each directive. JoinTerms joins them into the query. The facets use them to add and remove a term.
func (e *Engine) Terms(src string) ([]string, error) {
	q, err := e.Parse(src)
	if err != nil {
		return nil, err
	}

	var out []string

	switch root := q.Root.(type) {
	case nil:
	case *query.And:
		for _, c := range root.Children {
			s := (&query.Query{Root: c}).String()
			// An OR inside the top AND needs its parentheses, so the joined
			// terms keep the meaning. A comma list does not.
			if or, ok := c.(*query.Or); ok && (!or.List || strings.Contains(s, " or ")) {
				s = "(" + s + ")"
			}

			out = append(out, s)
		}
	default:
		out = append(out, (&query.Query{Root: root}).String())
	}

	for _, d := range q.Directives {
		out = append(out, (&query.Query{Directives: []query.Directive{d}}).String())
	}

	return out, nil
}

// JoinTerms joins the terms of Terms into one query. The "and" keeps
// each term apart: a bare word after a name term joins the name
// (query.Parse), and "name:a and b" is not `name:"a b"`.
func JoinTerms(terms []string) string {
	return strings.Join(terms, " and ")
}

// canonical returns the canonical form of one term, or the term as written
// if it does not parse.
func (e *Engine) canonical(term string) string {
	q, err := e.Parse(term)
	if err != nil {
		return strings.TrimSpace(term)
	}

	return q.String()
}

// HasTerm reports whether the terms hold the term.
func (e *Engine) HasTerm(terms []string, term string) bool {
	return slices.Contains(terms, e.canonical(term))
}

// Toggle returns the query without the facet filter of the term, if the
// query has it at the top level in any spelling (Filters.State), or with the
// term added at the end. A query with a parse error gets the term added.
//
// A negated term ("-h:dis") excludes the value: it removes an exclusion of
// the value that the query has, or else replaces a filter on the value with
// the exclusion.
func (e *Engine) Toggle(src, term string) string {
	if pos, ok := strings.CutPrefix(strings.TrimSpace(term), "-"); ok {
		if field, value, ok := e.facetRef(pos); ok {
			switch state, without := e.Filters(src).State(field, value); state {
			case StateExcluded:
				return without
			case StateActive:
				src = without
			case StateNone:
			}
		}
	}

	if field, value, ok := e.facetRef(term); ok {
		if state, without := e.Filters(src).State(field, value); state != StateNone {
			return without
		}
	}

	terms, err := e.Terms(src)
	if err != nil {
		return AddTerm(src, term)
	}

	t := e.canonical(term)
	if i := slices.Index(terms, t); i >= 0 {
		return e.canonical(JoinTerms(slices.Delete(terms, i, i+1)))
	}

	return e.canonical(JoinTerms(append(terms, t)))
}

// Card returns the card with the ID, or nil.
func (e *Engine) Card(id string) *card.Card {
	for _, en := range e.cards {
		if en.Card.ID == id {
			return en.Card
		}
	}

	return nil
}

// evilTwinMark ends the page name of an evil twin, as Archon Arcana names
// it: "Operative Espion (Evil Twin)".
const evilTwinMark = " (evil twin)"

// CardByKey returns the card with the ID, or else the first card whose title
// has the slug of key: "Æmber Imp" and "aember-imp" find Æmber Imp. A key
// that ends in " (Evil Twin)" finds only the evil twin, and a plain title
// finds the card that is not one when there is one. Another site that knows only
// the title links to a card this way. It returns nil when no card matches.
func (e *Engine) CardByKey(key string) *card.Card {
	if c := e.Card(key); c != nil {
		return c
	}

	twin := (len(key) >= len(evilTwinMark) && strings.EqualFold(key[len(key)-len(evilTwinMark):], evilTwinMark))
	if twin {
		key = key[:len(key)-len(evilTwinMark)]
	}

	s := TitleSlug(key)
	if s == "" {
		return nil
	}

	var other *card.Card

	for _, en := range e.cards {
		if TitleSlug(en.Card.Title) != s {
			continue
		}

		if en.Card.HasFlag(FlagEvilTwin) == twin {
			return en.Card
		}

		if other == nil && !twin {
			other = en.Card
		}
	}

	return other
}

// TitleSlug is the folded title with each run of other characters as one
// hyphen, and no apostrophes: "It’s Coming..." becomes "its-coming". It is
// the title part of a card ID.
func TitleSlug(title string) string {
	s := strings.NewReplacer("'", "", "’", "").Replace(query.Fold(title))

	var b strings.Builder

	dash := false

	for _, r := range s {
		if r < 128 && (r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}

			b.WriteRune(r)

			dash = false

			continue
		}

		dash = true
	}

	return b.String()
}

// FieldTerm returns the query term that selects one value of a field, with
// the value in quotes if it needs them: FieldTerm("trait", "elf") is
// "trait:elf".
func FieldTerm(field, value string) string {
	return field + ":" + quote(value)
}

// TermState returns how the query uses the value of a one-term query such as
// "h:dis" or "k:assault=2": as a filter, as an exclusion, or not at all.
func (f *Filters) TermState(term string) FilterState {
	field, value, ok := f.e.facetRef(term)
	if !ok {
		return StateNone
	}

	state, _ := f.State(field, value)

	return state
}
