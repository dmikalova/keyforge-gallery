// Package server holds the HTTP routes of the card gallery.
package server

import (
	"encoding/json"
	"errors"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/dmikalova/keyforge-data/card"
	"github.com/dmikalova/keyforge-data/query"
	"github.com/dmikalova/keyforge-data/rulingsfeed"
	kfui "github.com/dmikalova/keyforge-ui"
	kfpreview "github.com/dmikalova/keyforge-ui/preview"
	"github.com/dmikalova/mklv-ui/feedback"
	"github.com/dmikalova/mklv-ui/gate"
	"github.com/dmikalova/mklv-ui/httpx"
	"github.com/dmikalova/mklv-ui/layout"
	"github.com/dmikalova/mklv-ui/peek"
	"github.com/dmikalova/mklv-ui/robots"
	"github.com/dmikalova/mklv-ui/sitemap"
	"github.com/dmikalova/project-standards/web/compress"
	"github.com/starfederation/datastar-go/datastar"

	"github.com/dmikalova/keyforge-gallery/internal/catalog"
	"github.com/dmikalova/keyforge-gallery/internal/locale"
	"github.com/dmikalova/keyforge-gallery/internal/og"
	"github.com/dmikalova/keyforge-gallery/internal/search"
	"github.com/dmikalova/keyforge-gallery/internal/web"
)

// maxQuery is the longest query that the server reads.
const maxQuery = 2000

// Server serves the search pages.
type Server struct {
	src catalog.Source
	log *slog.Logger
	// seed gives the seed of a "sort:random" query without one.
	seed func() uint64
	// feedback sends the feedback form to Discord. Nil turns the form off.
	feedback *feedback.Handler
	// og draws the link preview images. Nil turns them off.
	og *og.Renderer
	// browseCache keeps the browse pages of the current dataset.
	browseCache browseCache
	// tiles serves the random tile of the landing page (tile.go).
	tiles *kfpreview.RandomTile
	// qerrs counts the search errors that people send. Nil counts nothing.
	qerrs *feedback.QueryErrors
	// rulings gives the published rulings of the cards. Nil shows none.
	rulings Rulings
	// extra holds routes that a build adds, by pattern, such as the test
	// sign-in of a build with the tag devsignin. The shipped build has none.
	extra map[string]http.Handler
}

// Rulings gives the newest index of the published rulings, such as
// rulingsfeed.Loader. A nil index has no rulings.
type Rulings interface {
	Current() *rulingsfeed.Index
}

// New returns a Server for the source. A nil logger means slog.Default.
func New(src catalog.Source, log *slog.Logger) *Server {
	if log == nil {
		log = slog.Default()
	}

	r, err := og.New()
	if err != nil {
		log.Warn("the link preview images are off", "error", err)
	}

	s := &Server{src: src, log: log, seed: shortSeed, og: r}
	s.tiles = kfpreview.NewRandomTile(s.tileSpec, tileCacheSize, log)

	return s
}

// WithFeedback turns on the feedback form, which posts to h.
func (s *Server) WithFeedback(h *feedback.Handler) *Server {
	s.feedback = h

	return s
}

// WithRoute serves h at a mux pattern, such as a route that only a tagged
// build adds.
func (s *Server) WithRoute(pattern string, h http.Handler) *Server {
	if s.extra == nil {
		s.extra = map[string]http.Handler{}
	}

	s.extra[pattern] = h

	return s
}

// WithRulings shows the published rulings of each card in its card view.
func (s *Server) WithRulings(r Rulings) *Server {
	s.rulings = r

	return s
}

// addRulings puts the published rulings of the card in its card view.
func (s *Server) addRulings(cv *web.CardView) {
	if s.rulings != nil {
		cv.Rulings = web.RulingViews(s.rulings.Current().Card(cv.ID))
	}
}

// WithQueryErrors counts the search errors of the searches that people
// send, and q posts the counts.
func (s *Server) WithQueryErrors(q *feedback.QueryErrors) *Server {
	s.qerrs = q

	return s
}

