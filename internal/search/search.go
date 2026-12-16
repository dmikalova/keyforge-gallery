// Package search runs a query on the dataset in memory (ADR 0002). It wires
// the card fields into the keyforge-data query registry, picks the printing
// that each result shows, sorts the results, and counts the facets.
//
// A query matches cards, not printings: a term matches a card if one of the
// card's printings matches it. So "s:aoa s:wc" gives the cards that have a
// printing in AoA and a printing in WC.
package search

import (
	"cmp"
	"errors"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/dmikalova/keyforge-data/card"
	"github.com/dmikalova/keyforge-data/query"
	"github.com/dmikalova/keyforge-data/sets"
)

// Item is one result: a card with the printing that the tile shows.
type Item struct {
	Card     *card.Card
	Printing *card.Printing
	// Set is the set of the printing. Its slug is the printing's set slug if
	// the dataset does not list the set.
	Set sets.Set
	// SetIndex is the position of the set in the dataset's sets, or -1.
	SetIndex int
}

// Result is the outcome of a query.
type Result struct {
	Query *query.Query
	// Items are all the results, in order.
	Items []Item
	// Facets count the results.
	Facets Facets
	// Total is the number of results before limit:N. It equals len(Items)
	// without limit.
	Total int
}

// ErrNoSeed is the error of Search for "sort:random" without a seed. The
// caller adds a seed (WithSeed), so the URL holds the order.
var ErrNoSeed = errors.New("search: sort:random needs a seed")

// Engine searches one dataset.
type Engine struct {
	reg *query.Registry[*Entry]
	// cards has one entry per card, with all its printings.
	cards []*Entry
	// prints has one entry per printing of each card, in the order of the
	// card's printings.
	prints  map[*card.Card][]*Entry
	sets    []sets.Set
	setRank map[string]int
	version string
	at      time.Time
	// artistAliases are the other spellings of each artist.
	artistAliases map[string][]string
	// labels are the names of the data values for people.
	labels Labels
	// packets are the Menagerie packets of each card title (CardPackets).
	packets map[string][]card.Packet
	// titles are the first card of each title (CardByTitle).
	titles map[string]*card.Card
	// flagTests are the "is:" flags in order, for the flag facet.
	flagTests []query.Flag[*Entry]
	// entryOf is the entry with all the printings of each card.
	entryOf map[*card.Card]*Entry
	// local are the titles and the texts of the cards in the other
	// languages (SetLocal).
	local atomic.Pointer[Local]
	// variants are the variant data of the variant cards by card ID.
	variants map[string]*Variant
	// hasArtists reports whether a printing of the dataset has an artist.
	hasArtists bool
}

// New returns an engine for the dataset. The engine keeps the dataset. It
// adds the variant cards (Community, Vault Assault) and the Certain Darkness
// cards after the Master Vault cards, as cards with one printing each.
func New(ds *card.Dataset) (*Engine, error) {
	setList := ds.Sets
	if len(setList) == 0 {
		setList = datasetSets(ds.Cards)
	}

	extra, variants := variantCards(ds)
	extra = append(extra, certainDarknessCards(ds)...)
	cards := ds.Cards

	if len(extra) > 0 {
		cards = slices.Concat(ds.Cards, extra)
		setList = withVariantSets(setList, extra)
	}

	e := &Engine{
		sets:          setList,
		setRank:       map[string]int{},
		prints:        map[*card.Card][]*Entry{},
		entryOf:       map[*card.Card]*Entry{},
		version:       ds.Version,
		at:            ds.Generated,
		artistAliases: aliasesByArtist(ds.ArtistAliases),
		labels:        withVariantLabels(Labels(ds.Labels)),
		variants:      variants,
		titles:        map[string]*card.Card{},
	}

	e.packets = cardPackets(ds.Packets)
	for i, s := range setList {
		e.setRank[s.Slug] = i
	}

	flags := e.flags(cards)
	// The hidden flags are old spellings, so the flag facet leaves them out.
	e.flagTests = slices.DeleteFunc(slices.Clone(flags),
		func(f query.Flag[*Entry]) bool { return slices.Contains(hiddenFlags, f.Name) })

	reg, err := query.NewRegistry(e.fields(cards), flags)
	if err != nil {
		return nil, err
	}

	e.reg = reg

	for i := range cards {
		c := &cards[i]
		first := e.firstSet(c)
		all := &Entry{Card: c, FirstSet: first}

		for j := range c.Printings {
			p := &c.Printings[j]
			all.Printings = append(all.Printings, p)
			e.prints[c] = append(e.prints[c], &Entry{
				Card: c, Printings: []*card.Printing{p}, FirstSet: first,
			})
		}

		if slices.ContainsFunc(c.Printings, func(p card.Printing) bool { return p.Artist != "" }) {
			e.hasArtists = true
		}

		e.cards = append(e.cards, all)
		e.entryOf[c] = all

		if _, ok := e.titles[c.Title]; !ok {
			e.titles[c.Title] = c
		}
	}

	return e, nil
}

