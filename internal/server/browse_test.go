package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/dmikalova/mklv-ui/httpx"
	"github.com/dmikalova/mklv-ui/robots"

	"github.com/dmikalova/keyforge-gallery/internal/search"
)

// TestBrowsePages checks that each browse page has the results of its
// term, its own title, one h1, a canonical link to itself, and no noindex.
func TestBrowsePages(t *testing.T) {
	h := handler(t)

	for _, tc := range []struct {
		path, query, title, intro string
	}{
		{"/house/dis", "house:dis", "Dis cards", " in "},
		{"/house/staralliance", "house:staralliance", "Star Alliance cards", " in "},
		{"/set/grimreminders", "set:grimreminders", "Grim Reminders cards", " house"},
		{"/type/creature", "type:creature", "Creature cards", " houses and "},
		{"/rarity/rare", "rarity:rare", "Rare cards", " houses and "},
	} {
		w := get(t, h, tc.path)
		if w.Code != http.StatusOK {
			t.Errorf("%s: status %d", tc.path, w.Code)

			continue
		}

		body := w.Body.String()
		canon := "https://gallery.keyforge.cards" + tc.path

		for _, want := range []string{
			"<title>" + tc.title + " · KeyForge card gallery</title>",
			"<h1>" + tc.title + "</h1>",
			`<link rel="canonical" href="` + canon + `">`,
			`<meta property="og:url" content="` + canon + `">`,
			`<meta name="description" content="Browse all `,
			`>` + tc.query + `</textarea>`,
			tc.intro,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: no %q", tc.path, want)
			}
		}

		if n := strings.Count(body, "<h1"); n != 1 {
			t.Errorf("%s: %d h1, want 1", tc.path, n)
		}

		if strings.Contains(body, "noindex") {
			t.Errorf("%s: the page has noindex", tc.path)
		}

		if got := w.Header().Get("X-Robots-Tag"); got != robots.TagPage {
			t.Errorf("%s: X-Robots-Tag %q", tc.path, got)
		}

		// The page shows the same results as the search, with links to the
		// card pages. The search page of the query redirects to the browse
		// page, so the export gives the results of the search.
		var res exportResult
		if err := json.Unmarshal(
			get(t, h, "/api/cards?q="+url.QueryEscape(tc.query)).Body.Bytes(), &res,
		); err != nil {
			t.Fatal(err)
		}

		var want []string
		for _, c := range res.Cards {
			want = append(want, "/card/"+url.PathEscape(c.ID))
		}

		if got := tiles(body); len(got) == 0 || !slices.Equal(got, want) {
			t.Errorf("%s: tiles %v, want %v", tc.path, got, want)
		}
	}
}

var tileRE = regexp.MustCompile(`<a class="tile" href="(/card/[^"]+)"`)

// tiles returns the card links of the tiles of a page.
func tiles(body string) []string {
	var out []string
	for _, m := range tileRE.FindAllStringSubmatch(body, -1) {
		out = append(out, m[1])
	}

	return out
}

// TestBrowseRedirects checks that another spelling of a slug redirects to
// the canonical path, and that an unknown slug is a 404 page without a
// canonical link.
func TestBrowseRedirects(t *testing.T) {
	h := handler(t)

	for from, to := range map[string]string{
		"/house/Dis":              "/house/dis",
		"/house/DIS":              "/house/dis",
		"/house/star-alliance":    "/house/staralliance",
		"/house/Star%20Alliance":  "/house/staralliance",
		"/set/gr":                 "/set/grimreminders",
		"/set/GR":                 "/set/grimreminders",
		"/set/grim-reminders":     "/set/grimreminders",
		"/set/as":                 "/set/aemberskies",
		"/set/%C3%86mber%20Skies": "/set/aemberskies",
		"/type/Creature":          "/type/creature",
		"/rarity/RARE":            "/rarity/rare",
		// A trailing slash goes to the path without it (httpx.TrimSlash).
		"/house/":     "/house",
		"/house/dis/": "/house/dis",
	} {
		w := get(t, h, from)
		if w.Code != http.StatusMovedPermanently || w.Header().Get("Location") != to {
			t.Errorf("%s: %d %q, want 301 %q", from, w.Code, w.Header().Get("Location"), to)
		}
	}

	for _, path := range []string{
		"/house/nosuch", "/set/nosuch", "/type/nosuch", "/rarity/nosuch", "/house/none",
		"/house",
	} {
		w := get(t, h, path)
		if w.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", path, w.Code)
		}

		if bytes.Contains(w.Body.Bytes(), []byte(`rel="canonical"`)) {
			t.Errorf("%s: the 404 page has a canonical link", path)
		}
	}
}

