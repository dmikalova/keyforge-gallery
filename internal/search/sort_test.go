package search

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/dmikalova/keyforge-data/query"
)

// TestAmberIsTheFieldName checks that the old name aember still works, and
// that the canonical form and the completions name only amber.
func TestAmberIsTheFieldName(t *testing.T) {
	e := engine(t)
	for in, want := range map[string]string{
		"aember>=2":         "amber>=2",
		"a:1":               "amber>=1",
		"a=1":               "amber=1",
		"-(aember=0 h:dis)": "-(amber=0 and house:dis)",
		"en:aember=1":       "enhance:amber=1",
		"en:amber":          "enhance:amber",
	} {
		q, err := e.Parse(in)
		if err != nil || q.String() != want {
			t.Errorf("Parse(%q) = %v, %v, want %q", in, q, err, want)
		}
	}

	for _, f := range e.Completions().Fields {
		if f.Name == oldAmber {
			t.Error("the completions list the old name aember")
		}
	}
}

// TestSortDefault checks that sort:default gives the order of a query
// without a sort directive, and that it takes no other key.
func TestSortDefault(t *testing.T) {
	e := engine(t)
	for _, q := range []string{"troll", "h:dis", ""} {
		plain, err := e.Search(q)
		if err != nil {
			t.Fatal(err)
		}

		def, err := e.Search(q + " sort:default")
		if err != nil {
			t.Fatal(err)
		}

		if !slices.Equal(ids(plain), ids(def)) {
			t.Errorf("%q sort:default = %q, want %q", q, ids(def), ids(plain))
		}
	}

	for _, q := range []string{"sort:default,name", "sort:-default"} {
		if _, err := e.Parse(q); err == nil {
			t.Errorf("%s parses", q)
		}
	}

	if got := e.SortList("sort:default"); len(got) != 0 {
		t.Errorf("SortList(sort:default) = %v", got)
	}
}

func TestSortListIsCanonical(t *testing.T) {
	e := engine(t)
	cases := map[string]string{
		"sort:set,-power,name":        "sort:set,-power,name",
		"sort:Set,-POWER":             "sort:set,-power",
		"h:dis sort:type,house":       "house:dis sort:type,house",
		"sort:random(4)":              "sort:random(4)",
		"sort:random seed:4":          "sort:random(4)",
		"sort:random seed:Lucky":      "sort:random(lucky)",
		"sort:power order:desc":       "sort:-power",
		"sort:-power,name order:desc": "sort:power,-name",
		"t:creature order:desc":       "type:creature order:desc",
		"unique:prints":               "print:all",
		"unique:prints print:newest":  "print:newest",
		"print:newest unique:prints":  "print:all",
		"sort:house,type,power,name":  "sort:house,type,power,name",
		"sort:aember,name":            "sort:amber,name",
	}

	for in, want := range cases {
		q, err := e.Parse(in)
		if err != nil {
			t.Errorf("Parse(%q): %v", in, err)

			continue
		}

		if got := q.String(); got != want {
			t.Errorf("Parse(%q).String() = %q, want %q", in, got, want)
		}

		again, err := e.Parse(q.String())
		if err != nil || again.String() != want {
			t.Errorf("%q does not round-trip: %v %v", want, again, err)
		}
	}
}

func TestSortListErrors(t *testing.T) {
	e := engine(t)
	cases := map[string]string{
		"sort:sett":        "set",
		"sort:set,,name":   "",
		"sort:name,name":   "",
		"sort:random,name": "random",
		"sort:-random":     "random",
		"sort:power,hosue": "house",
	}

	for in, suggest := range cases {
		_, err := e.Parse(in)

		var qe *query.Error
		if !errors.As(err, &qe) {
			t.Errorf("Parse(%q) error = %v, want a query error", in, err)

			continue
		}

		if qe.Suggest != suggest {
			t.Errorf("Parse(%q) suggests %q, want %q", in, qe.Suggest, suggest)
		}
	}
}

func TestSortListOrders(t *testing.T) {
	e := engine(t)

	r, err := e.Search("t:creature,action sort:type,power")
	if err != nil {
		t.Fatal(err)
	}

	prevType, prevPower := "", 1<<30

	for _, it := range r.Items {
		p := powerRank(it.Card)
		if it.Card.Type != prevType {
			if it.Card.Type < prevType {
				t.Fatalf("type %q after %q", it.Card.Type, prevType)
			}

			prevType, prevPower = it.Card.Type, 1<<30
		}

		if p > prevPower {
			t.Fatalf("%s power %d after %d in %s", it.Card.ID, p, prevPower, prevType)
		}

		prevPower = p
	}

	asc, _ := e.Search("t:creature sort:power")
	desc, _ := e.Search("t:creature sort:power order:desc")

	if n := len(asc.Items); n == 0 || asc.Items[0].Card.ID != desc.Items[n-1].Card.ID {
		t.Error("order:desc does not reverse the whole order")
	}
}

func TestHouseFacetOther(t *testing.T) {
	e := engine(t)

	res, err := e.Search("")
	if err != nil {
		t.Fatal(err)
	}

	houses := res.Facets.Houses
	if len(houses) == 0 {
		t.Fatal("no house facet")
	}

	// One bucket for every card without a house, named None, last.
	other := houses[len(houses)-1]
	if other.Value != HouseNone || other.Label != "None" || other.Term != "h:none" {
		t.Fatalf("last house bucket = %+v", other)
	}

	for _, h := range houses[:len(houses)-1] {
		if h.Value == HouseNone || strings.HasPrefix(h.Value, "~") {
			t.Errorf("house bucket %+v is not a house", h)
		}
	}

	none, err := e.Search(other.Term)
	if err != nil {
		t.Fatal(err)
	}

	if len(none.Items) != other.N {
		t.Errorf("None counts %d, h:none returns %d", other.N, len(none.Items))
	}

	for _, it := range none.Items {
		if it.Card.House != "" {
			t.Errorf("%s has the house %s", it.Card.ID, it.Card.House)
		}
	}
}