// Version returns the dataset version.
func (e *Engine) Version() string {
	return e.version
}

// Generated returns the time that the dataset was made.
func (e *Engine) Generated() time.Time {
	return e.at
}

// Len returns the number of cards.
func (e *Engine) Len() int {
	return len(e.cards)
}

// Sets returns the dataset's sets, oldest first.
func (e *Engine) Sets() []sets.Set {
	return e.sets
}

// Schema returns the query schema, for the syntax page and autocomplete.
func (e *Engine) Schema() query.Schema {
	return e.reg
}

// Parse parses a query.
func (e *Engine) Parse(src string) (*query.Query, error) {
	q, err := e.reg.Parse(src)
	if err != nil {
		return nil, err
	}

	renameOld(q.Root)

	if err := normalizeSort(q); err != nil {
		return nil, err
	}

	foldOld(q)

	if _, err := limitOf(q); err != nil {
		return nil, err
	}

	return q, nil
}

// renamedFields maps the old field names to their new names.
var renamedFields = map[string]string{oldAmber: FieldAmber, oldNote: FieldNotes}

// renameOld writes the old field names with their new names, so the
// canonical form and the sidebar know one name.
func renameOld(n query.Node) {
	switch n := n.(type) {
	case *query.And:
		for _, c := range n.Children {
			renameOld(c)
		}
	case *query.Or:
		for _, c := range n.Children {
			renameOld(c)
		}
	case *query.Not:
		renameOld(n.Child)
	case *query.Term:
		if to, ok := renamedFields[n.Field]; ok {
			n.Field = to
		}

		// is:note finds the cards with a note, as notes: without a text.
		if n.Field == query.FlagField && n.Value.Text == FlagNote {
			n.Field, n.Value = FieldNotes, query.Value{}
		}

		if n.Field == query.FlagField && n.Value.Text == FlagChanged {
			n.Value.Text = FlagErrata
		}
	}
}

// Search parses and runs a query. A parse error is a *query.Error.
func (e *Engine) Search(src string) (*Result, error) {
	return e.SearchPrefer(src, nil)
}

// Prefer reports whether a tile shows a printing of a card before the
// other printings, such as a printing with an image in the language of the
// reader. Nil prefers none.
type Prefer func(c *card.Card, p *card.Printing) bool

