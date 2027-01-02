package server

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/dmikalova/keyforge-data/card"
	kfui "github.com/dmikalova/keyforge-ui"
	"github.com/dmikalova/mklv-ui/gate"
	"github.com/dmikalova/mklv-ui/lazylink"

	"github.com/dmikalova/keyforge-gallery/internal/catalog"
	"github.com/dmikalova/keyforge-gallery/internal/fixture"
	"github.com/dmikalova/keyforge-gallery/internal/search"
	"github.com/dmikalova/keyforge-gallery/internal/web"
)

func handler(t *testing.T) http.Handler {
	t.Helper()

	ds, err := fixture.Dataset()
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

// get sends a request as a browser that ran the script of the gate page.
func get(t *testing.T, h http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()

	r := httptest.NewRequest(http.MethodGet, target, nil)
	r.AddCookie(&http.Cookie{Name: gate.Cookie, Value: "1"})

	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	return w
}

func TestPageShowsResultsAndFacets(t *testing.T) {
	w := get(t, handler(t), "/?q="+url.QueryEscape("h:brobnar sort:name"))
	body := w.Body.String()

	for _, want := range []string{
		`<textarea id="q" name="q"`,
		`role="searchbox"`,
		`>house:brobnar sort:name</textarea>`,
		`data-signals="{&#34;q&#34;:&#34;house:brobnar sort:name&#34;}"`,
		`class="tile"`,
		`ageofascension/001.webp`,
		` House</button></h2>`,
		`Power</button></h2>`,
		`Æmber</button></h2>`,
		kfui.Icon("stat/aember.svg"),
		`id="sentinel"`,
		// The count is a polite live region, and the skip link jumps to the
		// results.
		`<p id="count" class="count" role="status" aria-atomic="true" data-count="`,
		`<a class="mk-skip" href="#result-list">Skip to results</a>`,
		`<section id="result-list" class="results">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page has no %q", want)
		}
	}

	if strings.Contains(body, `data-on-intersect`) {
		t.Error("a query with one batch has a live sentinel")
	}
}

// TestPageWithoutResultsKeepsFacets checks a query without results: the
// empty text and the facets of all the cards, with no counts.
func TestPageWithoutResultsKeepsFacets(t *testing.T) {
	body := get(t, handler(t), "/?q="+url.QueryEscape("zzqxqx")).Body.String()

	for _, want := range []string{
		`No card matches the query.`,
		`href="/syntax"`,
		` House</button></h2>`,
		`class="zero"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page has no %q", want)
		}
	}
}

func TestPageShowsParseError(t *testing.T) {
	body := get(t, handler(t), "/?q="+url.QueryEscape("t:creature hose:dis")).Body.String()

	for _, want := range []string{`role="alert"`, `<mark>hose</mark>:dis`, `<code>house</code>`, `<p id="count" class="mk-sr" role="status"`} {
		if !strings.Contains(body, want) {
			t.Errorf("page has no %q\n%s", want, body)
		}
	}
}

func TestRandomSortGetsASeed(t *testing.T) {
	w := get(t, handler(t), "/?q="+url.QueryEscape("sort:random"))
	if w.Code != http.StatusSeeOther {
		t.Fatalf("status %d, want 303", w.Code)
	}

	if loc := w.Header().Get("Location"); loc != "/?q="+url.QueryEscape("sort:random(42)") {
		t.Errorf("Location = %s", loc)
	}
}

func TestBatchAppendsTiles(t *testing.T) {
	w := get(t, handler(t), "/batch?q=&offset=30")
	body := w.Body.String()

	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Errorf("Content-Type = %s", ct)
	}

	for _, want := range []string{"selector #grid", "mode append", `class="tile"`, `data-i="30"`, `id="sentinel"`} {
		if !strings.Contains(body, want) {
			t.Errorf("batch has no %q\n%s", want, body)
		}
	}
}