// countError counts the parse error of a search that a person sent: a page
// load or a commit. A query half typed does not count.
func (s *Server) countError(q string, err error) {
	if qe, ok := errors.AsType[*query.Error](err); ok {
		s.qerrs.Add(qe.Msg, q)
	}
}

// Handler returns the routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", s.page)
	mux.HandleFunc("GET /batch", s.batch)
	mux.HandleFunc("GET /random", s.random)
	mux.HandleFunc("GET /results", s.live)
	mux.HandleFunc("GET /card", s.cardView)
	mux.HandleFunc("GET /card/{id}", s.cardPage)
	mux.HandleFunc("GET /peek/{key}", s.peek)
	mux.HandleFunc("GET /card/{id}/og.jpg", s.cardImage)

	for _, k := range browseKinds {
		mux.HandleFunc("GET /"+k+"/{slug}", s.browseHandler(k))
	}

	mux.HandleFunc("GET /og.jpg", s.collage)
	mux.HandleFunc("GET /grid.jpg", s.grid)
	// The random tile of the landing page: cards that the seed picks.
	for _, p := range kfui.LiveTilePaths {
		mux.Handle("GET "+p, s.tiles)
	}
	// The card pool of the Cards tile: the landing page fans out a few cards.
	mux.HandleFunc("GET "+kfui.TileCardsPath, s.tileCards)
	mux.HandleFunc("GET /syntax", func(w http.ResponseWriter, r *http.Request) {
		s.render(w, r, web.SyntaxPage(s.feedback.Enabled(), web.Example(s.seed())))
	})
	// The Help dialog loads the same text from here.
	mux.HandleFunc("GET /syntax/content", func(w http.ResponseWriter, r *http.Request) {
		s.render(w, r, web.SyntaxHelp())
	})
	mux.HandleFunc("GET /api/cards", s.export)
	mux.HandleFunc("GET /api/complete", s.complete)
	mux.HandleFunc("GET "+search.NamesPath, s.completeNames)
	if s.feedback.Enabled() {
		mux.Handle("POST /api/feedback", s.feedback)
	} else {
		mux.HandleFunc("POST /api/feedback", func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "feedback is off", http.StatusServiceUnavailable)
		})
	}
	for pattern, h := range s.extra {
		mux.Handle(pattern, h)
	}

	mux.Handle("GET /static/", web.StaticHandler())
	mux.HandleFunc("GET /health", s.health)
	mux.Handle("GET /robots.txt", web.RobotsHandler())
	mux.Handle("GET /favicon.svg", web.FaviconHandler())
	// The landing page serves the one manifest. This opts the site into its scope.
	if err := kfui.MountPWA(mux, kfui.Gallery); err != nil {
		panic(err)
	}

	sm := sitemap.Handler(s.sitemapURLs)
	mux.Handle("GET "+sitemap.Path, sm)
	mux.Handle("GET "+sitemap.PartPattern, sm)

	// Every other path gets the 404 page: the search page with a notice.
	mux.HandleFunc("GET /", s.notFound)

	h := httpx.Headers(
		httpx.TrimSlash(mux),
		httpx.WithFunc("X-Robots-Tag", func(r *http.Request) string {
			return robots.Tag(r, web.NoIndex...)
		}),
	)

	// The gate answers first, so a crawler costs no compression and no limit
	// entry.
	return gate.Wrap(limit(compress.Wrap(h, compress.Default)), gateConfig)
}

func queryOf(r *http.Request) string {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) > maxQuery {
		q = q[:maxQuery]
	}

	return q
}

// page renders the search page with the first batch. card=ID opens the card
// view of the card, so a link to a card and a reload with the card view open
// work.
func (s *Server) page(w http.ResponseWriter, r *http.Request) {
	if to := s.browseRedirect(r); to != "" && !layout.IsNotFound(r.Context()) {
		http.Redirect(w, r, to, http.StatusMovedPermanently)

		return
	}

	s.searchPage(w, r, s.src.Engine().Card(r.URL.Query().Get("card")))
}

