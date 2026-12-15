package server

import (
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/dmikalova/keyforge-data/card"
	kfui "github.com/dmikalova/keyforge-ui"
	"github.com/dmikalova/mklv-ui/lang"

	"github.com/dmikalova/keyforge-gallery/internal/locale"
	"github.com/dmikalova/keyforge-gallery/internal/search"
	"github.com/dmikalova/keyforge-gallery/internal/web"
)

// language returns the language of a request and its card text. A link
// with the language parameter shows the page in that language, but only
// the Language dialog changes the language of the site: its script sets
// the cookie. The page keeps the parameter in the URLs of its next
// batches (keepLang).
func (s *Server) language(w http.ResponseWriter, r *http.Request) (web.Lang, locale.Text) {
	cat := s.src.Locales()
	set := kfui.Language(cat.Languages())
	code := set.Pick(r)

	lang.Vary(w)

	return web.Lang{Setting: set, Code: code}, cat.Text(code)
}

// keepLang adds the language parameter of the request to a URL of the
// page, such as the next batch, so that the batch has the language of the
// page.
func (s *Server) keepLang(r *http.Request, u string) string {
	set := kfui.Language(s.src.Locales().Languages())
	if u == "" || !set.Explicit(r) {
		return u
	}

	return u + "&" + set.ParamName() + "=" + url.QueryEscape(set.Pick(r))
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
