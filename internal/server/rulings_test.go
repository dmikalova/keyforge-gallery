package server

import (
	"strings"
	"testing"

	"github.com/dmikalova/keyforge-data/rulingsfeed"

	"github.com/dmikalova/keyforge-gallery/internal/catalog"
	"github.com/dmikalova/keyforge-gallery/internal/fixture"
)

type staticRulings struct{ ix *rulingsfeed.Index }

func (s staticRulings) Current() *rulingsfeed.Index { return s.ix }

func TestCardRulings(t *testing.T) {
	ds, err := fixture.Dataset()
	if err != nil {
		t.Fatal(err)
	}

	src, err := catalog.NewStatic(ds)
	if err != nil {
		t.Fatal(err)
	}

	f, err := rulingsfeed.Parse([]byte(`{"version":1,"rulings":[
		{"id":"f1","kind":"faq","authority":"mbr","question":"Does Troll heal?","answer":"Yes, as Ogre does.",
		 "answerWiki":"Yes, as [[Ogre]] does.","cards":["troll-brobnar"],"date":"2019-01-19",
		 "mentions":[{"id":"ogre-brobnar","title":"Ogre"}]}]}`))
	if err != nil {
		t.Fatal(err)
	}

	h := New(src, nil).WithRulings(staticRulings{rulingsfeed.NewIndex(f)}).Handler()

	for _, path := range []string{"/card/troll-brobnar", "/peek/troll-brobnar"} {
		body := get(t, h, path).Body.String()
		if !strings.Contains(body, "<strong>Q:</strong> Does Troll heal?") ||
			!strings.Contains(body, ">FAQ<") {
			t.Errorf("%s has no ruling", path)
		}

		if !strings.Contains(body, `as <a class="kf-cv-mention"`) ||
			!strings.Contains(body, `>Ogre</a> does.`) {
			t.Errorf("%s does not link the card name in the ruling", path)
		}
	}

	if body := get(
		t,
		handler(t),
		"/card/troll-brobnar",
	).Body.String(); strings.Contains(
		body,
		`class="kf-cv-related kf-cv-rulings"`,
	) {
		t.Error("a site without the feed shows rulings")
	}
}
