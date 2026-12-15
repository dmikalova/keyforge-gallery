package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/dmikalova/keyforge-data/card"
	"github.com/starfederation/datastar-go/datastar"

	"github.com/dmikalova/keyforge-gallery/internal/locale"
	"github.com/dmikalova/keyforge-gallery/internal/search"
	"github.com/dmikalova/keyforge-gallery/internal/web"
)

// barSignals are the Datastar signals of the search bar: the query text.
type barSignals struct {
	Q string `json:"q"`
}

// The operations of the live search endpoint.
const (
	opType   = "type"
	opCommit = "commit"
	opToggle = "toggle"
	// opSort replaces the sort directive with sort:value (the sort panel).
	opSort = "sort"
)

// barState is the search bar after an operation.
type barState struct {
	q string
	// keep is true when the bar's text must not change, for example while
	// the user types.
	keep bool
}

// apply runs one operation on the bar.
func (s *Server) apply(op string, r *http.Request, sig barSignals) barState {
	e := s.src.Engine()

	switch op {
	case opCommit:
		// Enter writes the query in canonical form. A query with an error
		// stays as the user typed it.
		return barState{q: canonical(e, sig.Q)}
	case opToggle:
		return barState{q: e.Toggle(sig.Q, r.URL.Query().Get("term"))}
	case opSort:
		return barState{q: e.SetSort(sig.Q, r.URL.Query().Get("value"))}
	default: // opType
		return barState{q: sig.Q, keep: true}
	}
}

// canonical returns the canonical form of the query, or the query if it
// does not parse. It is the rewrite that Enter shows in the search bar:
// the full field names and set slugs, an explicit "and", and the fixes of
// the query package (query.Parse).
func canonical(e *search.Engine, q string) string {
	parsed, err := e.Parse(q)
	if err != nil {
		return strings.TrimSpace(q)
	}

	return parsed.String()
}

// live runs one search bar operation and sends the new results, the
// download link, and URL. While the user types, a query with an error only
// shows the error line, so the results do not flash.
func (s *Server) live(w http.ResponseWriter, r *http.Request) {
	var sig barSignals
	if err := datastar.ReadSignals(r, &sig); err != nil {
		http.Error(w, "bad signals", http.StatusBadRequest)

		return
	}

	_, t := s.language(w, r)
	op := r.URL.Query().Get("op")
	b := s.apply(op, r, sig)
	e := s.src.Engine()
	q := b.q

	res, err := e.SearchPrefer(q, prefer(s.imageText(q, t)))
	if errors.Is(err, search.ErrNoSeed) {
		b = barState{q: canonical(e, search.WithSeed(q, s.seed()))}
		q = b.q
		res, err = e.SearchPrefer(q, prefer(s.imageText(q, t)))
	}

	if op == opCommit {
		s.countError(q, err)
	}

	sse := datastar.NewSSE(w, r)
	send := func(what string, err error) bool {
		if err != nil {
			s.log.Warn("send "+what, "error", err)

			return false
		}

		return true
	}

	if err != nil && (op == "" || op == opType || op == opCommit) {
		send("the error line", sse.PatchElementTempl(web.QueryError(errorLine(q, err))))

		return
	}

	if !send("the error line", sse.PatchElementTempl(web.QueryError(""))) ||
		!send(
			"the results",
			sse.PatchElementTempl(web.ResultsView(s.liveResults(r, q, res, err, t))),
		) {
		return
	}

	if !send("the download link", sse.PatchElementTempl(web.DownloadLink(q))) ||
		!send("the download item", sse.PatchElementTempl(web.DownloadItem(q))) {
		return
	}

	// A filter click in the card view (card=ID) keeps the view open with
	// the new marks.
	if c := e.Card(r.URL.Query().Get("card")); c != nil {
		shown, _ := strconv.Atoi(r.URL.Query().Get("p"))
		if !send("the card", sse.PatchElementTempl(web.Zoom(s.markedCard(c, shown, q, t)))) {
			return
		}
	}

	if !b.keep {
		if !send("the signals", sse.PatchSignals([]byte(web.SignalsJSON(b.q)))) {
			return
		}
	}

	// The URL and the title hold the canonical query, with repeated
	// directives merged, also while the bar keeps the typed text.
	// The query of a browse page gets the browse page URL.
	canon := canonical(e, q)
	u, title := web.SearchURL(canon), web.PageTitle(canon)

	if p := s.browse().byTerm[canon]; canon != "" && p != nil {
		u, title = p.path(), p.heading()+" · KeyForge card gallery"
	}

	update, _ := json.Marshal(map[string]any{"url": u, "title": title})
	send("the URL", sse.ExecuteScript("window.kfsearch && kfsearch.update("+string(update)+")"))
}

