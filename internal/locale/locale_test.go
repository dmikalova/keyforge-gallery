package locale

import (
	"testing"

	"github.com/dmikalova/keyforge-data/card"
)

func sample() (*card.Card, *Catalog) {
	c := &card.Card{
		ID:    "anger-brobnar",
		Title: "Anger",
		Text:  "Play: Ready and fight with a friendly creature.",
		Printings: []card.Printing{
			{Set: "callofthearchons", Number: "001", Flavor: "English flavor"},
			{Set: "menagerie", Number: "010"},
		},
	}

	cat := New([]*card.Localized{{
		Locale: "de", Cards: 4, Translated: 3,
		Printings: map[string]map[string]card.Localization{
			"anger-brobnar": {"callofthearchons/001": {
				Title: "Zorn", Text: "Spielen: Mache eine Kreatur spielbereit.",
				Flavor: "Deutsch", Image: "de/callofthearchons/001.webp",
			}},
		},
	}, {Locale: "zhhans", Cards: 4}})

	return c, cat
}

func TestLanguages(t *testing.T) {
	_, cat := sample()

	got := cat.Languages()
	if len(got) != 3 || got[0].Code != "en" || got[1].Code != "de" || got[2].Code != "zh-Hans" {
		t.Fatalf("Languages = %+v", got)
	}

	if got[1].Note != "75%" {
		t.Errorf("de note = %q, want 75%%", got[1].Note)
	}

	if !cat.Has("zh-Hans") || cat.Has("fr") || !cat.Has("en") {
		t.Error("Has is wrong")
	}
}

// TestPrintingFallback checks that a printing without a translation takes
// the title and the text of another printing, and keeps the English flavor
// text and image.
func TestPrintingFallback(t *testing.T) {
	c, cat := sample()
	de := cat.Text("de")

	if de.English() || de.Tag() != "de" {
		t.Fatal("de is English")
	}

	if got := de.Title(c); got != "Zorn" {
		t.Errorf("Title = %q", got)
	}

	own := de.Printing(c, 0)
	if own.Flavor != "Deutsch" || own.Image == "" {
		t.Errorf("own printing = %+v", own)
	}

	other := de.Printing(c, 1)
	if other.Title != "Zorn" || other.Text == "" || other.Flavor != "" || other.Image != "" {
		t.Errorf("other printing = %+v", other)
	}

	if !de.HasImage(c, &c.Printings[0]) || de.HasImage(c, &c.Printings[1]) {
		t.Error("HasImage is wrong")
	}

	// A printing with its own English text keeps it.
	c.Printings[1].Text = "Play: Something else."
	if got := de.Printing(c, 1).Text; got != "" {
		t.Errorf("changed printing text = %q, want English", got)
	}

	en := cat.Text("en")
	if !en.English() || en.Title(c) != "Anger" || en.Printing(c, 0).Title != "" {
		t.Error("English is not the English text")
	}
}

// TestLocalLangs checks the languages of each printing for the language:
// field.
func TestLocalLangs(t *testing.T) {
	_, cat := sample()

	got := cat.Local().Langs["anger-brobnar"]
	if len(got) != 1 || len(got["callofthearchons/001"]) != 1 ||
		got["callofthearchons/001"][0] != "de" {
		t.Errorf("Langs = %v, want de for callofthearchons/001", got)
	}
}
