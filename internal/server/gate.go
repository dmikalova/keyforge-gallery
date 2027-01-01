package server

import (
	"net/http"
	"strings"

	kfui "github.com/dmikalova/keyforge-ui"
	"github.com/dmikalova/login/client"
	"github.com/dmikalova/mklv-ui/gate"
)

// gateConfig is the gate of the site: a search page and a card page need
// the script cookie. A crawler with thousands of IPs passes every limit for
// each IP. It runs no scripts, so it stops at the gate.
var gateConfig = gate.Config{
	Title:  "KF Cards Gallery",
	Task:   "see the cards",
	Domain: kfui.Domain,
	Pass:   []string{client.CookieName},
	Level:  gateLevel,
}

// gateLevel gives the clients that get r. The card pages must stay in the
// index of a search engine, and it keeps no cookie.
func gateLevel(r *http.Request) gate.Level {
	switch {
	case cardPagePath(r.URL.Path):
		// robots.txt keeps a search engine off a URL with a query.
		if r.URL.RawQuery != "" {
			return gate.Scripts
		}

		return gate.ScriptsOrEngine
	case searchRequest(r):
		return gate.Scripts
	}

	return gate.Open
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