func TestRandomRedirectsToOneCard(t *testing.T) {
	w := get(t, handler(t), "/random?q="+url.QueryEscape("is:eviltwin"))
	want := "/?q=" + url.QueryEscape(`n="Krump" h:brobnar is:eviltwin`)

	if loc := w.Header().Get("Location"); loc != want {
		t.Errorf("Location = %s, want %s", loc, want)
	}
}

func TestExportHasImageURLs(t *testing.T) {
	w := get(t, handler(t), "/api/cards?q="+url.QueryEscape("n=troll"))

	var out exportResult
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}

	if out.Count != 1 || len(out.Cards[0].Printings) != 2 {
		t.Fatalf("export = %+v", out)
	}

	if img := out.Cards[0].Printing.Image; img != "" {
		t.Errorf("image = %s, want empty (the fixture has no image for this printing)", img)
	}

	if img := out.Cards[0].Printings[0].Image; img != card.ImageBase+"callofthearchons/048.webp" {
		t.Errorf("first printing image = %s", img)
	}

	if w := get(t, handler(t), "/api/cards?q=hose:dis"); w.Code != http.StatusBadRequest {
		t.Errorf("bad query status %d, want 400", w.Code)
	}
}

func TestComplete(t *testing.T) {
	w := get(t, handler(t), "/api/complete")

	var out search.Completions
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}

	names := map[string]bool{}
	for _, f := range out.Fields {
		names[f.Name] = true
	}

	if w.Code != http.StatusOK || !names["house"] || !names["name"] {
		t.Fatalf("status %d, fields %v", w.Code, names)
	}
}

func TestSyntaxAndHealth(t *testing.T) {
	h := handler(t)
	if w := get(
		t,
		h,
		"/syntax",
	); w.Code != http.StatusOK ||
		!bytes.Contains(w.Body.Bytes(), []byte("Search examples")) {
		t.Errorf("syntax: %d", w.Code)
	}

	// The modal loads only the text, without the page around it.
	frag := get(t, h, "/syntax/content")
	if frag.Code != http.StatusOK ||
		!bytes.Contains(frag.Body.Bytes(), []byte(`id="syntax-title"`)) ||
		bytes.Contains(frag.Body.Bytes(), []byte("<html")) {
		t.Errorf("syntax content: %d %.80q", frag.Code, frag.Body.String())
	}

	page := get(t, h, "/").Body.String()
	// The card count and the size slider are at the top of the side panel.
	if f, s := strings.Index(
		page,
		`class="mk-facets facets"`,
	), strings.Index(
		page,
		`class="summary"`,
	); f < 0 ||
		s < f {
		t.Error("the summary is not in the side panel")
	}

	if !strings.Contains(page, `data-mk-src="/syntax/content"`) ||
		!strings.Contains(page, `href="/syntax"`) {
		t.Error("the page has no syntax modal or no /syntax link")
	}

	var health struct {
		Status  string `json:"status"`
		Version string `json:"version"`
		Cards   int    `json:"cards"`
	}

	w := get(t, h, "/health")
	if err := json.Unmarshal(w.Body.Bytes(), &health); err != nil || health.Status != "ok" ||
		health.Version != "fixture" || health.Cards == 0 {
		t.Errorf("health: %q", w.Body.String())
	}
}

func TestSearchBarIsPlainText(t *testing.T) {
	body := get(t, handler(t), "/?q="+url.QueryEscape("n:troll h:brobnar")).Body.String()
	if !strings.Contains(body, `>name:troll and house:brobnar</textarea>`) {
		t.Error("the search bar does not hold the query text")
	}

	for _, gone := range []string{`id="fuzzy"`, `id="chips"`, `class="chip`, `name="d"`} {
		if strings.Contains(body, gone) {
			t.Errorf("the page still has %s", gone)
		}
	}
}

func TestAnomalyTileHasNoOverlay(t *testing.T) {
	body := get(t, handler(t), "/?q="+url.QueryEscape("is:anomaly")).Body.String()
	if !strings.Contains(body, `class="tile"`) || strings.Contains(body, "rarity-mark") {
		t.Error("the anomaly tile has an overlay, or there is no tile")
	}
}

