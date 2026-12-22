package server

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	kfui "github.com/dmikalova/keyforge-ui"

	"github.com/dmikalova/keyforge-gallery/internal/catalog"
	"github.com/dmikalova/keyforge-gallery/internal/fixture"
	"github.com/dmikalova/keyforge-gallery/internal/search"
)

func variantHandler(t *testing.T) http.Handler {
	t.Helper()

	ds, err := fixture.WithVariants()
	if err != nil {
		t.Fatal(err)
	}

	src, err := catalog.NewStatic(ds)
	if err != nil {
		t.Fatal(err)
	}

	s := New(src, nil)
	s.seed = func() uint64 { return 42 }

	return s.Handler()
}

// TestCommunityCardView checks the card view of a Community card: the
// image, the skip box, the QR link to the other site, the set browse page,
// and no row of the decks with the card.
func TestCommunityCardView(t *testing.T) {
	body := get(t, variantHandler(t), "/?card=community-001").Body.String()

	for _, want := range []string{
		kfui.ArtURL("community/001-keyforge.webp"),
		`class="kf-cv-text kf-cv-text-after"`,
		`<strong>Skip:</strong> This card cannot be skipped.`,
		`<a class="kf-cv-value" href="https://keyforging.com/" target="_blank" rel="noopener nofollow">`,
		`keyforging.com`,
		`href="/set/community2025"`,
		kfui.Icon("set/community.svg"),
	} {
		if !strings.Contains(body, want) {
			t.Errorf("card view has no %q", want)
		}
	}

	if strings.Contains(body, "https://decks.keyforge.cards/?q=") {
		t.Error("the card view of a Community card links to the decks")
	}
}

func TestVaultAssaultPeek(t *testing.T) {
	w := get(t, variantHandler(t), "/peek/va-va04")
	body := w.Body.String()

	for _, want := range []string{"Destruction", "Initiative", kfui.ArtURL("vaultassault/va04-destruction.webp"), "Boon"} {
		if !strings.Contains(body, want) {
			t.Errorf("peek has no %q", want)
		}
	}
}

// TestIsMVResults checks that is:mv leaves out the variant cards, and that
// the search without it shows them.
func TestIsMVResults(t *testing.T) {
	h := variantHandler(t)

	all := get(t, h, "/?q="+url.QueryEscape("h:none")).Body.String()
	mv := get(t, h, "/?q="+url.QueryEscape("h:none is:mv")).Body.String()

	if !strings.Contains(all, kfui.ArtURL("vaultassault/va01-first-player.webp")) {
		t.Error("the search has no Vault Assault card")
	}

	if strings.Contains(mv, kfui.ArtURL("vaultassault/va01-first-player.webp")) ||
		strings.Contains(mv, "/community/") {
		t.Error("is:mv shows a variant card")
	}
}

// TestDailyCardIsAMasterVaultCard checks the card of the day of 60 days:
// it is never a variant card.
func TestDailyCardIsAMasterVaultCard(t *testing.T) {
	ds, err := fixture.WithVariants()
	if err != nil {
		t.Fatal(err)
	}

	src, err := catalog.NewStatic(ds)
	if err != nil {
		t.Fatal(err)
	}

	for i := range 60 {
		if c := previewCard(src.Engine(), uint64(i)); c == nil || search.IsVariant(c) {
			t.Errorf("pick %d: the preview card is %+v", i, c)
		}
	}
}
