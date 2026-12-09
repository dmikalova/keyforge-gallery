package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/dmikalova/keyforge-data/card"
	kfui "github.com/dmikalova/keyforge-ui"

	"github.com/dmikalova/keyforge-gallery/internal/catalog"
	"github.com/dmikalova/keyforge-gallery/internal/fixture"
	"github.com/dmikalova/keyforge-gallery/internal/locale"
)

// germanHandler serves the fixture with a German title, text and image of
// 1-2 Punch.
func germanHandler(t *testing.T) http.Handler {
	t.Helper()

	ds, err := fixture.Dataset()
	if err != nil {
		t.Fatal(err)
	}

	src, err := catalog.NewStatic(ds)
	if err != nil {
		t.Fatal(err)
	}

	src.WithLocales(locale.New([]*card.Localized{{
		Locale: "de", Cards: len(ds.Cards), Translated: 1,
		Printings: map[string]map[string]card.Localization{
			"1-2-punch-brobnar": {"ageofascension/001": {
				Title:  "1-2-Faust im Gesicht",
				Text:   "Spielen: Betäube eine feindliche Kreatur.",
				Flavor: "Riesen können zählen.",
				Image:  "de/ageofascension/001.webp",
			}},
		},
	}}))

	s := New(src, nil)
	s.seed = func() uint64 { return 42 }

	return s.Handler()
}

func TestCardPageInGerman(t *testing.T) {
	h := germanHandler(t)
	w := get(t, h, "/card/1-2-punch-brobnar?lang=de")
	body := w.Body.String()

	for _, want := range []string{
		`<html lang="de"`,
		`1-2-Faust im Gesicht`,
		`<strong>Spielen:</strong>`,
		`Riesen können zählen.`,
		`images/cards/de/ageofascension/001.webp`,
		`hreflang="de" href="https://gallery.keyforge.cards/card/1-2-punch-brobnar?lang=de"`,
		`hreflang="x-default" href="https://gallery.keyforge.cards/card/1-2-punch-brobnar"`,
		`rel="canonical" href="https://gallery.keyforge.cards/card/1-2-punch-brobnar?lang=de"`,
		`id="mk-lang"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the German card page has no %q", want)
		}
	}

	if c := w.Result().
		Cookies(); len(c) != 1 || c[0].Name != kfui.LangCookie ||
		c[0].Value != "de" {
		t.Errorf("cookies = %v, want %s=de", c, kfui.LangCookie)
	}
}

func TestPageLanguageFromCookie(t *testing.T) {
	h := germanHandler(t)

	r := httptest.NewRequest(http.MethodGet, "/?q=punch", nil)
	r.AddCookie(&http.Cookie{Name: kfui.LangCookie, Value: "de"})

	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if body := w.Body.String(); !strings.Contains(body, `alt="1-2-Faust im Gesicht"`) {
		t.Error("the tile has no German title")
	}

	if len(w.Result().Cookies()) != 0 {
		t.Error("a page without the parameter sets the cookie")
	}

	if v := w.Header().Values("Vary"); !strings.Contains(strings.Join(v, ","), "Cookie") {
		t.Errorf("Vary = %v", v)
	}
}

func TestEnglishByDefault(t *testing.T) {
	body := get(t, germanHandler(t), "/card/1-2-punch-brobnar").Body.String()

	if !strings.Contains(body, `<html lang="en"`) || strings.Contains(body, "Faust") {
		t.Error("the page without a language is not English")
	}
}

// TestPeekIsEnglishWithoutChoice checks that the peek of another site
// does not follow Accept-Language.
func TestPeekIsEnglishWithoutChoice(t *testing.T) {
	h := germanHandler(t)

	r := httptest.NewRequest(http.MethodGet, "/peek/1-2-punch-brobnar", nil)
	r.Header.Set("Accept-Language", "de")

	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if bytes.Contains(w.Body.Bytes(), []byte("Faust")) {
		t.Error("the peek follows Accept-Language")
	}

	if body := get(t, h, "/peek/1-2-punch-brobnar?lang=de").Body.String(); !strings.Contains(
		body, "1-2-Faust im Gesicht",
	) {
		t.Error("the peek with lang=de is not German")
	}
}

func TestBrowseRedirectKeepsTheLanguage(t *testing.T) {
	h := germanHandler(t)

	for _, target := range []string{"/?q=house%3Abrobnar&lang=de", "/house/Brobnar?lang=de"} {
		if got := get(t, h, target).Header().Get("Location"); got != "/house/brobnar?lang=de" {
			t.Errorf("%s redirects to %q", target, got)
		}
	}
}

// TestSearchFindsTheGermanTitle checks that a bare word matches the title
// of a card in another language.
func TestSearchFindsTheGermanTitle(t *testing.T) {
	body := get(t, germanHandler(t), "/?q=faust").Body.String()

	if !strings.Contains(body, `data-id="1-2-punch-brobnar"`) {
		t.Error("faust does not find 1-2 Punch")
	}

	body = get(t, germanHandler(t), "/?q="+url.QueryEscape(`x:"betäube eine"`)).Body.String()
	if !strings.Contains(body, `data-id="1-2-punch-brobnar"`) {
		t.Error("the German text does not find 1-2 Punch")
	}
}

// TestLanguageQueryShowsItsImages checks that lang:de on an English page
// shows the German image with the English title, and lang:en on a German
// page shows the English image with the German title.
func TestLanguageQueryShowsItsImages(t *testing.T) {
	h := germanHandler(t)

	body := get(t, h, "/?q="+url.QueryEscape("lang:german 1-2 punch")).Body.String()
	if !strings.Contains(body, "images/cards/de/ageofascension/001.webp") {
		t.Error("lang:german shows no German image")
	}

	if strings.Contains(body, "1-2-Faust im Gesicht") ||
		!strings.Contains(body, `<html lang="en"`) {
		t.Error("lang:german changes the language of the page")
	}

	body = get(t, h, "/?lang=de&q="+url.QueryEscape("lang:en 1-2 punch")).Body.String()
	if strings.Contains(body, "images/cards/de/ageofascension/001.webp") {
		t.Error("lang:en on a German page shows the German image")
	}

	if !strings.Contains(body, "1-2-Faust im Gesicht") {
		t.Error("lang:en on a German page loses the German title")
	}
}