func TestCardParamOpensTheCardView(t *testing.T) {
	body := get(t, handler(t), "/?card=troll-brobnar").Body.String()
	for _, want := range []string{`id="zoom"`, `data-card="troll-brobnar"`, `id="acdata"`} {
		if !strings.Contains(body, want) {
			t.Errorf("page has no %q", want)
		}
	}

	if strings.Contains(body, `id="zoom" class="zoom" hidden`) {
		t.Error("the card view is hidden")
	}
}

func TestMissingDatasetShowsABanner(t *testing.T) {
	src := missingSource{}

	empty, err := catalog.NewStatic(&card.Dataset{})
	if err != nil {
		t.Fatal(err)
	}

	src.Static = empty

	body := get(t, New(src, nil).Handler(), "/").Body.String()
	if !strings.Contains(body, "not published yet") {
		t.Error("no banner for a missing dataset")
	}
}

type missingSource struct{ *catalog.Static }

func (missingSource) Missing() bool { return true }

// TestSyntaxPageHasFeedback checks that the syntax page shows the feedback
// button and form when feedback is on, as the search page does.
func TestSyntaxPageHasFeedback(t *testing.T) {
	ds, err := fixture.Dataset()
	if err != nil {
		t.Fatal(err)
	}

	src, err := catalog.NewStatic(ds)
	if err != nil {
		t.Fatal(err)
	}

	on := New(
		src,
		nil,
	).WithFeedback(Feedback("https://discord.example/webhook", nil, nil)).
		Handler()
	for _, target := range []string{"/", "/syntax"} {
		body := get(t, on, target).Body.String()
		if !strings.Contains(body, `data-mk-open="mk-feedback"`) ||
			!strings.Contains(body, `id="mk-feedback"`) {
			t.Errorf("%s has no feedback button or form", target)
		}
	}

	if body := get(
		t,
		handler(t),
		"/syntax",
	).Body.String(); strings.Contains(
		body,
		`data-mk-open="mk-feedback"`,
	) {
		t.Error("/syntax shows the feedback button with feedback off")
	}
}

// TestRobots checks that robots.txt turns away the AI crawlers and keeps the
// other crawlers off the queries, and that each response gets a robots tag.
func TestRobots(t *testing.T) {
	h := handler(t)

	w := get(t, h, "/robots.txt")
	body := w.Body.String()

	if w.Code != http.StatusOK ||
		!strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain") ||
		!strings.Contains(body, "User-agent: ClaudeBot") ||
		!strings.Contains(body, "User-agent: GPTBot") ||
		!strings.Contains(body, "Disallow: /*?") {
		t.Errorf("robots.txt: %d %q", w.Code, body)
	}

	for _, c := range []struct{ target, tag string }{
		{"/", "noai, noimageai"},
		{"/syntax", "noai, noimageai"},
		{"/?q=" + url.QueryEscape("house:brobnar sort:name"), "noindex, nofollow, noai, noimageai"},
		{"/batch?offset=0", "noindex, nofollow, noai, noimageai"},
		{"/api/cards", "noindex, nofollow, noai, noimageai"},
		{"/api/complete", "noindex, nofollow, noai, noimageai"},
	} {
		if got := get(t, h, c.target).Header().Get("X-Robots-Tag"); got != c.tag {
			t.Errorf("%s: X-Robots-Tag = %q, want %q", c.target, got, c.tag)
		}
	}

	const meta = `<meta name="robots" content="noindex, nofollow">`

	if page := get(t, h, "/").Body.String(); strings.Contains(page, meta) {
		t.Error("the empty search page has noindex")
	}

	page := get(t, h, "/?q="+url.QueryEscape("house:brobnar sort:name")).Body.String()
	if !strings.Contains(page, meta) {
		t.Error("a query page has no noindex")
	}

	if !strings.Contains(page, lazylink.Attr+`="`) ||
		strings.Contains(page, `href="/?q=house%3Abrobnar`) {
		t.Error("the facet links have their URL in the HTML")
	}
}

