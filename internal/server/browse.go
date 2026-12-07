package server

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/dmikalova/mklv-ui/layout"

	"github.com/dmikalova/keyforge-gallery/internal/search"
	"github.com/dmikalova/keyforge-gallery/internal/web"
)

// The kinds of browse pages. Each kind is the first part of the path:
// /house/dis, /set/grimreminders, /type/creature, /rarity/rare.
const (
	kindHouse  = "house"
	kindSet    = "set"
	kindType   = "type"
	kindRarity = "rarity"
)

// browseKinds are the kinds in the order of the sitemap.
var browseKinds = []string{kindHouse, kindSet, kindType, kindRarity}

// skipped are the values that get no browse page, by kind: the reference
// cards, and the rarities that are not a printed rarity of a deck card. A
// path with one of them gets the 404 page.
var skipped = map[string][]string{
	kindType:   {"reference"},
	kindRarity: {"anomaly", "tokencreature"},
}

// browsePage is one browse page: the results of one facet term.
type browsePage struct {
	kind string
	// slug is the canonical slug: lowercase letters and digits only. A
	// house, a type, and a rarity use the dataset value (staralliance,
	// tokencreature). A set uses the set slug (grimreminders).
	slug string
	// term is the query of the page, in canonical form (house:dis).
	term string
	// label is the value for people: "Dis", "Grim Reminders".
	label string
}

// path returns the canonical path of the page.
func (p *browsePage) path() string { return "/" + p.kind + "/" + p.slug }

// heading returns the h1 of the page: "Dis cards".
func (p *browsePage) heading() string { return p.label + " cards" }

// browseIndex holds the browse pages of one dataset.
type browseIndex struct {
	pages []*browsePage
	// bySlug finds a page by kind and by each spelling of its value in
	// slug form: the canonical slug, the label, and for a set the code.
	bySlug map[string]map[string]*browsePage
	// byTerm finds a page by its query in canonical form.
	byTerm map[string]*browsePage
}

// browseCache keeps the browse index of the current dataset. The source
// can swap the dataset at any time, so the cache keys on the engine.
type browseCache struct {
	mu  sync.Mutex
	e   *search.Engine
	idx *browseIndex
}

// browse returns the browse index of the current dataset. It builds the
// index one time for each dataset, from the facets of all cards.
func (s *Server) browse() *browseIndex {
	e := s.src.Engine()

	s.browseCache.mu.Lock()
	defer s.browseCache.mu.Unlock()

	if s.browseCache.e != e || s.browseCache.idx == nil {
		s.browseCache.e = e
		s.browseCache.idx = newBrowseIndex(e)
	}

	return s.browseCache.idx
}

// newBrowseIndex makes the browse pages of every house, set, type, and
// rarity that a card has. The cards without a house get no page.
func newBrowseIndex(e *search.Engine) *browseIndex {
	idx := &browseIndex{
		bySlug: map[string]map[string]*browsePage{},
		byTerm: map[string]*browsePage{},
	}
	for _, k := range browseKinds {
		idx.bySlug[k] = map[string]*browsePage{}
	}

	res, err := e.Search("")
	if err != nil {
		return idx
	}

	for _, c := range res.Facets.Houses {
		if c.Value != search.HouseNone {
			idx.add(e, kindHouse, c.Value, c)
		}
	}

	// The key of a set count is the set slug, and the value is the code.
	for _, c := range res.Facets.Sets {
		if c.Key != "" {
			idx.add(e, kindSet, c.Key, c, c.Value)
		}
	}

	for _, c := range res.Facets.Types {
		idx.add(e, kindType, c.Value, c)
	}

	for _, c := range res.Facets.Rarities {
		idx.add(e, kindRarity, c.Value, c)
	}

	return idx
}

// add adds the page of a facet value. The label and the aliases are more
// spellings that redirect to it.
func (idx *browseIndex) add(
	e *search.Engine,
	kind, value string,
	c search.Count,
	aliases ...string,
) {
	p := &browsePage{kind: kind, slug: slugOf(value), term: canonical(e, c.Term), label: c.Label}
	if p.slug == "" || c.N == 0 || idx.bySlug[kind][p.slug] != nil ||
		slices.Contains(skipped[kind], p.slug) {
		return
	}

	idx.pages = append(idx.pages, p)
	idx.bySlug[kind][p.slug] = p
	idx.byTerm[p.term] = p

	// The query of the page in another spelling of the value is the same
	// page too: set:gr, set:grimreminders, and set:"Grim Reminders".
	for _, a := range append([]string{value, c.Label}, aliases...) {
		if s := slugOf(a); s != "" && idx.bySlug[kind][s] == nil {
			idx.bySlug[kind][s] = p
		}

		t := canonical(e, c.Field+`:"`+strings.ReplaceAll(a, `"`, "")+`"`)
		if t != "" && idx.byTerm[t] == nil {
			idx.byTerm[t] = p
		}
	}
}