// cardPage renders the page of one card (/card/ID): the search page with the
// card view open, and a link preview of the card. The script moves the URL
// to /?card=ID, which has the same preview. A card title in place of the ID
// moves to the card's page, for a site that knows only the title.
func (s *Server) cardPage(w http.ResponseWriter, r *http.Request) {
	e := s.src.Engine()

	c := e.Card(r.PathValue("id"))
	if c == nil {
		if byTitle := e.CardByKey(r.PathValue("id")); byTitle != nil {
			http.Redirect(w, r, "/card/"+url.PathEscape(byTitle.ID), http.StatusMovedPermanently)

			return
		}

		s.notFoundWith(w, r, layout.PathWords(r.PathValue("id")))

		return
	}

	s.searchPage(w, r, c)
}

// peek answers with the card view of one card as an HTML fragment, for the
// hover peek and the dialog of mklv-ui peek on the keyforge.cards sites
// (kfui.PeekURL). The key is a card ID or a card title. The view is the
// standard card view (web.PeekView). Every site may read it, so it allows
// any origin.
func (s *Server) peek(w http.ResponseWriter, r *http.Request) {
	e := s.src.Engine()

	c := e.CardByKey(r.PathValue("key"))
	if c == nil {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		http.Error(w, "no card", http.StatusNotFound)

		return
	}

	t := s.peekText(w, r)
	shown := localPrint(c, defaultPrint(c), t)
	cv := web.NewCardView(c, shown, e.Labels(), s.setNames, e.Card)
	cv.Localize(c, t, e.Card)
	cv.AddVariant(e.Variant(c.ID))
	s.addRulings(&cv)

	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Cache-Control", "public, max-age=3600")

	if err := peek.Card(web.PeekView(cv)).
		Render(r.Context(), w); err != nil {
		s.log.Error("peek", "card", c.ID, "err", err)
	}
}

// searchPage renders the search page of the query in the URL, with the
// card view of c open if c is not nil.
func (s *Server) searchPage(w http.ResponseWriter, r *http.Request, c *card.Card) {
	s.queryPage(w, r, queryOf(r), c, nil)
}

// queryPage renders the search page of q, with the card view of c open if
// c is not nil. bp is the browse page that shows q, or nil.
func (s *Server) queryPage(
	w http.ResponseWriter, r *http.Request, q string, c *card.Card, bp *browsePage,
) {
	lg, t := s.language(w, r)
	e := s.src.Engine()
	v := web.PageView{
		Lang: lg,
		// The bar shows the query in canonical form.
		Query:    canonical(e, q),
		Missing:  s.src.Missing(),
		Complete: web.CompleteJSON(e.Completions()),
		Feedback: s.feedback.Enabled(),
		Example:  web.Example(s.seed()),
	}

	// A search shows a collage of its results. The plain search page shows
	// a random card, so a chat app shows another card for each new link.
	if strings.TrimSpace(q) != "" {
		v.Collage = siteURL(r) + "/og.jpg?" + collageParams(q, s.seed())
	} else if d := previewCard(e, rand.Uint64()); d != nil {
		v.Collage = siteURL(r) + web.CardPageURL(d.ID) + "/og.jpg"
	}

	if c != nil {
		cv := s.markedCard(c, shownPrint(r, c, t), q, t)
		meta := web.CardMeta(cv, c)
		// The preview is a JPEG of the card and its text: not every link
		// preview reads the webp card image.
		meta.Image = siteURL(r) + web.CardPageURL(c.ID) + "/og.jpg"
		v.Card = &cv
		v.Meta = &meta
	}

	at, _ := strconv.Atoi(r.URL.Query().Get("at"))

	res, err := e.SearchPrefer(q, prefer(s.imageText(q, t)))
	if errors.Is(err, search.ErrNoSeed) {
		http.Redirect(w, r, web.SearchURL(search.WithSeed(q, s.seed())), http.StatusSeeOther)

		return
	}

	if layout.IsNotFound(r.Context()) {
		// The words of a 404 path are not a search of the reader. The bar
		// shows them as they are.
		v.Query = q
	} else {
		s.countError(q, err)
	}

	v.Results = s.results(q, res, err, at, t)
	v.Next = s.keepLang(r, v.Next)

	if bp != nil && err == nil {
		v.Landing = landing(bp, res)
	}

	s.render(w, r, web.SearchPage(v))
}