func TestSearchBarShowsOneExample(t *testing.T) {
	body := get(t, handler(t), "/").Body.String()
	if want := `placeholder="Try ` + web.Example(42) + `"`; !strings.Contains(
		body,
		want,
	) {
		t.Errorf("page has no %s", want)
	}
}

func TestEveryExampleIsAQuery(t *testing.T) {
	ds, err := fixture.Dataset()
	if err != nil {
		t.Fatal(err)
	}

	src, err := catalog.NewStatic(ds)
	if err != nil {
		t.Fatal(err)
	}

	for i := range web.ExampleCount() {
		q := web.Example(uint64(i))
		if _, err := src.Engine().Search(q); err != nil {
			t.Errorf("example %q: %v", q, err)
		}
	}

	// The field examples and the links of the search examples page are
	// searches too.
	for _, q := range web.SyntaxQueries() {
		// The server adds a seed to sort:random, as on a link.
		_, err := src.Engine().Search(q)
		if errors.Is(err, search.ErrNoSeed) {
			_, err = src.Engine().Search(search.WithSeed(q, 1))
		}

		if err != nil {
			t.Errorf("syntax page query %q: %v", q, err)
		}
	}
}

// TestSyntaxCoversTheLanguage checks that the search examples page has a
// row for each field, flag and directive of the engine, and knows each
// icon that a row names.
func TestSyntaxCoversTheLanguage(t *testing.T) {
	ds, err := fixture.Dataset()
	if err != nil {
		t.Fatal(err)
	}

	src, err := catalog.NewStatic(ds)
	if err != nil {
		t.Fatal(err)
	}

	directives := map[string]bool{
		search.DirSort: true, search.DirPrint: true, search.DirLimit: true,
	}
	flags := strings.Join(slices.Concat(web.SyntaxRows("flag")...), " ") + " "
	dirs := " " + strings.Join(slices.Concat(web.SyntaxRows("directive")...), " ")

	for _, f := range src.Engine().Completions().Fields {
		switch {
		case f.Name == "is":
			for _, v := range f.Values {
				if !strings.Contains(flags, "is:"+v+" ") {
					t.Errorf("the Flags table has no row for is:%s", v)
				}
			}
		case directives[f.Name]:
			if !strings.Contains(dirs, " "+f.Name+":") {
				t.Errorf("the Directives table has no row for %s:", f.Name)
			}
		case !slices.Contains(web.SyntaxFields(), f.Name):
			t.Errorf("the field table has no row for %s", f.Name)
		}
	}

	// The fixture lacks some flags of the real data, such as copies2.
	for _, v := range search.OfferedFlags() {
		if !strings.Contains(flags, "is:"+v+" ") {
			t.Errorf("the Flags table has no row for is:%s", v)
		}
	}

	if bad := web.SyntaxIcons(); len(bad) > 0 {
		t.Errorf("unknown icons %q", bad)
	}
}

func TestSiteJoinsTheLandingPageApp(t *testing.T) {
	w := get(t, handler(t), "/.well-known/web-app-origin-association")
	if w.Code != http.StatusOK {
		t.Fatalf("association: status %d", w.Code)
	}

	var got map[string]map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}

	want := map[string]map[string]string{"https://keyforge.cards/": {"scope": "/"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("association = %v, want %v", got, want)
	}

	if code := get(t, handler(t), "/manifest.webmanifest").Code; code != http.StatusNotFound {
		t.Errorf("manifest: status %d, want 404", code)
	}

	body := get(t, handler(t), "/").Body.String()
	if strings.Contains(body, `rel="manifest"`) {
		t.Error("page has a manifest link")
	}

	if !strings.Contains(body, "data-mk-install") {
		t.Error("page has no install menu item")
	}
}

