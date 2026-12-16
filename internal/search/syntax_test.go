package search

import (
	"slices"
	"testing"

	"github.com/dmikalova/keyforge-data/derive"
)

func TestSyntaxFixes(t *testing.T) {
	e := engine(t)
	for in, want := range map[string]string{
		"amber:":     "amber:",
		"a:>=2":      "amber>=2",
		"en:":        "enhance:",
		"is:changed": "is:errata",
	} {
		q, err := e.Parse(in)
		if err != nil {
			t.Errorf("Parse(%q): %v", in, err)
			continue
		}
		if q.String() != want {
			t.Errorf("Parse(%q) = %q, want %q", in, q.String(), want)
		}
	}
}

func TestAnyEnhance(t *testing.T) {
	e := engine(t)
	res, err := e.Search("enhance:")
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range res.Items {
		if len(it.Card.Enhance) == 0 {
			t.Errorf("enhance: finds %s, which has no enhance icon", it.Card.Title)
		}
	}
	all, _ := e.Search("")
	if res.Total == 0 || res.Total == all.Total {
		t.Errorf("enhance: finds %d of %d cards", res.Total, all.Total)
	}
}

func TestPrintNew(t *testing.T) {
	e := engine(t)
	reprints, err := e.Search("is:reprint print:all")
	if err != nil {
		t.Fatal(err)
	}
	var later string
	for _, it := range reprints.Items {
		if e.firstSet(it.Card) != it.Printing.Set {
			later = it.Printing.Set
			break
		}
	}
	if later == "" {
		t.Fatal("the fixture has no reprint")
	}
	all, err := e.Search("set:" + later)
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := e.Search("set:" + later + " print:new")
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Total >= all.Total {
		t.Errorf("print:new keeps %d of %d cards of %s", fresh.Total, all.Total, later)
	}
	for _, it := range fresh.Items {
		if it.Printing.Set != later || e.firstSet(it.Card) != later {
			t.Errorf("print:new shows %s in %s", it.Card.Title, it.Printing.Set)
		}
	}
}

func TestCompletionLabels(t *testing.T) {
	e := engine(t)
	for _, f := range e.Completions().Fields {
		switch f.Name {
		case "house":
			if f.Values[len(f.Values)-1] != HouseNone {
				t.Errorf("house values %v: none is not last", f.Values)
			}
			names := make([]string, 0, len(f.Values)-1)
			for _, v := range f.Values[:len(f.Values)-1] {
				names = append(names, f.Labels[v])
			}
			if !slices.IsSorted(names) {
				t.Errorf("house names %v are not A to Z", names)
			}
		case "ability":
			if !slices.Equal(f.Values[:len(derive.Abilities)], derive.Abilities) ||
				f.Labels["beforefight"] != "Before Fight" {
				t.Errorf("ability values %v, labels %v", f.Values, f.Labels)
			}
		case "is":
			if f.Labels[FlagErrata] != "Errata" || slices.Contains(f.Values, FlagReference) ||
				slices.Contains(f.Values, FlagChanged) {
				t.Errorf("is values %v, labels %v", f.Values, f.Labels)
			}
		case "name":
			if f.Remote != NamesPath {
				t.Errorf("name remote = %q", f.Remote)
			}
		}
	}
	names := e.NameValues()
	if len(names.Values) == 0 || names.Labels[names.Values[0]] == "" {
		t.Errorf("name values %v", names.Values)
	}
}