// results makes the results part of the page: the error, or the count, the
// facets, and the tiles up to the place at.
func (s *Server) results(
	q string, res *search.Result, err error, at int, t locale.Text,
) web.Results {
	if err != nil {
		return web.Results{Err: errorView(q, err)}
	}

	// A query without results shows the values of all the cards with no
	// results, so the sidebar stays.
	facets := res.Facets
	if len(res.Items) == 0 {
		if all, err := s.src.Engine().Search(""); err == nil {
			facets = all.Facets.Zeroed()
		}
	}

	first := res.Items[:web.FirstCount(at, len(res.Items))]
	tiles := web.NewTiles(first, 0)
	web.LocalizeTiles(tiles, t, s.src.Engine().Card)
	localizeImages(tiles, s.imageText(q, t), t, s.src.Engine().Card)

	return web.Results{
		Count:  len(res.Items),
		Total:  res.Total,
		Facets: web.NewFacets(s.src.Engine(), q, facets),
		Sort:   web.NewSortLinks(s.src.Engine(), q),
		Tiles:  tiles,
		Next:   web.BatchURL(q, len(first), len(res.Items)),
	}
}

// errorView splits the query at a parse error.
func errorView(q string, err error) *web.ErrorView {
	var qe *query.Error
	if !errors.As(err, &qe) {
		return &web.ErrorView{Msg: err.Error(), Before: q}
	}

	start := min(max(qe.Pos.Start, 0), len(q))
	end := min(max(qe.Pos.End, start), len(q))

	return &web.ErrorView{
		Msg:     qe.Msg,
		Suggest: qe.Suggest,
		Before:  q[:start],
		At:      q[start:end],
		After:   q[end:],
	}
}

// batch sends the batch at the offset: it appends the tiles to the grid
// and replaces the sentinel.
func (s *Server) batch(w http.ResponseWriter, r *http.Request) {
	q := queryOf(r)
	_, t := s.language(w, r)

	offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
	if err != nil || offset < 0 {
		http.Error(w, "bad offset", http.StatusBadRequest)

		return
	}

	res, err := s.src.Engine().SearchPrefer(q, prefer(s.imageText(q, t)))
	if err != nil {
		http.Error(w, "bad query", http.StatusBadRequest)

		return
	}

	offset = min(offset, len(res.Items))
	end := min(offset+web.BatchSize, len(res.Items))
	tiles := web.NewTiles(res.Items[offset:end], offset)
	web.LocalizeTiles(tiles, t, s.src.Engine().Card)
	localizeImages(tiles, s.imageText(q, t), t, s.src.Engine().Card)

	sse := datastar.NewSSE(w, r)
	if err := sse.PatchElementTempl(
		web.Tiles(tiles),
		datastar.WithSelectorID("grid"),
		datastar.WithModeAppend(),
	); err != nil {
		s.log.Warn("send a batch", "error", err)

		return
	}

	if err := sse.PatchElementTempl(
		web.Sentinel(s.keepLang(r, web.BatchURL(q, end, len(res.Items)))),
	); err != nil {
		s.log.Warn("send the sentinel", "error", err)
	}
}