func TestCompletions(t *testing.T) {
	c := engine(t).Completions()

	find := func(name string) CompleteField {
		for _, f := range c.Fields {
			if f.Name == name {
				return f
			}
		}

		t.Fatalf("no field %q in %+v", name, c.Fields)

		return CompleteField{}
	}

	if h := find("house"); h.Alias != "h" || !slices.Contains(h.Values, "dis") {
		t.Errorf("house = %+v", h)
	}

	if s := find("set"); s.Labels["wc"] != "Worlds Collide" {
		t.Errorf("set labels = %+v", s.Labels)
	}

	if ty := find("type"); ty.Labels["creature"] != "Creature" {
		t.Errorf("type labels = %+v", ty.Labels)
	}

	// The bar suggests the comparison operators only where a number goes.
	if k := find(
		"keyword",
	); !slices.Contains(k.NumKeys, "assault") || slices.Contains(k.NumKeys, "elusive") ||
		k.Num {
		t.Errorf("keyword = %+v", k)
	}

	if p := find("power"); !p.Num || len(p.NumKeys) > 0 {
		t.Errorf("power = %+v", p)
	}

	if h := find("house"); h.Num {
		t.Error("house takes no number")
	}

	if s := find("sort"); !slices.Contains(s.Values, "power") || !s.List {
		t.Errorf("sort = %+v", s)
	}

	if is := find(query.FlagField); !slices.Contains(is.Values, "houseless") {
		t.Errorf("is = %+v", is)
	}

	if tr := find("trait"); len(tr.Values) == 0 {
		t.Errorf("trait = %+v", tr)
	}

	// The search bar lists every field with its description.
	for _, f := range c.Fields {
		if f.Desc == "" {
			t.Errorf("field %q has no description", f.Name)
		}
	}
}

// TestSetFacetMatchesSetTerm checks that each set facet count is the number
// of results of the query with that set term.
func TestSetFacetMatchesSetTerm(t *testing.T) {
	e := engine(t)

	for _, q := range []string{"", "t:creature", "h:brobnar,untamed"} {
		r, err := e.Search(q)
		if err != nil {
			t.Fatal(err)
		}

		if len(r.Facets.Sets) == 0 {
			t.Fatalf("%q has no set facet", q)
		}

		for _, c := range r.Facets.Sets {
			with, err := e.Search(AddTerm(q, c.Term))
			if err != nil {
				t.Fatal(err)
			}

			if c.N != len(with.Items) {
				t.Errorf(
					"%q: facet %s = %d, but %q gives %d",
					q,
					c.Term,
					c.N,
					AddTerm(q, c.Term),
					len(with.Items),
				)
			}
		}
	}
}

// TestSortNumbersMostFirst checks that a number key sorts most first, that
// "-" turns it around, and that the cards without power are last both ways.
func TestSortNumbersMostFirst(t *testing.T) {
	e := engine(t)

	for q, most := range map[string]bool{"sort:power": true, "sort:-power": false} {
		r, err := e.Search(q)
		if err != nil {
			t.Fatal(err)
		}

		seenNull := false
		prev := -1

		for _, it := range r.Items {
			if noStats(it) {
				seenNull = true

				continue
			}

			if seenNull {
				t.Fatalf("%s: %s with power after a card without power", q, it.Card.ID)
			}

			p := powerRank(it.Card)
			if prev >= 0 && (most && p > prev || !most && p < prev) {
				t.Fatalf("%s: %s power %d after %d", q, it.Card.ID, p, prev)
			}

			prev = p
		}

		if !seenNull {
			t.Fatalf("%s: no card without power in the fixture", q)
		}
	}
}

func TestSetSortAndSortList(t *testing.T) {
	e := engine(t)

	q := e.SetSort("h:dis sort:name", "-power")
	if q != "house:dis sort:-power" {
		t.Errorf("SetSort = %q", q)
	}

	if l := e.SortList(q); len(l) != 1 || l[0].Name != "power" || !l[0].Turned {
		t.Errorf("SortList(%q) = %v", q, l)
	}

	if q := e.SetSort("h:dis sort:name", ""); q != "house:dis" {
		t.Errorf("SetSort to the default = %q", q)
	}
}

func TestRepeatedDirectivesMerge(t *testing.T) {
	e := engine(t)

	for in, want := range map[string]string{
		"sort:power sort:rarity":              "sort:power,rarity",
		"sort:power,name sort:-power":         "sort:-power,name",
		"order:desc order:asc sort:name":      "sort:name",
		"h:dis sort:set unique:prints sort:x": "",
	} {
		terms, err := e.Terms(in)
		if want == "" {
			if err == nil {
				t.Errorf("Terms(%q) = %v, want an error", in, terms)
			}

			continue
		}

		if err != nil {
			t.Fatal(err)
		}

		if got := strings.Join(terms, " "); got != want {
			t.Errorf("Terms(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestLanguageCompletion checks that the bar offers the language tags, with
// the names as labels.
func TestLanguageCompletion(t *testing.T) {
	for _, f := range engine(t).Completions().Fields {
		if f.Name != FieldLanguage {
			continue
		}

		if !slices.Contains(f.Values, "ru") || slices.Contains(f.Values, "russian") ||
			f.Labels["ru"] != "Russian" || f.Values[0] != "en" {
			t.Errorf("language values %v, labels %v", f.Values, f.Labels)
		}

		return
	}

	t.Fatal("no language field")
}
