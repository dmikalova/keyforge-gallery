package server

import (
	_ "embed"
	"net/http"
	"strings"

	"github.com/dmikalova/login/client"
	"github.com/dmikalova/mklv-ui/robots"
)

// gateCookie shows that the browser runs scripts. gate.html sets it. It is
// not a secret and it identifies nobody.
const gateCookie = "kf_gallery_js"

//go:embed gate.html
var gatePage []byte

// previewAgents are parts of the user agents of the link preview bots, in
// lower case. They run no scripts, and a shared link must have a preview.
var previewAgents = []string{
	"discordbot", "slackbot", "twitterbot", "facebookexternalhit", "telegrambot",
	"whatsapp", "linkedinbot", "redditbot", "mastodon", "bluesky", "skypeuripreview",
}

// searchAgents are parts of the user agents of the search engines, in lower
// case. They keep no cookie, and the card pages must stay in their index.
// A crawler that takes one of these names passes: the gate does not check
// the address of the client.
var searchAgents = []string{
	"googlebot", "google-inspectiontool", "bingbot", "applebot", "duckduckbot",
	"yandexbot", "baiduspider", "seznambot", "mojeekbot", "qwantbot", "kagibot",
}

// gate answers a search page or a card page with a small page that sets
// gateCookie and loads the URL again. A crawler with thousands of IPs passes
// every limit for each IP. It runs no scripts, so it stops here.
func gate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !gated(r) {
			next.ServeHTTP(w, r)

			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Robots-Tag", robots.TagNoIndex)
		w.WriteHeader(http.StatusForbidden)

		if r.Method != http.MethodHead {
			_, _ = w.Write(gatePage)
		}
	})
}

// gated reports whether r is a search page or a card page for a client that
// has not shown that it runs scripts.
func gated(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}

	card := cardPagePath(r.URL.Path)
	if !card && !searchRequest(r) {
		return false
	}

	for _, name := range []string{gateCookie, client.CookieName} {
		if c, err := r.Cookie(name); err == nil && c.Value != "" {
			return false
		}
	}

	agent := strings.ToLower(r.UserAgent())
	if hasAny(agent, previewAgents) {
		return false
	}

	// robots.txt keeps a search engine off a URL with a query, so only the
	// card page opens for it.
	return !card || r.URL.RawQuery != "" || !hasAny(agent, searchAgents)
}

// searchRequest reports whether r is the search page with a query or with
// the card view open. The home page costs little and stays open.
func searchRequest(r *http.Request) bool {
	if r.URL.Path != "/" {
		return false
	}

	q := r.URL.Query()

	return q.Get("q") != "" || q.Get("card") != ""
}

// cardPagePath reports whether path is the page of one card. The parts of
// the page, such as its preview image, are not pages.
func cardPagePath(path string) bool {
	id, ok := strings.CutPrefix(strings.TrimSuffix(path, "/"), "/card/")

	return ok && id != "" && !strings.Contains(id, "/")
}

func hasAny(s string, parts []string) bool {
	for _, p := range parts {
		if strings.Contains(s, p) {
			return true
		}
	}

	return false
}