// TestBrowseLinks checks the sitemap entries of the browse pages, the
// links to them from the values of a card page, and that robots.txt
// allows them.
func TestBrowseLinks(t *testing.T) {
	h := handler(t)

	sm := get(t, h, "/sitemap.xml").Body.String()
	for _, path := range []string{
		"/house/dis", "/house/staralliance", "/set/grimreminders", "/set/aemberskies",
		"/type/creature", "/rarity/rare",
	} {
		if !strings.Contains(sm, "<loc>https://gallery.keyforge.cards"+path+"</loc>") {
			t.Errorf("the sitemap has no %s", path)
		}

		if w := get(t, h, path); w.Code != http.StatusOK {
			t.Errorf("%s: status %d", path, w.Code)
		}
	}

	// The house, type, rarity, and set values of the card view are links to
	// their browse pages. A click still toggles the term, and the card view
	// has no separate Browse line.
	card := get(t, h, "/card/troll-brobnar").Body.String()
	for _, want := range []string{
		`<a href="/house/brobnar" role="button" class="cv-filter" data-term="house:brobnar"`,
		`<a href="/type/creature" role="button" class="cv-filter" data-term="type:creature"`,
		`<a href="/rarity/common" role="button" class="cv-filter"`,
		`<a href="/set/callofthearchons" role="button" class="set-filter"`,
		`data-on:click__prevent="@get(window.kfsearch.filterURL(el, evt))"`,
	} {
		if !strings.Contains(card, want) {
			t.Errorf("the card page has no %s", want)
		}
	}

	if strings.Contains(card, `class="browse"`) || strings.Contains(card, ">Browse<") {
		t.Error("the card page has a Browse line")
	}

	// A value without a browse page stays a button: a trait.
	if !strings.Contains(card, `<button type="button" class="cv-filter" data-term="trait:`) {
		t.Error("a trait is not a button")
	}

	rb := get(t, h, "/robots.txt").Body.String()
	for _, k := range browseKinds {
		if strings.Contains(rb, "Disallow: /"+k) {
			t.Errorf("robots.txt blocks /%s/", k)
		}
	}

	// A free query stays noindex.
	if body := get(
		t,
		h,
		"/?q=house%3Adis+sort%3Aname",
	).Body.String(); !strings.Contains(
		body,
		"noindex",
	) {
		t.Error("a query page has no noindex")
	}
}

