package server

import (
	"errors"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/dmikalova/keyforge-data/card"

	"github.com/dmikalova/keyforge-gallery/internal/catalog"
	"github.com/dmikalova/keyforge-gallery/internal/locale"
	"github.com/dmikalova/keyforge-gallery/internal/og"
	"github.com/dmikalova/keyforge-gallery/internal/search"
	"github.com/dmikalova/keyforge-gallery/internal/web"
)

// collageCards is the number of cards in the collage of a link preview.
const collageCards = 5

// cachePreview lets the browsers and the chat apps keep a preview image: the
// same URL always gives the same image.
const cachePreview = "public, max-age=86400"

// siteURL returns the scheme and the host of the site for absolute links in
// the link preview tags.
func siteURL(r *http.Request) string {
	scheme := "https"
	if r.TLS == nil &&
		(strings.HasPrefix(r.Host, "localhost") || strings.HasPrefix(r.Host, "127.")) {
		scheme = "http"
	}

	return scheme + "://" + r.Host
}

// collageParams returns the query of a collage URL: a new seed for each
// page, so each share of the page gets its own collage, and the query of
// the page, so the collage shows its results.
func collageParams(q string, seed uint64) string {
	v := url.Values{"seed": {strconv.FormatUint(seed%1_000_000, 10)}}
	if q != "" {
		v.Set("q", q)
	}

	return v.Encode()
}

// collage serves the link preview of the search page (GET /og.jpg): cards
// of the query's results, or of all cards, picked by the seed.
func (s *Server) collage(w http.ResponseWriter, r *http.Request) {
	if s.og == nil {
		http.NotFound(w, r)

		return
	}

	seed, _ := strconv.ParseUint(r.URL.Query().Get("seed"), 10, 64)
	q := queryOf(r)
	e := s.src.Engine()

	res, err := e.Search(q)
	if err != nil || len(res.Items) == 0 {
		res, err = e.Search("")
	}

	if err != nil {
		http.Error(w, "no cards", http.StatusInternalServerError)

		return
	}

	urls := pickImages(res.Items, seed, collageCards)
	key := e.Version() + " " + strconv.FormatUint(seed, 10) + " " + canonical(e, q)

	subtitle := ""
	if c := canonical(e, q); c != "" {
		subtitle = "Search: " + c
	}

	b, err := s.og.Collage(r.Context(), key, subtitle, urls)
	if err != nil {
		s.log.Warn("draw a collage", "error", err)
		http.Error(w, "no image", http.StatusInternalServerError)

		return
	}

	writeJPEG(w, b)
}

// gridCards is the most cards in a grid (GET /grid.jpg): 4 rows of 4.
const gridCards = 16

// grid serves the card images of the first results of a query in rows
// (GET /grid.jpg?q=), for the /card command of the KF Cards Discord bot.
// The cards are in the order of the search page.
func (s *Server) grid(w http.ResponseWriter, r *http.Request) {
	if s.og == nil {
		http.NotFound(w, r)

		return
	}

	q := queryOf(r)
	e := s.src.Engine()

	res, err := e.Search(q)
	if errors.Is(err, search.ErrNoSeed) {
		res, err = e.Search(search.WithSeed(q, s.seed()))
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)

		return
	}

	var urls []string

	for _, it := range res.Items {
		if u := catalog.ImageURL(it.Printing.Image); u != "" {
			urls = append(urls, u)
		}

		if len(urls) == gridCards {
			break
		}
	}

	if len(urls) == 0 {
		http.NotFound(w, r)

		return
	}

	b, err := s.og.Grid(r.Context(), e.Version()+" "+canonical(e, q), urls)
	if err != nil {
		s.log.Warn("draw a grid", "error", err)
		http.Error(w, "no image", http.StatusInternalServerError)

		return
	}

	writeJPEG(w, b)
}

// pickImages returns the image URLs of n results picked by the seed, in a
// stable order. Results without an image are skipped.
func pickImages(items []search.Item, seed uint64, n int) []string {
	r := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))

	var out []string

	for _, i := range r.Perm(len(items)) {
		if u := catalog.ImageURL(items[i].Printing.Image); u != "" {
			out = append(out, u)
		}

		if len(out) == n {
			break
		}
	}

	return out
}

// cardImage serves the link preview of a card page (GET /card/{id}/og.jpg):
// the card image with its name, its house and type, and its text.
func (s *Server) cardImage(w http.ResponseWriter, r *http.Request) {
	e := s.src.Engine()

	c := e.Card(r.PathValue("id"))
	if c == nil || s.og == nil {
		http.NotFound(w, r)

		return
	}

	cv := s.markedCard(c, defaultPrint(c), "", locale.Text{})
	meta := web.CardMeta(cv, c)
	_, body, _ := strings.Cut(meta.Description, "\n")

	t := og.CardText{
		Title:  c.Title,
		Head:   joinValues([]web.Field{cv.House, cv.Type}),
		Traits: joinValues(cv.Traits),
		Body:   body,
		Rarity: joinValues(cv.Rarities),
		Sets:   setLabels(cv.Rows()),
	}

	// A mask icon (Other, Reference) is a one-color SVG that the renderer
	// cannot draw. Those cards show the head without an icon.
	if i := cv.House.Icon; !i.Mask {
		t.HouseIcon = i.URL
	}

	if c.Power != nil {
		t.Power = c.Power.String()
	}

	if c.Armor > 0 {
		t.Armor = strconv.Itoa(c.Armor)
	}

	b, err := s.og.Card(r.Context(), e.Version()+" "+c.ID, web.Thumb(c), t)
	if err != nil {
		s.log.Warn("draw a card preview", "error", err)
		http.Error(w, "no image", http.StatusInternalServerError)

		return
	}

	writeJPEG(w, b)
}

// joinValues returns the values of fs as one line: "Human · Thief".
func joinValues(fs []web.Field) string {
	vs := make([]string, 0, len(fs))
	for _, f := range fs {
		vs = append(vs, f.Value)
	}

	return strings.Join(vs, " · ")
}

// setLabels returns the sets and numbers of the set rows as one line:
// "CotA #123 · WoE #193".
func setLabels(rows []web.SetRow) string {
	ls := make([]string, 0, len(rows))
	for i := range rows {
		ls = append(ls, rows[i].Main.Label)
	}

	return strings.Join(ls, " · ")
}

func writeJPEG(w http.ResponseWriter, b []byte) {
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", cachePreview)
	w.Header().Set("Content-Length", strconv.Itoa(len(b)))
	_, _ = w.Write(b)
}

// previewCard returns a Master Vault card with an image, picked by pick.
func previewCard(e *search.Engine, pick uint64) *card.Card {
	res, err := e.Search("is:" + search.FlagMV)
	if err != nil || len(res.Items) == 0 {
		return nil
	}

	start := int(pick % uint64(len(res.Items)))

	for i := range res.Items {
		it := res.Items[(start+i)%len(res.Items)]
		if catalog.ImageURL(it.Printing.Image) != "" {
			return it.Card
		}
	}

	return nil
}