func TestSortChipsBuildTheList(t *testing.T) {
	body := get(t, handler(t), "/?q="+url.QueryEscape("sort:power,-rarity")).Body.String()

	for _, want := range []string{
		// Power is in the list: a click turns it around.
		lazylink.Encode(web.SearchURL("sort:-power,-rarity")),
		// Rarity is turned: a click removes it.
		lazylink.Encode(web.SearchURL("sort:power")),
		// Name is not in the list: a click adds it at the end.
		lazylink.Encode(web.SearchURL("sort:power,-rarity,name")),
		`class="mk-facet-place"`,
	} {
		if !strings.Contains(body, strings.ReplaceAll(want, "&", "&amp;")) {
			t.Errorf("page has no %s", want)
		}
	}
}

func TestCompletionsHaveEnhanceAndHouseIcons(t *testing.T) {
	body := get(t, handler(t), "/").Body.String()

	for _, want := range []string{
		kfui.Icon("bonus/capture.svg"), kfui.Icon("house-circle/dis.webp"), kfui.Icon("house/other.svg"),
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page has no %s", want)
		}
	}
}

func TestPagesHaveAJPEGLinkPreview(t *testing.T) {
	h := handler(t)

	// The plain search page has the preview of the card of the day. A search
	// has a collage of its results.
	home := get(t, h, "/").Body.String()
	for _, want := range []string{
		`<meta property="og:image" content="https://example.com/card/`,
		`/og.jpg">`,
		`<meta property="og:image:type" content="image/jpeg">`,
		`<meta property="og:image:width" content="1200">`,
		`<meta name="twitter:card" content="summary_large_image">`,
	} {
		if !strings.Contains(home, want) {
			t.Errorf("home page has no %s", want)
		}
	}

	search := get(t, h, "/?q=troll").Body.String()
	if want := `<meta property="og:image" content="https://example.com/og.jpg?q=troll&amp;seed=42">`; !strings.Contains(
		search,
		want,
	) {
		t.Errorf("search page has no %s", want)
	}

	card := get(t, h, "/card/troll-brobnar").Body.String()
	if want := `<meta property="og:image" content="https://example.com/card/troll-brobnar/og.jpg">`; !strings.Contains(
		card,
		want,
	) {
		t.Errorf("card page has no %s", want)
	}

	if code := get(t, h, "/card/no-such-card/og.jpg").Code; code != http.StatusNotFound {
		t.Errorf("unknown card preview: status %d", code)
	}
}

// TestFrame checks the parts of the mklv-ui page frame that the server
// routes: the 404 page in the shell, the favicon, and the help text.
func TestFrame(t *testing.T) {
	h := handler(t)

	w := get(t, h, "/no-such-page")
	if w.Code != http.StatusNotFound ||
		!bytes.Contains(w.Body.Bytes(), []byte(`<header id="mk-header"`)) ||
		!bytes.Contains(w.Body.Bytes(), []byte("Page not found")) {
		t.Errorf("404 page: %d %.200q", w.Code, w.Body.String())
	}

	if w := get(t, h, "/card/no-such-card"); w.Code != http.StatusNotFound ||
		!bytes.Contains(w.Body.Bytes(), []byte("Page not found")) {
		t.Errorf("unknown card: %d", w.Code)
	}

	w = get(t, h, "/favicon.svg")
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/svg+xml" ||
		!bytes.Contains(w.Body.Bytes(), []byte("<svg")) {
		t.Errorf("favicon: %d %q", w.Code, w.Header().Get("Content-Type"))
	}

	if body := get(
		t,
		h,
		"/syntax/content",
	).Body.String(); !strings.Contains(
		body,
		`<div class="syntax">`,
	) {
		t.Error("the help text has no syntax wrapper")
	}

	page := get(t, h, "/").Body.String()
	for _, want := range []string{
		`<a class="mk-mark" href="https://keyforge.cards"`,
		`<span class="mk-name">Gallery</span>`,
		`id="random" class="mk-icon-btn"`,
		`id="dl-item"`,
		`<link rel="canonical" href="https://gallery.keyforge.cards/">`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page has no %s", want)
		}
	}

	if strings.Contains(page, "<footer") {
		t.Error("the page has a footer")
	}
}