func TestSlugOf(t *testing.T) {
	for in, want := range map[string]string{
		"Star Alliance":  "staralliance",
		"Æmber Skies":    "aemberskies",
		"Token Creature": "tokencreature",
		"VM23":           "vm23",
		"dis/../x":       "disx",
	} {
		if got := slugOf(in); got != want {
			t.Errorf("slugOf(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestSkippedValuesHaveNoPage checks that the reference type and the
// anomaly and token creature rarities get no browse page, no alias, and
// no sitemap entry.
func TestSkippedValuesHaveNoPage(t *testing.T) {
	e := testSource(t).Engine()
	idx := newBrowseIndex(e)

	for _, c := range []struct {
		kind string
		n    search.Count
	}{
		{kindType, search.Count{Value: "reference", Label: "Reference", N: 1, Term: "t:reference"}},
		{kindRarity, search.Count{Value: "Anomaly", Label: "Anomaly", N: 1, Term: "r:Anomaly"}},
		{kindRarity, search.Count{
			Value: "Token Creature", Label: "Token Creature", N: 1, Term: `r:"Token Creature"`,
		}},
	} {
		before := len(idx.pages)
		idx.add(e, c.kind, c.n.Value, c.n)

		if len(idx.pages) != before || idx.find(c.kind, c.n.Value) != nil {
			t.Errorf("%s %s has a browse page", c.kind, c.n.Value)
		}
	}

	h := handler(t)
	sm := get(t, h, "/sitemap.xml").Body.String()

	for _, path := range []string{"/type/reference", "/rarity/anomaly", "/rarity/tokencreature"} {
		if w := get(t, h, path); w.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", path, w.Code)
		}

		if strings.Contains(sm, path+"<") {
			t.Errorf("the sitemap has %s", path)
		}
	}
}

// TestSearchRedirectsToBrowsePage checks that a search whose query is the
// query of a browse page redirects to it, with at= and card= only.
func TestSearchRedirectsToBrowsePage(t *testing.T) {
	h := handler(t)

	for from, to := range map[string]string{
		"/?q=house%3Adis":                    "/house/dis",
		"/?q=h%3Adis":                        "/house/dis",
		"/?q=House%3ADIS":                    "/house/dis",
		"/?q=++h%3Adis++":                    "/house/dis",
		"/?q=s%3AGR":                         "/set/grimreminders",
		"/?q=set%3Agrimreminders":            "/set/grimreminders",
		"/?q=t%3Acreature&utm_source=x":      "/type/creature",
		"/?q=r%3Arare&at=40&utm_source=x":    "/rarity/rare?at=40",
		"/?q=h%3Adis&card=charette-dis&p=0":  "/house/dis?card=charette-dis",
		"/?q=h%3Adis&at=2&card=charette-dis": "/house/dis?at=2&card=charette-dis",
	} {
		w := get(t, h, from)
		if w.Code != http.StatusMovedPermanently || w.Header().Get("Location") != to {
			t.Errorf("%s: %d %q, want 301 %q", from, w.Code, w.Header().Get("Location"), to)
		}
	}

	for _, target := range []string{
		"/", "/?q=" + url.QueryEscape("h:dis t:creature"), "/?q=" + url.QueryEscape("-h:dis"),
		"/?q=" + url.QueryEscape("h:dis sort:name"), "/?q=" + url.QueryEscape("h:dis or h:mars"),
	} {
		if w := get(t, h, target); w.Code != http.StatusOK {
			t.Errorf("%s: status %d, want 200", target, w.Code)
		}
	}

	// The live search puts the browse page URL and title in the address bar.
	body := liveGet(t, "/results?op=commit", "h:dis")
	if !strings.Contains(body, `"url":"/house/dis"`) ||
		!strings.Contains(body, `"title":"Dis cards · KeyForge card gallery"`) {
		t.Errorf("the live search has no browse page URL:\n%s", body)
	}
}

// TestSecurityHeaders checks that a page has the shared security headers,
// with HSTS, and the robots tag of the site.
func TestSecurityHeaders(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("X-Forwarded-Proto", "https")
	w := httptest.NewRecorder()
	handler(t).ServeHTTP(w, r)
	for name, want := range map[string]string{
		"Strict-Transport-Security": httpx.HSTS,
		"X-Content-Type-Options":    httpx.NoSniff,
		"X-Frame-Options":           httpx.Frame,
		"Referrer-Policy":           httpx.Referrer,
		"Cache-Control":             htmlCache,
	} {
		if got := w.Header().Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if w.Header().Get("X-Robots-Tag") == "" {
		t.Error("no X-Robots-Tag")
	}
}