// SearchPrefer is Search with a preferred printing. Of the printings that
// the query selects, a tile shows the best preferred printing, if one is
// preferred. The query still decides which printings a tile can show.
func (e *Engine) SearchPrefer(src string, prefer Prefer) (*Result, error) {
	q, err := e.Parse(src)
	if err != nil {
		return nil, err
	}

	match := e.reg.Match(forMatch(q))
	show := e.printingFilter(forMatch(q))
	mode := printMode(q)
	prints := mode == PrintAll

	var items []Item

	for _, en := range e.cards {
		if !match(en) {
			continue
		}

		items = append(items, e.shown(en.Card, show, mode, prefer)...)
	}

	if err := e.sortItems(q, items); err != nil {
		return nil, err
	}

	// limit:N keeps the first N results after the sort, so sort:random
	// limit:10 shows 10 random cards. The facets count the whole result
	// before the limit: a facet count is then the total that a click on the
	// value finds.
	facets := e.count(items, prints)
	total := len(items)

	if n, _ := limitOf(q); n > 0 && n < len(items) {
		items = items[:n]
	}

	return &Result{Query: q, Items: items, Facets: facets, Total: total}, nil
}

// shown returns the results of a matched card. The candidates are the
// printings that the first test of show selects that selects any; if no
// test selects a printing, every printing is a candidate. With prints, each candidate is a result. Otherwise the
// result is the best candidate: the newest set, and a printing that is not
// an anomaly before one that is. A preferred printing comes first.
func (e *Engine) shown(c *card.Card, show []func(*Entry) bool, mode string, prefer Prefer) []Item {
	all := e.prints[c]

	// print:newest and print:oldest show one printing of every printing of
	// the card, so an older set in the filter still shows the newest image.
	if (mode == PrintNewest || mode == PrintOldest) && len(all) > 0 {
		return []Item{e.endPrint(c, all, mode, prefer)}
	}

	prints := mode == PrintAll
	picked := candidates(all, show)

	if mode == PrintNew {
		picked = slices.DeleteFunc(picked, func(p *Entry) bool {
			return p.Printings[0].Set != p.FirstSet
		})
		if len(picked) == 0 {
			return nil
		}
	}

	if prints {
		out := make([]Item, len(picked))
		for i, p := range picked {
			out[i] = e.item(c, p.Printings[0])
		}

		return out
	}

	best := picked[0]
	for _, p := range picked[1:] {
		if e.preferred(c, p.Printings[0], best.Printings[0], prefer) {
			best = p
		}
	}

	return []Item{e.item(c, best.Printings[0])}
}

// endPrint returns the newest or the oldest printing of the card, by the
// print mode.
func (e *Engine) endPrint(c *card.Card, all []*Entry, mode string, prefer Prefer) Item {
	pick := all[0]
	for _, p := range all[1:] {
		a, b := e.setIndex(p.Printings[0].Set), e.setIndex(pick.Printings[0].Set)
		if mode == PrintNewest && a > b || mode == PrintOldest && a < b ||
			a == b && e.preferred(c, p.Printings[0], pick.Printings[0], prefer) {
			pick = p
		}
	}

	return e.item(c, pick.Printings[0])
}

// candidates returns the printings that the first test of show selects
// that selects any, or every printing.
func candidates(all []*Entry, show []func(*Entry) bool) []*Entry {
	for _, test := range show {
		var picked []*Entry

		for _, p := range all {
			if test(p) {
				picked = append(picked, p)
			}
		}

		if len(picked) > 0 {
			return picked
		}
	}

	return all
}

func (e *Engine) item(c *card.Card, p *card.Printing) Item {
	i := e.setIndex(p.Set)
	s := sets.Set{Slug: p.Set, Code: p.Set, Name: p.Set}

	if i >= 0 {
		s = e.sets[i]
	}

	return Item{Card: c, Printing: p, Set: s, SetIndex: i}
}

// preferred reports whether a is a better printing of c than b: a
// preferred printing first, then the better default printing.
func (e *Engine) preferred(c *card.Card, a, b *card.Printing, prefer Prefer) bool {
	if prefer != nil {
		if pa, pb := prefer(c, a), prefer(c, b); pa != pb {
			return pa
		}
	}

	return e.better(a, b)
}