// random sends the user to one random card of the query.
func (s *Server) random(w http.ResponseWriter, r *http.Request) {
	res, err := s.src.Engine().Search(queryOf(r))
	if err != nil || len(res.Items) == 0 {
		res, err = s.src.Engine().Search("")
	}

	if err != nil || len(res.Items) == 0 {
		http.Redirect(w, r, "/", http.StatusSeeOther)

		return
	}

	pick := res.Items[s.seed()%uint64(len(res.Items))].Card
	http.Redirect(w, r, web.SearchURL(CardQuery(pick)), http.StatusSeeOther)
}

// CardQuery returns a query that finds one card.
func CardQuery(c *card.Card) string {
	title := strings.ReplaceAll(c.Title, `"`, "")
	q := `n="` + title + `" h:` + search.HouseOf(c)

	if c.HasFlag(search.FlagEvilTwin) {
		q += " is:" + search.FlagEvilTwin
	}

	return q
}

// exportCard is one result of the JSON export.
type exportCard struct {
	ID        string           `json:"id"`
	Title     string           `json:"title"`
	House     string           `json:"house,omitempty"`
	Type      string           `json:"type"`
	Traits    []string         `json:"traits,omitempty"`
	Text      string           `json:"text,omitempty"`
	Power     *card.Power      `json:"power,omitempty"`
	Armor     int              `json:"armor,omitempty"`
	Aember    int              `json:"aember,omitempty"`
	Keywords  map[string]int   `json:"keywords,omitempty"`
	Enhance   map[string]int   `json:"enhance,omitempty"`
	Flags     []string         `json:"flags,omitempty"`
	Mentions  []card.Mention   `json:"mentions,omitempty"`
	Notes     []card.Note      `json:"notes,omitempty"`
	Related   []exportRelated  `json:"related,omitempty"`
	Printing  exportPrinting   `json:"printing"`
	Printings []exportPrinting `json:"printings"`
}

type exportPrinting struct {
	Set     string `json:"set"`
	Number  string `json:"number"`
	Rarity  string `json:"rarity"`
	Anomaly bool   `json:"anomaly,omitempty"`
	// Maverick is true for a printing that Master Vault has only as
	// mavericks. Its image is the card's newest normal image.
	Maverick bool   `json:"maverick,omitempty"`
	Image    string `json:"image,omitempty"`
	Flavor   string `json:"flavor,omitempty"`
	Artist   string `json:"artist,omitempty"`
	// House is the house of a printing in another house than the card
	// (Redemption).
	House string `json:"house,omitempty"`
}

type exportResult struct {
	Query string `json:"query"`
	Count int    `json:"count"`
	// Total is the number of results before limit:N.
	Total int          `json:"total"`
	Cards []exportCard `json:"cards"`
}

func toExport(p *card.Printing) exportPrinting {
	return exportPrinting{
		Set:      p.Set,
		Number:   p.Number,
		Rarity:   p.Rarity,
		Anomaly:  p.Anomaly,
		Maverick: p.Maverick,
		Image:    catalog.ImageURL(p.Image),
		Flavor:   p.Flavor,
		Artist:   p.Artist,
		House:    p.House,
	}
}

// complete writes the fields and values of the card query language, the
// same data as the completions of the search bar. The KF Cards Discord bot
// suggests them in /card.
func (s *Server) complete(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_ = json.NewEncoder(w).Encode(s.src.Engine().Completions())
}

// completeNames writes the card name completions, which are too many for
// the page.
func (s *Server) completeNames(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_ = json.NewEncoder(w).Encode(s.src.Engine().NameValues())
}

