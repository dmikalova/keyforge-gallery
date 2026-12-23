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
			`<h2 class="mk-card-title"><a href="https://gallery.keyforge.cards/card/troll-brobnar" target="_blank" rel="noopener">Troll<svg class="mk-icon mk-card-ext"`,
			`<dl class="kf-cv-facts">`,
			`<div class="kf-cv-text">`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: no %s in\n%s", key, want, body)
			}
		}

		for _, notWant := range []string{"<html", "kf-cv-sets", "kf-cv-related"} {
			if strings.Contains(body, notWant) {
				t.Errorf("%s: the standard fragment has %s:\n%s", key, notWant, body)
			}
		}
	}
}

// TestPeekOldSections checks that a peek URL with the sections of the old
// card view (?s=) gives the standard view.
func TestPeekOldSections(t *testing.T) {
	body := get(t, handler(t), "/peek/troll-brobnar?s=line").Body.String()
	if !strings.Contains(body, `<dl class="kf-cv-facts">`) ||
		strings.Contains(body, "mk-card-line") {
		t.Errorf("?s=line gives\n%s", body)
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

// TestCardTitleLinksToDecks checks that the card name of a card page opens
// the decks with the card in a new tab, with the deck list icon.
func TestCardTitleLinksToDecks(t *testing.T) {
	body := get(t, handler(t), "/card/troll-brobnar").Body.String()
	want := `<h1 class="mk-card-title"><a href="https://decks.keyforge.cards/?q=card%28name%3D%22Troll%22%29" ` +
		`target="_blank" rel="noopener" title="Decks with this card">Troll<svg viewBox="0 0 40 40" ` +
		`aria-hidden="true" class="mk-card-ext decks-title-icon"`

	if !strings.Contains(body, want) {
		t.Errorf("no decks link on the card name in %s", body)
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
