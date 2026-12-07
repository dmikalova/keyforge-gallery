package server

import (
	"net/http"
	"strings"
	"testing"
)

func TestPeekFragment(t *testing.T) {
	h := handler(t)

	for _, key := range []string{"troll-brobnar", "Troll", "troll"} {
		w := get(t, h, "/peek/"+key)
		if w.Code != http.StatusOK {
			t.Fatalf("%s: status %d", key, w.Code)
		}

		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("%s: Access-Control-Allow-Origin %q", key, got)
		}

		if got := w.Header().Get("X-Robots-Tag"); !strings.Contains(got, "noindex") {
			t.Errorf("%s: X-Robots-Tag %q", key, got)
		}

		body := w.Body.String()
		for _, want := range []string{
			`<div class="mk-card">`,
			`<h2 class="mk-card-title"><a href="https://gallery.keyforge.cards/card/troll-brobnar" target="_blank" rel="noopener">Troll</a></h2>`,
			`class="mk-card-line"`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: no %s in\n%s", key, want, body)
			}
		}

		if strings.Contains(body, "<html") || strings.Contains(body, "mk-card-text") {
			t.Errorf("%s: the compact fragment has a page or the text:\n%s", key, body)
		}
	}
}

func TestPeekSections(t *testing.T) {
	body := get(t, handler(t), "/peek/troll-brobnar?s=text").Body.String()
	if !strings.Contains(body, `class="mk-card-text"`) || strings.Contains(body, "mk-card-line") {
		t.Errorf("?s=text gives\n%s", body)
	}
}

func TestPeekUnknownCard(t *testing.T) {
	w := get(t, handler(t), "/peek/no-such-card")
	if w.Code != http.StatusNotFound {
		t.Errorf("status %d", w.Code)
	}
}

func TestCardPageByTitle(t *testing.T) {
	w := get(t, handler(t), "/card/Troll")
	if w.Code != http.StatusMovedPermanently ||
		w.Header().Get("Location") != "/card/troll-brobnar" {
		t.Errorf("status %d, Location %q", w.Code, w.Header().Get("Location"))
	}

	if w := get(t, handler(t), "/card/no-such-card"); w.Code != http.StatusNotFound {
		t.Errorf("unknown card: status %d", w.Code)
	}
}

// TestCardPagePrinting checks that ?p= on a card page shows that printing:
// the set rows of the card view on another site link to it.
func TestCardPagePrinting(t *testing.T) {
	body := get(t, handler(t), "/card/troll-brobnar?p=0").Body.String()
	if !strings.Contains(body, `<div class="kf-cv-text" data-print="0">`) ||
		!strings.Contains(body, `<div class="kf-cv-text" data-print="1" hidden>`) {
		t.Errorf("?p=0 does not show the first printing:\n%s", body)
	}

	body = get(t, handler(t), "/card/troll-brobnar?p=9").Body.String()
	if !strings.Contains(body, `<div class="kf-cv-text" data-print="1">`) {
		t.Errorf("?p=9 does not show the default printing:\n%s", body)
	}
}