// better reports whether a is a better default printing than b: a printing
// in the card's own house before one in another house (Redemption), a
// printing that is not a maverick before one that is, a printing that is not
// an anomaly before one that is, then the newest set.
func (e *Engine) better(a, b *card.Printing) bool {
	if (a.House == "") != (b.House == "") {
		return a.House == ""
	}

	if a.Maverick != b.Maverick {
		return !a.Maverick
	}

	if a.Anomaly != b.Anomaly {
		return !a.Anomaly
	}

	return e.setIndex(a.Set) > e.setIndex(b.Set)
}

// printingFilter returns the tests of one printing from the query's printing
// terms (set, rarity, number, flavor, and the printing flags) that are not
// inside a NOT. The first test is the printing part of the query. The second
// test matches a printing that matches any of the printing terms: with
// "s:aoa s:wc" no printing is in both sets, so the result shows the newest
// printing in AoA or WC. It returns nil if the query has no printing terms,
// so the result shows the default printing.
func (e *Engine) printingFilter(q *query.Query) []func(*Entry) bool {
	n, ok := printingPart(q.Root)
	if !ok {
		return nil
	}

	strict := e.reg.Match(&query.Query{Root: n, Directives: q.Directives})

	terms := printingTerms(n)
	if len(terms) < 2 {
		return []func(*Entry) bool{strict}
	}

	loose := e.reg.Match(&query.Query{
		Root: &query.Or{Children: terms, Pos: n.Span()}, Directives: q.Directives,
	})

	return []func(*Entry) bool{strict, loose}
}

// printingTerms returns the terms in the printing part of a query.
func printingTerms(n query.Node) []query.Node {
	switch n := n.(type) {
	case *query.Term:
		return []query.Node{n}
	case *query.And:
		return childTerms(n.Children)
	case *query.Or:
		return childTerms(n.Children)
	default:
		return nil
	}
}

func childTerms(nodes []query.Node) []query.Node {
	var out []query.Node
	for _, c := range nodes {
		out = append(out, printingTerms(c)...)
	}

	return out
}

// printingPart returns the part of the node that tests printings: the node
// itself if it is a printing term, the printing children of an AND, or an
// OR whose children all test printings.
func printingPart(n query.Node) (query.Node, bool) {
	switch n := n.(type) {
	case *query.Term:
		return n, printingTerm(n)
	case *query.And:
		var keep []query.Node

		for _, c := range n.Children {
			if p, ok := printingPart(c); ok {
				keep = append(keep, p)
			}
		}

		switch len(keep) {
		case 0:
			return nil, false
		case 1:
			return keep[0], true
		default:
			return &query.And{Children: keep, Pos: n.Pos}, true
		}
	case *query.Or:
		for _, c := range n.Children {
			if _, ok := printingPart(c); !ok {
				return nil, false
			}
		}

		return n, true
	default:
		return nil, false
	}
}

func printingTerm(t *query.Term) bool {
	if t.Op == query.OpNe {
		return false
	}

	if t.Field == query.FlagField {
		return slices.Contains(printingFlags, t.Value.Text)
	}

	return slices.Contains(printingFields, t.Field)
}

func isDirective(q *query.Query, name, value string) bool {
	v, ok := q.Directive(name)

	return ok && v == value
}

