package server

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	kfui "github.com/dmikalova/keyforge-ui"

	"github.com/dmikalova/keyforge-gallery/internal/catalog"
	"github.com/dmikalova/keyforge-gallery/internal/fixture"
)

func darknessHandler(t *testing.T) http.Handler {
	t.Helper()

	ds, err := fixture.WithCertainDarkness()
	if err != nil {
		t.Fatal(err)
	}

	src, err := catalog.NewStatic(ds)
	if err != nil {
		t.Fatal(err)
	}

	return New(src, nil).Handler()
}

// TestCertainDarknessResults checks that "h:darkness r:common,uncommon,rare"
// shows the cards with their art, and that is:mv leaves them out.
func TestCertainDarknessResults(t *testing.T) {
	h := darknessHandler(t)

	cd := get(t, h, "/?q="+url.QueryEscape("h:darkness r:common,uncommon,rare")).Body.String()
	for _, want := range []string{
		kfui.ArtURL("certaindarkness/001-seething-corruption.webp"),
		kfui.ArtURL("certaindarkness/003-black-razor.webp"),
		kfui.ArtURL("certaindarkness/006-mark-of-the-dark.webp"),
		kfui.Icon("set/certaindarkness.svg"),
	} {
		if !strings.Contains(cd, want) {
			t.Errorf("the Darkness results have no %q", want)
		}
	}

	mv := get(t, h, "/?q="+url.QueryEscape("is:mv")).Body.String()
	if strings.Contains(mv, "/certaindarkness/") {
		t.Error("is:mv shows a Certain Darkness card")
	}
}

// TestCertainDarknessCardView checks the card view of a Certain Darkness
// card: the art, the house, the set browse page, and no row of the decks.
func TestCertainDarknessCardView(t *testing.T) {
	body := get(t, darknessHandler(t), "/?card=black-razor-darkness").Body.String()

	for _, want := range []string{
		kfui.ArtURL("certaindarkness/003-black-razor.webp"),
		"Darkness",
		`href="/set/certaindarkness"`,
		"Arthur Magalhaes",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("card view has no %q", want)
		}
	}

	if strings.Contains(body, "https://decks.keyforge.cards/?q=") {
		t.Error("the card view of a Certain Darkness card links to the decks")
	}
}

// TestCertainDarknessSetPage checks that s:cd goes to the set page, and that
// the set page shows the cards.
func TestCertainDarknessSetPage(t *testing.T) {
	h := darknessHandler(t)

	if w := get(t, h, "/?q=set:cd"); w.Header().Get("Location") != "/set/certaindarkness" {
		t.Errorf("set:cd = %d to %q", w.Code, w.Header().Get("Location"))
	}

	w := get(t, h, "/set/certaindarkness")
	body := w.Body.String()

	if w.Code != http.StatusOK || !strings.Contains(body, "Certain Darkness") ||
		!strings.Contains(body, kfui.ArtURL("certaindarkness/003-black-razor.webp")) {
		t.Errorf("set page = %d", w.Code)
	}
}
