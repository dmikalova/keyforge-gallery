package web

import (
	"strings"
	"testing"

	"github.com/dmikalova/keyforge-data/card"
	kfui "github.com/dmikalova/keyforge-ui"

	"github.com/dmikalova/keyforge-gallery/internal/search"
)

func TestFirstCount(t *testing.T) {
	cases := []struct{ at, total, want int }{
		{0, 1000, BatchSize},
		{0, 10, 10},
		{59, 1000, 120},
		{60, 1000, 180},
		{240, 1000, 360},
		{240, 250, 250},
		{1150, 100_000, 1260},
		// At the end of a long list, the page renders up to the last tile.
		{1398, 1402, 1402},
		{5990, 100_000, MaxRestore},
		{-5, 1000, BatchSize},
		{1_000_000, 100_000, MaxRestore},
	}
	for _, c := range cases {
		if got := FirstCount(c.at, c.total); got != c.want {
			t.Errorf("FirstCount(%d, %d) = %d, want %d", c.at, c.total, got, c.want)
		}
	}
}

func TestFlavorLinesKeepTheAttribution(t *testing.T) {
	lines := flavorLines("“Onward!”\n—Squire Alys", &card.Card{})
	if len(lines) != 2 || lines[1][0].Text != "—Squire Alys" {
		t.Errorf("lines = %+v, want the attribution on its own line", lines)
	}
}

func TestCommas(t *testing.T) {
	for n, want := range map[int]string{0: "0", 33: "33", 999: "999", 1670: "1,670", 1234567: "1,234,567"} {
		if got := commas(n); got != want {
			t.Errorf("commas(%d) = %q, want %q", n, got, want)
		}
	}
}

// TestCardViewNamesFlagsAndSets checks the card view of a token creature: the
// flags have their names, the type icon is the creature icon, the rarity
// icon is the token creature icon, and the set chip shows the set code.
func TestCardViewNamesFlagsAndSets(t *testing.T) {
	c := &card.Card{
		ID: "grumpus-brobnar", Title: "Grumpus", House: "brobnar", Type: "creature",
		Flags: []string{"reference", "tokencreature"},
		Printings: []card.Printing{
			{Set: "windsofexchange", Number: "T01", Rarity: "Token Creature"},
		},
	}
	v := NewCardView(c, 0, nil,
		func(string) (string, string) { return "WoE", "Winds of Exchange" },
		func(string) *card.Card { return nil })

	var flags []string
	for _, f := range v.Flags {
		flags = append(flags, f.Value)
	}
	if len(flags) != 2 || flags[0] != "Reference" || flags[1] != "Token Creature" {
		t.Errorf("flags = %v", flags)
	}
	if v.Type.Icon.URL != kfui.IconBase+"type/creature.svg" {
		t.Errorf("type icon = %q, want the creature icon", v.Type.Icon.URL)
	}
	if v.Rarities[0].Icon.URL != kfui.IconBase+"type/tokencreature.svg" {
		t.Errorf("rarity icon = %q, want the token creature icon", v.Rarities[0].Icon.URL)
	}
	if p := v.Prints[0]; p.Label != "WoE #T01" || p.Name != "Winds of Exchange #T01" ||
		p.Set.Value != "Winds of Exchange" {
		t.Errorf("set chip = %q / %q / %q", p.Label, p.Name, p.Set.Value)
	}
}

// TestThumbSkipsMaverickPrintings checks that a related-card thumbnail is
// the newest printing that is not a maverick.
func TestThumbSkipsMaverickPrintings(t *testing.T) {
	c := &card.Card{Printings: []card.Printing{
		{Set: "grimreminders", Number: "155", Image: "grimreminders/155.webp"},
		{Set: "menagerie", Number: "233", Image: "menagerie/233.webp", Maverick: true},
	}}
	if got := Thumb(c); !strings.HasSuffix(got, "grimreminders/155.webp") {
		t.Errorf("thumb = %q, want the Grim Reminders image", got)
	}
}

// TestPrintsShowNoMaverickMark checks that a maverick printing has no art
// note and no grey frame error, and that other errors stay.
func TestPrintsShowNoMaverickMark(t *testing.T) {
	c := &card.Card{Printings: []card.Printing{
		{Set: "grimreminders", Number: "155", Image: "grimreminders/155.webp"},
		{
			Set: "menagerie", Number: "233", Image: "grimreminders/155.webp", Maverick: true,
			Errors: []string{card.ErrGreyFrame, "blank art box"},
		},
	}}
	v := NewCardView(c, 0, nil,
		func(string) (string, string) { return "Men", "Menagerie" },
		func(string) *card.Card { return nil })
	p := v.Prints[1]
	if p.ArtFrom != "" || strings.Contains(p.Name, "Maverick") {
		t.Errorf("print = %q / %q, want no maverick mark", p.ArtFrom, p.Name)
	}
	if len(p.Errors) != 1 || p.Errors[0] != "Blank art box" {
		t.Errorf("errors = %v, want only the blank art box", p.Errors)
	}
}