// export writes the results as JSON, with absolute image URLs.
func (s *Server) export(w http.ResponseWriter, r *http.Request) {
	q := queryOf(r)

	res, err := s.src.Engine().Search(q)
	if errors.Is(err, search.ErrNoSeed) {
		res, err = s.src.Engine().Search(search.WithSeed(q, s.seed()))
	}

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})

		return
	}

	out := exportResult{
		Query: q, Count: len(res.Items), Total: res.Total,
		Cards: make([]exportCard, len(res.Items)),
	}

	for i, it := range res.Items {
		c := it.Card
		e := exportCard{
			ID: c.ID, Title: c.Title, House: c.House, Type: c.Type, Traits: c.Traits,
			Text: c.Text, Power: c.Power, Armor: c.Armor, Aember: c.Aember,
			Keywords: c.Keywords, Enhance: c.Enhance, Flags: c.Flags,
			Mentions: c.Mentions, Related: s.related(c),
			Notes:    c.Notes,
			Printing: toExport(it.Printing),
		}

		for j := range c.Printings {
			e.Printings = append(e.Printings, toExport(&c.Printings[j]))
		}

		out.Cards[i] = e
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=3600")

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")

	if err := enc.Encode(out); err != nil {
		s.log.Warn("write the export", "error", err)
	}
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if w.Header().Get("Cache-Control") == "" {
		w.Header().Set("Cache-Control", htmlCache)
	}

	if err := c.Render(r.Context(), w); err != nil {
		s.log.Warn("render a page", "error", err)
	}
}

// htmlCache is the Cache-Control of a page. The cards change only with a
// new dataset, so the browser keeps a page for 5 minutes. The header can
// show the reader's account, so no shared cache keeps it.
const htmlCache = "private, max-age=300"

// health reports the dataset version and the number of cards.
func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	e := s.src.Engine()
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")

	if err := json.NewEncoder(w).Encode(map[string]any{
		"status":    "ok",
		"version":   e.Version(),
		"generated": e.Generated(),
		"cards":     e.Len(),
		"missing":   s.src.Missing(),
	}); err != nil {
		s.log.Warn("write the health", "error", err)
	}
}

// defaultPrint returns the index of a card's default printing: the newest
// printing that is not an anomaly, or the newest printing.
// shownPrint returns the printing that the card view of c shows first: the
// printing ?p= of a link from another site (cardview), or the printing of
// the language.
func shownPrint(r *http.Request, c *card.Card, t locale.Text) int {
	if p, err := strconv.Atoi(
		r.URL.Query().Get("p"),
	); err == nil && p >= 0 &&
		p < len(c.Printings) {
		return p
	}

	return localPrint(c, defaultPrint(c), t)
}

func defaultPrint(c *card.Card) int {
	// A printing in the card's own house comes first: a Redemption printing
	// shows only when the query selects it.
	for i, v := range slices.Backward(c.Printings) {
		if !v.Anomaly && v.House == "" {
			return i
		}
	}

	for i, v := range slices.Backward(c.Printings) {
		if !v.Anomaly {
			return i
		}
	}

	return max(len(c.Printings)-1, 0)
}

// exportRelated is one thread of related cards, with the title of each card.
type exportRelated struct {
	Label string      `json:"label"`
	Cards []exportRef `json:"cards"`
}

// exportRef is a card that a thread names.
type exportRef struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// related returns the card's threads of related cards. A card ID that the
// dataset does not have keeps an empty title.
func (s *Server) related(c *card.Card) []exportRelated {
	out := make([]exportRelated, 0, len(c.Related))

	for _, r := range c.Related {
		t := exportRelated{Label: r.Label, Cards: make([]exportRef, len(r.Cards))}

		for i, id := range r.Cards {
			t.Cards[i].ID = id
			if rc := s.src.Engine().Card(id); rc != nil {
				t.Cards[i].Title = rc.Title
			}
		}

		out = append(out, t)
	}

	return out
}

// setNames returns the code and the full name of a set slug, or the slug
// twice.
func (s *Server) setNames(slug string) (string, string) {
	if set, ok := s.src.Engine().SetOf(slug); ok {
		return set.Code, set.Name
	}

	return slug, slug
}

// shortSeed returns a seed of four digits for sort:random. A seed is only
// there to keep one order on a reload, so a short one is easier to read.
func shortSeed() uint64 { return 1000 + rand.Uint64N(9000) }
