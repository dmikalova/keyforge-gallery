package search

import (
	"slices"
	"strings"
	"testing"
)

func TestLabels(t *testing.T) {
	l := engine(t).Labels()
	cases := []struct{ got, want string }{
		{l.House("staralliance"), "Star Alliance"},
		{l.House(HouseNone), "Other"},
		{l.House("newhouse"), "Newhouse"},
		{l.Type("action"), "Action"},
		{l.Ability("beforefight"), "Before Fight"},
		{l.Group("thetide"), "The Tide"},
	}

	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("label %q, want %q", c.got, c.want)
		}
	}

	if got := (Labels(nil)).House("dis"); got != "Dis" {
		t.Errorf("label without data = %q", got)
	}
}

// TestChangedFlag checks that is:changed finds the card with a printing of
// other text, and shows that printing.
func TestChangedFlag(t *testing.T) {
	r, err := engine(t).Search("is:changed")
	if err != nil {
		t.Fatal(err)
	}

	if len(r.Items) != 1 || r.Items[0].Card.ID != "troll-brobnar" ||
		r.Items[0].Printing.Text == "" {
		t.Errorf("is:changed = %d items", len(r.Items))
	}
}

// TestMVErrorFlag checks that is:mverror finds the card with a printing
// that has a Master Vault error, and shows that printing.
func TestMVErrorFlag(t *testing.T) {
	r, err := engine(t).Search("is:mverror")
	if err != nil {
		t.Fatal(err)
	}

	if len(r.Items) != 1 || r.Items[0].Card.ID != "troll-brobnar" ||
		len(r.Items[0].Printing.Errors) == 0 {
		t.Errorf("is:mverror = %d items", len(r.Items))
	}
}

func TestFlagLabels(t *testing.T) {
	l := Labels{"groups": {"skybeast": "Skybeast", "anomaly": "Anomaly"}}
	for in, want := range map[string]string{
		"tokencreature": "Token Creature",
		"eviltwin":      "Evil Twin",
		"gigantic":      "Gigantic",
		"skybeast":      "Skybeast",
		"anomaly":       "Anomaly",
		"revenant":      "Revenant",
	} {
		if got := l.Flag(in); got != want {
			t.Errorf("Flag(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestEnhanceFacetAndValues checks that the enhance icons are a facet and
// that the search bar offers the kinds and the houses.
func TestEnhanceFacetAndValues(t *testing.T) {
	e := engine(t)

	r, err := e.Search("")
	if err != nil {
		t.Fatal(err)
	}

	var got []string
	for _, c := range r.Facets.Enhance {
		got = append(got, c.Term+"="+c.Label)
	}

	if want := "en:capture=Capture en:damage=Damage en:draw=Draw en:sanctum=Sanctum"; strings.Join(
		got,
		" ",
	) != want {
		t.Errorf("enhance facet = %v, want %s", got, want)
	}

	for _, f := range e.Completions().Fields {
		if f.Name != "enhance" {
			continue
		}

		if !slices.Contains(f.Values, "amber") || slices.Contains(f.Values, "aember") ||
			!slices.Contains(f.Values, "power") ||
			!slices.Contains(f.Values, "house") ||
			!slices.Contains(f.Values, "sanctum") ||
			f.Labels["sanctum"] != "Sanctum" {
			t.Errorf("enhance values = %v, labels = %v", f.Values, f.Labels)
		}
	}
}

// TestEnhanceHouseFindsAnyHouse checks that en:house finds a card with the
// enhance icon of any house.
func TestEnhanceHouseFindsAnyHouse(t *testing.T) {
	r, err := engine(t).Search("en:house")
	if err != nil {
		t.Fatal(err)
	}

	if len(r.Items) != 1 || r.Items[0].Card.Enhance["sanctum"] == 0 {
		t.Errorf("en:house = %d items", len(r.Items))
	}
}

// TestNoteSearch checks that is:note, notes: and the old note: find a card
// by its notes.
func TestNoteSearch(t *testing.T) {
	for _, q := range []string{"is:note", "notes:", "notes:giant", `notes:"always with"`, "note:giant"} {
		r, err := engine(t).Search(q)
		if err != nil {
			t.Fatal(err)
		}

		if len(r.Items) != 1 || r.Items[0].Card.ID != "troll-brobnar" {
			t.Errorf("%s = %d items", q, len(r.Items))
		}
	}
}

// TestMarsFactions checks that h:mars finds the Elders printings too, that
// h:elders finds only them, and that the facet and the completions show
// only Mars.
func TestMarsFactions(t *testing.T) {
	e := engine(t)

	for q, want := range map[string]bool{"h:mars": true, "h:elders": true, "h:logos": false} {
		r, err := e.Search(q)
		if err != nil {
			t.Fatal(err)
		}

		if got := slices.ContainsFunc(r.Items, func(it Item) bool {
			return it.Card.ID == "mothergun-mars"
		}); got != want {
			t.Errorf("%s finds Mothergun: %v, want %v", q, got, want)
		}
	}

	r, err := e.Search("")
	if err != nil {
		t.Fatal(err)
	}

	var order []string
	for _, c := range r.Facets.Houses {
		order = append(order, c.Value)
	}

	if !slices.Contains(order, "mars") || slices.Contains(order, "elders") {
		t.Errorf("house facet = %v, want mars and no elders row", order)
	}

	for _, f := range e.Completions().Fields {
		if f.Name == "house" && slices.Contains(f.Values, "elders") {
			t.Errorf("house completions offer elders: %v", f.Values)
		}
	}
}

// TestOldNoteField checks that the canonical form writes note: as notes:.
func TestOldNoteField(t *testing.T) {
	r, err := engine(t).Search("note:giant")
	if err != nil {
		t.Fatal(err)
	}

	if got := r.Query.String(); got != "notes:giant" {
		t.Errorf("canonical = %q", got)
	}

	r, err = engine(t).Search("is:note")
	if err != nil {
		t.Fatal(err)
	}

	if got := r.Query.String(); got != "notes:" {
		t.Errorf("canonical of is:note = %q", got)
	}
}
