package server

import (
	"net/http"
	"strings"
	"testing"

	kfui "github.com/dmikalova/keyforge-ui"
)

// TestRandomTileRoutes checks the routes of the random tile: a seed out of
// range gets a 404, and a tile that cannot be drawn a 503 that no cache
// keeps. The draw of a tile is in the og tests, without the network.
func TestRandomTileRoutes(t *testing.T) {
	src := testSource(t)

	s := New(src, nil)
	s.og = nil
	h := s.Handler()

	for _, p := range []string{kfui.LiveTilePath, kfui.LiveMaskPath} {
		if w := get(t, h, p+"?s=1000"); w.Code != http.StatusNotFound {
			t.Errorf("%s seed 1000: %d, want 404", p, w.Code)
		}

		w := get(t, h, p+"?s=4")
		if w.Code != http.StatusServiceUnavailable ||
			w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s without previews: %d %q", p, w.Code, w.Header().Get("Cache-Control"))
		}
	}
}

// TestTilePicksCards checks that a seed picks cards with images, the same
// cards each time, and that another seed picks other cards.
func TestTilePicksCards(t *testing.T) {
	res, err := testSource(t).Engine().Search("")
	if err != nil {
		t.Fatal(err)
	}

	a := pickImages(res.Items, 1, collageCards)
	b := pickImages(res.Items, 1, collageCards)
	c := pickImages(res.Items, 2, collageCards)

	if len(a) != collageCards || len(c) != collageCards {
		t.Fatalf("%d and %d cards, want %d", len(a), len(c), collageCards)
	}

	if strings.Join(a, " ") != strings.Join(b, " ") {
		t.Error("the same seed picks other cards")
	}

	if strings.Join(a, " ") == strings.Join(c, " ") {
		t.Error("another seed picks the same cards")
	}
}
