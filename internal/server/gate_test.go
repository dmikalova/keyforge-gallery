package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dmikalova/login/client"
	"github.com/dmikalova/mklv-ui/gate"
)

const (
	chromeAgent  = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/150.0.0.0 Safari/537.36"
	discordAgent = "Mozilla/5.0 (compatible; Discordbot/2.0; +https://discordapp.com)"
	googleAgent  = "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"
	keenAgent    = "Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; KeenableBot/1.0; +https://keenable.ai)"
)

// gateRequest sends a request as a client that has no script cookie, unless
// cookie names one.
func gateRequest(h http.Handler, method, target, agent, cookie string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, nil)
	r.Header.Set("User-Agent", agent)

	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: cookie, Value: "1"})
	}

	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	return w
}

// TestGate checks that the search page and the card page need the script
// cookie, and that all other requests pass.
func TestGate(t *testing.T) {
	h := handler(t)

	const (
		search = "/?q=house%3Abrobnar+sort%3Aname"
		card   = "/card/troll-brobnar"
	)

	for _, c := range []struct {
		name, target, agent, cookie string
		gated                       bool
	}{
		{"search", search, chromeAgent, "", true},
		{"no agent", search, "", "", true},
		{"card view", "/?card=troll-brobnar", chromeAgent, "", true},
		{"card page", card, chromeAgent, "", true},
		{"card page with a query", card + "?lang=de", chromeAgent, "", true},
		{"card title", "/card/Troll", chromeAgent, "", true},
		{"declared crawler", card, keenAgent, "", true},
		// robots.txt keeps a search engine off a URL with a query.
		{"search engine on a search", search, googleAgent, "", true},
		{"script cookie", search, chromeAgent, gate.Cookie, false},
		{"script cookie on a card", card, chromeAgent, gate.Cookie, false},
		{"session cookie", search, chromeAgent, client.CookieName, false},
		{"session cookie on a card", card, chromeAgent, client.CookieName, false},
		{"home", "/", chromeAgent, "", false},
		{"empty query", "/?q=", chromeAgent, "", false},
		{"language", "/?lang=de", chromeAgent, "", false},
		{"browse page", "/house/brobnar", chromeAgent, "", false},
		{"card image", card + "/og.jpg", chromeAgent, "", false},
		{"card fragment", "/card?id=troll-brobnar", chromeAgent, "", false},
		{"peek", "/peek/troll-brobnar", chromeAgent, "", false},
		{"api", "/api/cards?q=house%3Abrobnar", "", "", false},
		{"batch", "/batch?q=house%3Abrobnar&offset=3", chromeAgent, "", false},
		{"syntax", "/syntax", chromeAgent, "", false},
		{"robots", "/robots.txt", chromeAgent, "", false},
		{"sitemap", "/sitemap.xml", googleAgent, "", false},
	} {
		w := gateRequest(h, http.MethodGet, c.target, c.agent, c.cookie)
		if got := w.Code == http.StatusForbidden; got != c.gated {
			t.Errorf("%s: status %d, gated %t, want %t", c.name, w.Code, got, c.gated)
		}

		if c.gated && (w.Header().Get("Cache-Control") != "no-store" ||
			!bytes.Contains(w.Body.Bytes(), []byte(gate.Cookie+"=1"))) {
			t.Errorf("%s: a cache can keep the page, or it sets no cookie", c.name)
		}
	}
}

// TestGateBots checks the clients that run no scripts and still pass: a link
// preview bot gets the preview tags of each page, and a search engine gets
// the card page for its index.
func TestGateBots(t *testing.T) {
	h := handler(t)

	for _, target := range []string{"/?q=troll", "/?card=troll-brobnar", "/card/troll-brobnar"} {
		w := gateRequest(h, http.MethodGet, target, discordAgent, "")
		if w.Code != http.StatusOK {
			t.Errorf("Discord on %s: status %d", target, w.Code)
		}

		for _, want := range []string{`property="og:title"`, `property="og:image"`} {
			if !bytes.Contains(w.Body.Bytes(), []byte(want)) {
				t.Errorf("Discord on %s: no %s", target, want)
			}
		}
	}

	for _, agent := range []string{
		googleAgent,
		"Mozilla/5.0 (compatible; bingbot/2.0; +http://www.bing.com/bingbot.htm)",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_5) AppleWebKit/605.1.15 (KHTML, like Gecko) " +
			"Version/17.4 Safari/605.1.15 (Applebot/0.1; +http://www.apple.com/go/applebot)",
		"DuckDuckBot/1.1; (+http://duckduckgo.com/duckduckbot.html)",
	} {
		w := gateRequest(h, http.MethodGet, "/card/troll-brobnar", agent, "")
		if w.Code != http.StatusOK || !bytes.Contains(w.Body.Bytes(), []byte("Troll")) {
			t.Errorf("%s on the card page: status %d", agent, w.Code)
		}
	}
}

// TestGateHead checks that a gated HEAD request gets the status and no page.
func TestGateHead(t *testing.T) {
	w := gateRequest(handler(t), http.MethodHead, "/card/troll-brobnar", chromeAgent, "")
	if w.Code != http.StatusForbidden || w.Body.Len() != 0 {
		t.Errorf("status %d with %d bytes, want 403 with none", w.Code, w.Body.Len())
	}
}

// TestGatePage checks that the gate page is small, is not for an index, and
// loads the URL again only when the cookie is set.
func TestGatePage(t *testing.T) {
	w := gateRequest(handler(t), http.MethodGet, "/card/troll-brobnar", chromeAgent, "")
	body := w.Body.String()

	for _, want := range []string{"noindex", "location.reload()", "<noscript>", "max-age=31536000"} {
		if !strings.Contains(body, want) {
			t.Errorf("gate page has no %q", want)
		}
	}

	if len(body) > 1024 {
		t.Errorf("gate page is %d bytes, want at most 1024", len(body))
	}

	if enc := w.Header().Get("Content-Encoding"); enc != "" {
		t.Errorf("Content-Encoding %q: the gate must answer before the compression", enc)
	}
}
