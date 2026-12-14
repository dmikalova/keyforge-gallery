package og

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"strings"
	"testing"

	kfpreview "github.com/dmikalova/keyforge-ui/preview"
)

func TestCollageIsALinkPreview(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}

	// No card images: the collage still has the background and the name.
	b, err := r.Collage(context.Background(), "test", "KeyForge card gallery", nil)
	if err != nil {
		t.Fatal(err)
	}

	img, err := jpeg.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}

	if s := img.Bounds().Size(); s.X != Width || s.Y != Height {
		t.Errorf("size = %v, want %dx%d", s, Width, Height)
	}

	if again, _ := r.Collage(
		context.Background(),
		"test",
		"KeyForge card gallery",
		nil,
	); !bytes.Equal(
		again,
		b,
	) {
		t.Error("the same key gives another image")
	}
}

func TestWrap(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}

	lines := wrap(r.faces.body, "Before Fight: Deal 1 damage to each enemy creature.", 300)
	if len(lines) < 2 {
		t.Errorf("lines = %q, want the text in more than one line", lines)
	}
}

func TestWrapListBreaksBetweenItems(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}

	lines := wrapList(r.faces.small, strings.Repeat("VM23 #064 · ", 20), 400)
	if len(lines) < 2 {
		t.Fatalf("lines = %q, want more than one line", lines)
	}

	for _, l := range lines {
		if strings.HasPrefix(l, "·") || strings.HasSuffix(l, "·") {
			t.Errorf("line %q starts or ends with the separator", l)
		}
	}
}

func TestCardFitsALongText(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}

	long := strings.Repeat("Before Fight: Deal 1 damage to each enemy creature. ", 30)

	b, err := r.Card(context.Background(), "long", "", CardText{
		Title:  "A Card With A Long Name That Wraps",
		Head:   "Shadows · Creature · P 3",
		Traits: "Human · Thief",
		Body:   long + "\n" + long,
		Rarity: "Rare",
		Sets:   strings.Repeat("WoE #193 · ", 12),
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := jpeg.Decode(bytes.NewReader(b)); err != nil {
		t.Fatal(err)
	}
}

// TestTileSpec checks that the random tile has the cards in its fan, and
// that a card image that does not load fails the tile.
func TestTileSpec(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}

	urls := []string{"a.webp", "b.webp", "c.webp"}
	for _, u := range urls {
		r.cards.put(u, image.NewRGBA(image.Rect(0, 0, 30, 42)))
	}

	s, err := r.TileSpec(context.Background(), urls)
	if err != nil || len(s.Cards) != len(urls) {
		t.Fatalf("spec: %d cards, %v", len(s.Cards), err)
	}

	if _, _, err := kfpreview.TileLayer(s); err != nil {
		t.Fatal(err)
	}

	if _, err := r.TileSpec(
		context.Background(),
		append(urls, "http://127.0.0.1:1/x.webp"),
	); err == nil {
		t.Error("a card image that does not load: want an error")
	}
}

// TestGrid checks the rows of a grid, and that a card image that does not
// load is left out.
func TestGrid(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}

	var urls []string

	for i := range 8 {
		u := string(rune('a'+i)) + ".webp"
		urls = append(urls, u)
		r.cards.put(u, image.NewRGBA(image.Rect(0, 0, 30, 42)))
	}

	for _, tc := range []struct {
		urls       []string
		cols, rows int
	}{
		{urls[:1], 1, 1},
		{urls[:6], GridColumns, 1},
		{urls, GridColumns, 2},
		{append(urls[:3:3], "http://127.0.0.1:1/x.webp"), 3, 1},
	} {
		b, err := r.Grid(context.Background(), strings.Join(tc.urls, " "), tc.urls)
		if err != nil {
			t.Fatal(err)
		}

		img, err := jpeg.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}

		wantW := tc.cols*gridCellW + (tc.cols+1)*gridGap
		wantH := tc.rows*gridCellH + (tc.rows+1)*gridGap

		if s := img.Bounds().Size(); s.X != wantW || s.Y != wantH {
			t.Errorf("%d cards: size %v, want %dx%d", len(tc.urls), s, wantW, wantH)
		}
	}

	if _, err := r.Grid(context.Background(), "none", nil); err == nil {
		t.Error("no cards: want an error")
	}
}