func TestRelatedShowsEachCardOneTime(t *testing.T) {
	cards := map[string]*card.Card{
		"a": {ID: "a", Title: "A"}, "b": {ID: "b", Title: "B"}, "c": {ID: "c", Title: "C"},
	}
	c := &card.Card{ID: "self", Related: []card.Related{
		{Label: "Mentioned by", Cards: []string{"a", "b"}},
		{Label: "Always together", Cards: []string{"a"}},
		{Label: "Sometimes with", Cards: []string{"b", "c"}},
	}}

	got := relatedViews(c, func(id string) *card.Card { return cards[id] })

	var s []string
	for _, rv := range got {
		var ids []string
		for _, rc := range rv.Cards {
			ids = append(ids, rc.ID)
		}

		s = append(s, rv.Label+"="+strings.Join(ids, ","))
	}

	if want := "Always together=a|Sometimes with=b,c"; strings.Join(s, "|") != want {
		t.Errorf("related = %s, want %s", strings.Join(s, "|"), want)
	}
}

// TestCardViewSkybeastRarity checks that a skybeast shows the skybeast
// rarity, and that its rarity filter stays special.
func TestCardViewSkybeastRarity(t *testing.T) {
	c := &card.Card{
		ID: "beast", Title: "Beast", Type: "creature", Group: "skybeast",
		Printings: []card.Printing{{Set: "aemberskies", Number: "S01", Rarity: "Special"}},
	}
	v := NewCardView(c, 0, nil,
		func(string) (string, string) { return "AS", "Æmber Skies" },
		func(string) *card.Card { return nil })

	r := v.Rarities[0]
	if r.Value != "Skybeast" || r.Icon.URL != kfui.IconBase+"rarity/skybeast.svg" ||
		r.Term != search.FieldTerm("rarity", "special") {
		t.Errorf("rarity = %+v", r)
	}
}

// TestPrintsShowTheirOwnRarity checks that an anomaly printing and a common
// reprint each show only their own rarity.
func TestPrintsShowTheirOwnRarity(t *testing.T) {
	c := &card.Card{
		ID: "ecto", Title: "Ecto-Charge", Type: "action",
		Printings: []card.Printing{
			{Set: "winds", Number: "A11", Rarity: "Rare", Anomaly: true},
			{Set: "grimreminders", Number: "155", Rarity: "Common"},
		},
	}
	v := NewCardView(c, 0, nil,
		func(string) (string, string) { return "X", "Set" },
		func(string) *card.Card { return nil })

	if got := v.Prints[0].Rarity.Value; got != "Anomaly" {
		t.Errorf("print 0 rarity = %q, want Anomaly", got)
	}

	if got := v.Prints[1].Rarity.Value; got != "Common" {
		t.Errorf("print 1 rarity = %q, want Common", got)
	}
}

func TestDecksURL(t *testing.T) {
	t.Parallel()

	got := DecksURL(`Library "Access"`)
	want := "https://decks.keyforge.cards/?q=card%28name%3D%22Library+Access%22%29"

	if got != want {
		t.Errorf("DecksURL = %q, want %q", got, want)
	}

	for _, tc := range []struct {
		group string
		want  bool
	}{
		{"", true},
		{"anomaly", true},
		{"prophecy", true},
		{"archonpower", true},
		{"thetide", true},
		{"reference", false},
		{search.GroupCommunity, false},
		{search.GroupVaultAssault, false},
	} {
		c := &card.Card{ID: "x", Title: "X", Group: tc.group}
		v := NewCardView(c, 0, search.Labels{}, func(string) (string, string) { return "", "" },
			func(string) *card.Card { return nil })
		if (v.DecksURL != "") != tc.want {
			t.Errorf("%s: DecksURL = %q, want link %v", tc.group, v.DecksURL, tc.want)
		}
	}
}

// TestArchitectName checks that an anonymous architect shows no name, even
// if the data has one.
func TestArchitectName(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		a    card.Architect
		want string
	}{
		{card.Architect{Kind: card.ArchitectPublic, Name: "dmikalova"}, "dmikalova"},
		{card.Architect{Kind: card.ArchitectAnonymous, Name: "secret"}, "Anonymous"},
		{card.Architect{Kind: card.ArchitectUnknown}, "Unknown"},
	} {
		if got := architectName(&tc.a); got != tc.want {
			t.Errorf("architectName(%+v) = %q, want %q", tc.a, got, tc.want)
		}
	}
}

// TestCardViewCounters checks that each counter type of a card is a value
// of the view that searches counter:<type>.
func TestCardViewCounters(t *testing.T) {
	t.Parallel()

	c := &card.Card{ID: "x", Title: "X", Counters: []string{"nay", "yea"}}
	v := NewCardView(c, 0, search.Labels{}, func(string) (string, string) { return "", "" },
		func(string) *card.Card { return nil })

	if len(v.Counters) != 2 || v.Counters[0].Value != "Nay" ||
		v.Counters[1].Term != "counter:yea" {
		t.Errorf("Counters = %+v, want Nay and Yea with counter: terms", v.Counters)
	}
}