// sortItems puts the items in the order of the query. The sort directive is
// a comma list of keys (see sortKeys). Each key sorts the ties of the keys
// before it, and byDefault sorts the last ties. A number key (numberKeys)
// sorts most first, and a text key A to Z. A "-" before a key turns it
// around. "order:desc" without sort keys reverses the whole order. A card without the value of
// a key (nullKeys) sorts last in every direction. Without a sort
// directive, a query with name terms or bare words sorts by name match
// quality, and other queries sort by byDefault.
func (e *Engine) sortItems(q *query.Query, items []Item) error {
	value, hasSort := q.Directive(DirSort)
	desc := isDirective(q, DirOrder, "desc")
	keys := sortList(value)

	if len(keys) == 1 && keys[0].name == SortDefault {
		hasSort, keys = false, nil
	}

	if len(keys) == 1 && keys[0].name == SortRandom {
		d, _ := q.LastDirective(DirSort)
		if d.Arg == "" {
			return ErrNoSeed
		}

		seed := seedNumber(d.Arg)

		slices.SortFunc(items, byDefault)
		r := rand.New(rand.NewPCG(seed, seed))
		r.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })

		return nil
	}

	if !hasSort {
		if scores, ok := e.nameScores(q, items); ok {
			slices.SortStableFunc(items, func(a, b Item) int {
				return cmp.Or(cmp.Compare(scores[b.Card], scores[a.Card]), byDefault(a, b))
			})

			return nil
		}
	}

	slices.SortStableFunc(items, byKeys(keys, desc))

	return nil
}

// byKeys orders by the sort keys, then by byDefault, and reverses the whole
// order for order:desc.
func byKeys(keys []sortKey, desc bool) func(a, b Item) int {
	return func(a, b Item) int {
		for _, k := range keys {
			// A card without the value (an action has no power) sorts last
			// in both directions.
			if null := nullKeys[k.name]; null != nil {
				na, nb := null(a), null(b)
				if na != nb {
					return compareBool(na, nb)
				}

				if na {
					continue
				}
			}

			if c := sorters[k.name](a, b); c != 0 {
				// A number key sorts most first, a text key A to Z. "-"
				// turns the key around, and order:desc the whole order.
				if k.desc != numberKeys[k.name] {
					c = -c
				}

				if desc {
					c = -c
				}

				return c
			}
		}

		if c := byDefault(a, b); !desc {
			return c
		}

		return -byDefault(a, b)
	}
}

// byHouse orders the cards with a house by house, then the cards without a
// house in the order of their groups (groupOrder). The Darkness house is
// not a Master Vault house, so it comes after the other houses.
func byHouse(a, b Item) int {
	return cmp.Or(
		cmp.Compare(groupRank(a.Card), groupRank(b.Card)),
		compareBool(a.Card.House == HouseDarkness, b.Card.House == HouseDarkness),
		cmp.Compare(ParentHouse(a.Card.House), ParentHouse(b.Card.House)),
	)
}

// groupRank is 0 for a card with a house. A card without a house ranks
// after it, in the order of groupOrder. A card with an unknown
// group, or with no group, ranks as "houseless", or as "reference" if it is
// a reference card.
func groupRank(c *card.Card) int {
	if !lastGroup(c) {
		return 0
	}

	i := slices.Index(groupOrder, GroupOf(c))
	if i < 0 {
		i = slices.Index(groupOrder, "houseless")
	}

	return 1 + i
}

// GroupOf returns the sort group of a card without a house: the card's
// group from the dataset, or "reference" or "houseless".
func GroupOf(c *card.Card) string {
	switch {
	case c.Group != "":
		return c.Group
	case c.HasFlag(FlagReference):
		return "reference"
	default:
		return "houseless"
	}
}

// nameScores returns the name match quality of each item, and false if
// the query has no name terms or bare words.
func (e *Engine) nameScores(q *query.Query, items []Item) (map[*card.Card]int, bool) {
	scores := map[*card.Card]int{}

	for _, it := range items {
		s, ok := e.reg.NameRank(q, &Entry{Card: it.Card})
		if !ok {
			return nil, false
		}

		scores[it.Card] = s
	}

	return scores, len(items) > 0
}

// byDefault orders by house and name: the cards with a house first, then
// the cards without a house in the order of their groups
// (groupOrder), then by set.
func byDefault(a, b Item) int {
	return cmp.Or(
		byHouse(a, b),
		cmp.Compare(foldedOf(a.Card), foldedOf(b.Card)),
		cmp.Compare(a.Card.ID, b.Card.ID),
		cmp.Compare(a.SetIndex, b.SetIndex),
		cmp.Compare(a.Printing.Number, b.Printing.Number),
	)
}