// find returns the page of a kind and a slug in any spelling, or nil.
func (idx *browseIndex) find(kind, slug string) *browsePage {
	return idx.bySlug[kind][slugOf(slug)]
}

// slugOf returns the slug form of a value: lowercase ASCII letters and
// digits only. "Star Alliance" is "staralliance", and "Æmber Skies" is
// "aemberskies".
func slugOf(v string) string {
	var b strings.Builder

	for _, r := range strings.ToLower(v) {
		switch {
		case r == 'æ':
			b.WriteString("ae")
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			b.WriteRune(r)
		}
	}

	return b.String()
}

// browseHandler serves the browse pages of a kind (GET /house/{slug}). A
// slug in another spelling (/house/Dis, /set/gr) redirects to the
// canonical path with 301. An unknown slug gets the 404 page.
func (s *Server) browseHandler(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")

		p := s.browse().find(kind, slug)
		if p == nil {
			layout.NotFoundHandler(web.WithFeedback(s.feedback.Enabled())).ServeHTTP(w, r)

			return
		}

		if p.slug != slug {
			to := p.path()
			if l := r.URL.Query().Get("lang"); l != "" {
				to += "?lang=" + url.QueryEscape(l)
			}

			http.Redirect(w, r, to, http.StatusMovedPermanently)

			return
		}

		// A card opened from the page (card=ID) shows as on the search
		// page: the card page is the canonical page then.
		if c := s.src.Engine().Card(r.URL.Query().Get("card")); c != nil {
			s.queryPage(w, r, p.term, c, nil)

			return
		}

		s.queryPage(w, r, p.term, nil, p)
	}
}

// browsePath returns the path of the browse page whose query is q in
// canonical form, or "".
func (s *Server) browsePath(q string) string {
	if q == "" {
		return ""
	}

	if p := s.browse().byTerm[canonical(s.src.Engine(), q)]; p != nil {
		return p.path()
	}

	return ""
}

// browseRedirect returns the browse page URL of a search page whose query
// is the query of a browse page (/?q=h:dis is /house/dis), or "". It keeps
// at=, card= and lang=, because the browse page shows them the same way:
// the place in the results, the open card view and the language. It drops
// the other parameters.
func (s *Server) browseRedirect(r *http.Request) string {
	path := s.browsePath(queryOf(r))
	if path == "" {
		return ""
	}

	keep := url.Values{}

	for _, k := range []string{"at", "card", "lang"} {
		if v := r.URL.Query().Get(k); v != "" {
			keep.Set(k, v)
		}
	}

	if len(keep) > 0 {
		return path + "?" + keep.Encode()
	}

	return path
}

// landing returns the heading part of a browse page from its results: the
// houses and the sets of the cards, in the facet order.
func landing(p *browsePage, res *search.Result) *web.Landing {
	var houses, setList []string

	for _, c := range res.Facets.Houses {
		if c.N > 0 && c.Value != search.HouseNone {
			houses = append(houses, c.Label)
		}
	}

	for _, c := range res.Facets.Sets {
		if c.N > 0 {
			setList = append(setList, c.Label)
		}
	}

	return web.NewLanding(web.LandingInfo{
		Kind: p.kind, Label: p.label, Path: p.path(), Heading: p.heading(),
		Count: len(res.Items), Houses: houses, Sets: setList,
	})
}

// browseURLs returns the absolute URLs of the browse pages for the
// sitemap.
func (s *Server) browseURLs() []string {
	idx := s.browse()
	out := make([]string, len(idx.pages))

	for i, p := range idx.pages {
		out[i] = web.Origin + p.path()
	}

	return out
}

// linkBrowsePages makes the house, type, rarity, and set values of a card
// view links to their browse pages. A value without a page (Other, the
// reference type) stays a button.
func (s *Server) linkBrowsePages(cv *web.CardView) {
	idx, e := s.browse(), s.src.Engine()
	href := func(f *web.Field) {
		if p := idx.byTerm[canonical(e, f.Term)]; f.Term != "" && p != nil {
			f.Href = p.path()
		}
	}

	href(&cv.House)
	href(&cv.Type)

	for i := range cv.Rarities {
		href(&cv.Rarities[i])
	}

	for i := range cv.Prints {
		href(&cv.Prints[i].Set)
	}
}
