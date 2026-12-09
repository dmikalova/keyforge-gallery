package server

import (
	"net/http"
	"slices"
	"strings"

	"github.com/dmikalova/keyforge-data/card"
	kfui "github.com/dmikalova/keyforge-ui"
	"github.com/dmikalova/mklv-ui/lang"

	"github.com/dmikalova/keyforge-gallery/internal/locale"
	"github.com/dmikalova/keyforge-gallery/internal/search"
	"github.com/dmikalova/keyforge-gallery/internal/web"
)

// langCookieAge is the lifetime of the language cookie, as the script of
// the Language dialog sets it: 1 year.
const langCookieAge = 365 * 24 * 60 * 60

// language returns the language of a request and its card text. A link
// with the language parameter (an hreflang link) also keeps the language
// in the cookie, so the requests of the page that follow (a batch, the
// card view) get the same language.
func (s *Server) language(w http.ResponseWriter, r *http.Request) (web.Lang, locale.Text) {
	cat := s.src.Locales()
	set := kfui.Language(cat.Languages())
	code := set.Pick(r)

	lang.Vary(w)

	if set.Explicit(r) {
		if c, err := r.Cookie(set.CookieName()); err != nil || c.Value != code {
			ck := &http.Cookie{
				Name:     set.CookieName(),
				Value:    code,
				Path:     "/",
				MaxAge:   langCookieAge,
				SameSite: http.SameSiteLaxMode,
				Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
			}

			host, _, _ := strings.Cut(r.Host, ":")
			if host == set.Domain || strings.HasSuffix(host, "."+set.Domain) {
				ck.Domain = set.Domain
			}

			http.SetCookie(w, ck)
		}
	}

	return web.Lang{Setting: set, Code: code}, cat.Text(code)
}

// peekText returns the card text of a peek. A peek of another site has no
// cookie of the gallery: it is English unless the URL names a language,
// whatever the Accept-Language header says.
func (s *Server) peekText(w http.ResponseWriter, r *http.Request) locale.Text {
	cat := s.src.Locales()
	set := kfui.Language(cat.Languages())

	lang.Vary(w)

	if _, err := r.Cookie(set.CookieName()); err != nil && !set.Explicit(r) {
		return locale.Text{}
	}

	return cat.Text(set.Pick(r))
}

// prefer returns the printing preference of a language: a printing with
// an image in the language. English prefers none.
func prefer(t locale.Text) search.Prefer {
	if t.English() {
		return nil
	}

	return t.HasImage
}

// localPrint returns the shown printing of a card in a language: the
// default printing, or the newest printing in the card's own house with an
// image in the language when the default printing has none.
func localPrint(c *card.Card, shown int, t locale.Text) int {
	if t.English() || shown < 0 || shown >= len(c.Printings) || t.HasImage(c, &c.Printings[shown]) {
		return shown
	}

	for i, p := range slices.Backward(c.Printings) {
		if !p.Anomaly && p.House == "" && t.HasImage(c, &c.Printings[i]) {
			return i
		}
	}

	return shown
}

// imageText returns the language of the card images of a query: the one
// language of its language terms (search.Language), such as Russian for
// lang:ru, or else the language of the page t.
func (s *Server) imageText(q string, t locale.Text) locale.Text {
	tag := search.Language(q)
	if tag == "" {
		return t
	}

	cat := s.src.Locales()
	for _, l := range cat.Languages() {
		if strings.EqualFold(l.Code, tag) {
			return cat.Text(l.Code)
		}
	}

	return locale.Text{}
}

// localizeImages puts the images of the language it in the tiles when it is
// not the language t of the page.
func localizeImages(tiles []web.Tile, it, t locale.Text, find web.Lookup) {
	if it.Tag() != t.Tag() {
		web.LocalizeImages(tiles, it, find)
	}
}