var sorters = map[string]func(a, b Item) int{
	"name": func(a, b Item) int { return cmp.Compare(foldedOf(a.Card), foldedOf(b.Card)) },
	"set": func(a, b Item) int {
		return cmp.Or(
			cmp.Compare(a.SetIndex, b.SetIndex),
			cmp.Compare(a.Printing.Number, b.Printing.Number),
		)
	},
	"house": byHouse,
	"type":  func(a, b Item) int { return cmp.Compare(a.Card.Type, b.Card.Type) },
	"rarity": func(a, b Item) int {
		return cmp.Compare(rarityRank(a.Printing.Rarity), rarityRank(b.Printing.Rarity))
	},
	"power":    func(a, b Item) int { return cmp.Compare(powerRank(a.Card), powerRank(b.Card)) },
	"armor":    func(a, b Item) int { return cmp.Compare(a.Card.Armor, b.Card.Armor) },
	FieldAmber: func(a, b Item) int { return cmp.Compare(a.Card.Aember, b.Card.Aember) },
	"enhance": func(a, b Item) int {
		return cmp.Compare(total(a.Card.Enhance), total(b.Card.Enhance))
	},
	// artist sorts by the shown printing's artist, folded. A printing
	// without an artist sorts last.
	"artist": func(a, b Item) int {
		x, y := a.Printing.Artist, b.Printing.Artist

		return cmp.Or(compareBool(x == "", y == ""), cmp.Compare(query.Fold(x), query.Fold(y)))
	},
}

// rarityOrder is the order of the rarities of the dataset. Other rarities
// sort after these.
var rarityOrder = []string{"common", "uncommon", "rare", "special", "anomaly", "token creature"}

func rarityRank(r string) int {
	i := slices.Index(rarityOrder, strings.ToLower(r))
	if i < 0 {
		return len(rarityOrder)
	}

	return i
}

// powerRank orders cards without power first, then by power, then X.
func powerRank(c *card.Card) int {
	switch {
	case c.Power == nil:
		return -1
	case c.Power.X:
		return 1 << 20
	default:
		return c.Power.N
	}
}

func total(m map[string]int) int {
	n := 0
	for _, v := range m {
		n += v
	}

	return n
}

func foldedOf(c *card.Card) string {
	if c.Folded != "" {
		return c.Folded
	}

	return query.Fold(c.Title)
}

func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	default:
		return -1
	}
}

// setIndex returns the position of the set in the dataset's sets, or -1.
func (e *Engine) setIndex(slug string) int {
	if i, ok := e.setRank[slug]; ok {
		return i
	}

	return -1
}

// firstSet returns the slug of the card's oldest printing.
func (e *Engine) firstSet(c *card.Card) string {
	first := ""

	for _, p := range c.Printings {
		i := e.setIndex(p.Set)
		if first == "" || i >= 0 && i < e.setIndex(first) {
			first = p.Set
		}
	}

	return first
}

// SetOf returns the dataset's set of a slug.
func (e *Engine) SetOf(slug string) (sets.Set, bool) {
	i := e.setIndex(slug)
	if i < 0 {
		return sets.Set{}, false
	}

	return e.sets[i], true
}

// maxLimit is the largest limit:N.
const maxLimit = 100000

// limitOf returns N of a limit:N directive, or 0 without one. N must be a
// whole number from 1.
func limitOf(q *query.Query) (int, error) {
	for _, d := range slices.Backward(q.Directives) {
		if d.Name != DirLimit {
			continue
		}

		n, err := strconv.Atoi(d.Value)
		if err != nil || n < 1 || n > maxLimit {
			return 0, &query.Error{
				Pos: d.Pos, Msg: "limit takes a whole number from 1, for example limit:10",
			}
		}

		return n, nil
	}

	return 0, nil
}