// TestSEO checks the canonical links, the sitemap, robots.txt, the headings,
// the tile links, the image loading, and the structured data.
func TestSEO(t *testing.T) {
	h := handler(t)

	canonical := func(target string) string {
		body := get(t, h, target).Body.String()
		const tag = `<link rel="canonical" href="`

		_, after, ok := strings.Cut(body, tag)
		if !ok {
			return ""
		}

		rest := after

		end, _, _ := strings.Cut(rest, `"`)

		return end
	}

	for target, want := range map[string]string{
		"/":                                "https://gallery.keyforge.cards/",
		"/card/troll-brobnar?utm_source=x": "https://gallery.keyforge.cards/card/troll-brobnar",
		"/?q=h%3Adis+sort%3Aname&at=40&utm_source=x": "https://gallery.keyforge.cards/?q=house%3Adis+sort%3Aname",
		"/house/dis?at=40&utm_source=x":              "https://gallery.keyforge.cards/house/dis",
		"/syntax?utm_source=x":                       "https://gallery.keyforge.cards/syntax",
		"/no-such-page":                              "",
	} {
		if got := canonical(target); got != want {
			t.Errorf("%s: canonical %q, want %q", target, got, want)
		}
	}

	if body := get(t, h, "/card/troll-brobnar").Body.String(); !strings.Contains(
		body,
		`<meta property="og:url" content="https://gallery.keyforge.cards/card/troll-brobnar">`,
	) {
		t.Error("the card page has no og:url")
	}

	w := get(t, h, "/sitemap.xml")
	if w.Code != http.StatusOK ||
		!strings.HasPrefix(w.Header().Get("Content-Type"), "application/xml") {
		t.Fatalf("sitemap: %d %q", w.Code, w.Header().Get("Content-Type"))
	}

	var set struct {
		URLs []struct {
			Loc string `xml:"loc"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal(w.Body.Bytes(), &set); err != nil {
		t.Fatal(err)
	}

	locs := map[string]bool{}
	for _, u := range set.URLs {
		locs[u.Loc] = true
	}

	res, err := testSource(t).Engine().Search("")
	if err != nil {
		t.Fatal(err)
	}

	cards := map[string]bool{}
	for _, it := range res.Items {
		cards[it.Card.ID] = true
		if !locs["https://gallery.keyforge.cards/card/"+url.PathEscape(it.Card.ID)] {
			t.Errorf("the sitemap has no card %s", it.Card.ID)
		}
	}

	browse := 0
	for _, k := range browseKinds {
		for loc := range locs {
			if strings.HasPrefix(loc, "https://gallery.keyforge.cards/"+k+"/") {
				browse++
			}
		}
	}

	if !locs["https://gallery.keyforge.cards/"] || len(locs) != len(cards)+browse+1 {
		t.Errorf("the sitemap has %d URLs, want /, %d browse pages and %d cards",
			len(locs), browse, len(cards))
	}

	if body := get(t, h, "/robots.txt").Body.String(); !strings.Contains(
		body, "Sitemap: https://gallery.keyforge.cards/sitemap.xml",
	) {
		t.Error("robots.txt has no Sitemap line")
	}

	page := get(t, h, "/").Body.String()
	if n := strings.Count(page, "<h1"); n != 1 {
		t.Errorf("the search page has %d h1, want 1", n)
	}

	card := get(t, h, "/card/troll-brobnar").Body.String()
	if n := strings.Count(
		card,
		"<h1",
	); n != 1 ||
		!strings.Contains(card, `<h1 class="mk-card-title"><a `) ||
		!strings.Contains(card, `title="Decks with this card">Troll<svg`) {
		t.Errorf("the card page has %d h1, or the card name is not the h1", n)
	}

	for _, want := range []string{
		`<a class="tile" href="/card/`,
		`loading="eager" fetchpriority="high"`,
		`<script type="application/ld+json">`,
		`"@type":"SearchAction"`,
		`"target":"https://gallery.keyforge.cards/?q={search_term_string}"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the search page has no %s", want)
		}
	}

	if n := strings.Count(page, `fetchpriority="high"`); n != 1 {
		t.Errorf("%d images have a high fetch priority, want 1", n)
	}
}

// testSource returns the fixture source.
func testSource(t *testing.T) *catalog.Static {
	t.Helper()

	ds, err := fixture.Dataset()
	if err != nil {
		t.Fatal(err)
	}

	src, err := catalog.NewStatic(ds)
	if err != nil {
		t.Fatal(err)
	}

	return src
}

// TestPreviewCard checks that a pick gives one card with an image, and that
// the picks do not all give the same card.
func TestPreviewCard(t *testing.T) {
	ds, err := fixture.Dataset()
	if err != nil {
		t.Fatal(err)
	}

	src, err := catalog.NewStatic(ds)
	if err != nil {
		t.Fatal(err)
	}

	e := src.Engine()
	a := previewCard(e, 7)
	if a == nil || previewCard(e, 7) != a {
		t.Fatalf("pick 7 gave %v, not one card", a)
	}

	seen := map[string]bool{}
	for i := range 10 {
		if c := previewCard(e, uint64(i)); c != nil {
			seen[c.ID] = true
		}
	}

	if len(seen) < 2 {
		t.Errorf("10 picks gave %d cards", len(seen))
	}
}

// TestNotFoundKeepsTheBar checks that the 404 page is the search page with
// the notice: the search bar with its example hint and the words of the
// path, the status 404, a noindex and no canonical link.
func TestNotFoundKeepsTheBar(t *testing.T) {
	for path, words := range map[string]string{
		"/no-such-page":        "no such page",
		"/card/no-such-card":   "no such card",
		"/house/no-such-house": "no such house",
	} {
		w := get(t, handler(t), path)
		if w.Code != http.StatusNotFound {
			t.Errorf("%s: status %d", path, w.Code)
		}

		body := w.Body.String()

		for _, want := range []string{
			`<form id="bar" class="mk-query" action="/"`,
			`placeholder="Try ` + web.Example(42) + `"`,
			`<ul id="ac" class="ac" role="listbox"`,
			`<a class="mk-skip" href="#` + web.ResultsID + `">Skip to results</a>`,
			`<p class="mk-not-found-note">Page not found</p>`,
			`<meta name="robots" content="noindex">`,
			`>` + words + `</textarea>`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: no %q", path, want)
			}
		}

		if strings.Contains(body, "canonical") {
			t.Errorf("%s: the 404 page has a canonical link", path)
		}
	}
}

// TestPacketSearch checks the packet field on the page: the cards of the
// packet, the is:packet flag in the side panel, the completions, and the
// field on the syntax page.
func TestPacketSearch(t *testing.T) {
	h := handler(t)
	body := get(t, h, "/?q="+url.QueryEscape("packet:big-brutes")).Body.String()

	for _, want := range []string{
		`>packet:&#34;big brutes&#34;</textarea>`,
		`<p id="count" class="count" role="status" aria-atomic="true" data-count="5"><strong>5`,
		`<span class="mk-facet-label"> Menagerie packet</span>`,
		`&#34;name&#34;:&#34;packet&#34;`,
		`&#34;values&#34;:[&#34;autofrog&#34;,&#34;bigbrutes&#34;]`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("packet page has no %q", want)
		}
	}

	syntax := get(t, h, "/syntax").Body.String()
	if !strings.Contains(syntax, `href="/?q=packet%3Aautofrog"`) ||
		!strings.Contains(syntax, "<code>is:packet</code>") {
		t.Error("the syntax page has no packet field")
	}
}