// errorLine is the short error text under the search bar.
func errorLine(q string, err error) string {
	ev := errorView(q, err)
	msg := ev.Msg

	if ev.Suggest != "" {
		msg += ". Did you mean " + ev.Suggest + "?"
	}

	return msg
}

// cardView opens the card view: one card by ID and printing index, or a
// random card of the bar's query.
func (s *Server) cardView(w http.ResponseWriter, r *http.Request) {
	e := s.src.Engine()

	var (
		c     *card.Card
		shown int
		sig   barSignals
	)

	_, t := s.language(w, r)

	// The bar's query marks the values that it filters on.
	_ = datastar.ReadSignals(r, &sig)

	if r.URL.Query().Get("random") != "" {
		res, err := e.SearchPrefer(sig.Q, prefer(s.imageText(sig.Q, t)))
		if err != nil || len(res.Items) == 0 {
			res, err = e.Search("")
		}

		if err != nil || len(res.Items) == 0 {
			http.Error(w, "no cards", http.StatusNotFound)

			return
		}

		it := res.Items[s.seed()%uint64(len(res.Items))]
		c = it.Card
		for i := range c.Printings {
			if &c.Printings[i] == it.Printing {
				shown = i
			}
		}
	} else {
		c = e.Card(r.URL.Query().Get("id"))
		shown, _ = strconv.Atoi(r.URL.Query().Get("p"))
	}

	if c == nil {
		http.Error(w, "no card", http.StatusNotFound)

		return
	}

	// With the card view open (swap=1), the new view loads hidden, and the
	// script swaps it in when its image is loaded.
	view, script := web.Zoom, "opened"
	if r.URL.Query().Get("swap") != "" {
		view, script = web.ZoomNext, "swapIn"
	}

	sse := datastar.NewSSE(w, r)
	if err := sse.PatchElementTempl(view(s.markedCard(c, shown, sig.Q, t))); err != nil {
		s.log.Warn("send the card", "error", err)

		return
	}

	if err := sse.ExecuteScript(
		"window.kfsearch && kfsearch." + script + "(" + jsString(c.ID) + ")",
	); err != nil {
		s.log.Warn("send the card script", "error", err)
	}
}

// markedCard returns the card view of a card with the values that the query
// filters on marked.
func (s *Server) markedCard(c *card.Card, shown int, q string, t locale.Text) web.CardView {
	e := s.src.Engine()
	cv := web.NewCardView(c, shown, e.Labels(), s.setNames, e.Card)
	cv.Localize(c, t, e.Card)
	cv.AddVariant(e.Variant(c.ID))
	cv.Mark(e.Filters(q))
	cv.Packets = web.PacketViews(c, e.CardPackets(c), e.CardByTitle)
	s.addRulings(&cv)
	s.linkBrowsePages(&cv)

	return cv
}

// jsString returns s as a JavaScript string literal.
func jsString(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		return `""`
	}

	return string(b)
}

// liveResults are the results of a live search, with the language of the
// page kept in the URL of the next batch.
func (s *Server) liveResults(
	r *http.Request, q string, res *search.Result, err error, t locale.Text,
) web.Results {
	v := s.results(q, res, err, 0, t)
	v.Next = s.keepLang(r, v.Next)

	return v
}
