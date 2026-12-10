package web

import (
	"cmp"
	"encoding/json"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/dmikalova/keyforge-data/card"
	"github.com/dmikalova/keyforge-data/derive"
	"github.com/dmikalova/keyforge-ui/cardview"

	"github.com/dmikalova/keyforge-gallery/internal/catalog"
	"github.com/dmikalova/keyforge-gallery/internal/search"
)

// BatchSize is the number of results in one batch (ADR 0002).
const BatchSize = 60

// Tile is one result in the grid.
type Tile struct {
	Title string
	// Image is the absolute image URL. It can be empty.
	Image string
	// Caption is the set code and the number, for example "GR #239".
	Caption string
	// ID is the card ID, and Print is the index of the shown printing in the
	// card's printings. A click opens the card view with them.
	ID    string
	Print int
	// Index is the place of the tile in the results, from 0. The page keeps
	// the index of the top tile in the URL, so a reload comes back to it.
	Index int
}

// ErrorView is a query parse error.
type ErrorView struct {
	Msg     string
	Suggest string
	// Before, At, and After are the query split at the error.
	Before, At, After string
}

// FacetGroup is one facet with the links that add or remove its terms.
type FacetGroup struct {
	Name string
	// Icon is the icon next to the heading, or the zero Icon.
	Icon   Icon
	Counts []FacetLink
	// More are the values after the first ones. The page shows them in a
	// closed list.
	More []FacetLink
	// Sort is the default order of the values in the page: "natural" (the
	// server order: houses by name, sets by set number, numbers) or "count".
	// search.js lets the user change it.
	Sort string
}

// FacetLink is one facet value.
type FacetLink struct {
	Label string
	N     int
	// URL is the page of the query with the term toggled: added, or removed
	// if the query has it.
	URL string
	// Term is the query term of the value.
	Term string
	// Active is true if a top-level filter of the query selects the value,
	// in any spelling.
	Active bool
	// Excluded is true if a top-level negated filter excludes the value.
	Excluded bool
	// Percent is the bar width: the count as a part of the largest count.
	Percent int
	// Icon is the icon of the value, or the zero Icon.
	Icon Icon
	// Order is the place of the value in the server order of its facet.
	Order int
	// Last keeps the value at the end of its facet in every sort order.
	Last bool
}

// Results is the part of the search page that a new query replaces: the
// count, the facets, and the first tiles, or the parse error.
type Results struct {
	Err   *ErrorView
	Count int
	// Total is the number of results before limit:N.
	Total  int
	Facets []FacetGroup
	// Sort is the sort panel: one row for each sort key.
	Sort  []SortLink
	Tiles []Tile
	// Next is the URL of the next batch, or empty.
	Next string
	// Landing is the heading of a browse page, or nil. A new query drops it.
	Landing *Landing
}

// Landing is a browse page: the cards of one house, set, type, or rarity
// at a fixed path, such as /house/dis. It shows the results of one term.
// Search engines index it: it has its own title, h1, and canonical link.
type Landing struct {
	// Path is the canonical path, such as "/house/dis".
	Path string
	// Heading is the h1 and the start of the title, such as "Dis cards".
	Heading string
	// Description is the meta description.
	Description string
	// Intro is the line under the heading: the count, and the sets or the
	// houses of the cards.
	Intro string
}

// PageView is the search page.
type PageView struct {
	// Query is the query text in the search bar.
	Query string
	Results
	// Missing is true when the card dataset is not published yet.
	Missing bool
	// Complete is the JSON of the search bar completions.
	Complete string
	// Card is the card view that the page opens, from the URL (card=ID),
	// or nil.
	Card *CardView
	// Meta is the link preview of the page, or nil for the default one.
	Meta *PageMeta
	// Feedback is true when the feedback form can send.
	Feedback bool
	// Collage is the absolute URL of the link preview image of the page: a
	// collage of cards (/og.jpg), or empty.
	Collage string
	// CollageAlt describes the Collage image. The default is a collage of
	// cards.
	CollageAlt string
	// Example is the one-term query that the empty search bar shows as a
	// hint. The server picks one at random for each page load.
	Example string
	// Path is the canonical path of a page that is not the search page,
	// such as "/syntax".
	Path string
	// Lang is the language of the page. The zero Lang is English without
	// the Language dialog.
	Lang Lang
}

// Signals returns the Datastar signals of the page: the query text.
func (v PageView) Signals() string {
	return SignalsJSON(v.Query)
}

// SignalsJSON returns the Datastar signals object of the search bar.
func SignalsJSON(q string) string {
	b, err := json.Marshal(map[string]any{"q": q})
	if err != nil {
		return "{}"
	}

	return string(b)
}

// NewTiles makes the tiles of the items. The first item has the index
// start.
func NewTiles(items []search.Item, start int) []Tile {
	out := make([]Tile, len(items))

	for i, it := range items {
		out[i] = Tile{
			ID:      it.Card.ID,
			Print:   printIndex(it.Card, it.Printing),
			Title:   it.Card.Title,
			Image:   catalog.ImageURL(it.Printing.Image),
			Caption: printLabel(it.Set.Code, it.Printing.Number),
			Index:   start + i,
		}
	}

	return out
}

func printIndex(c *card.Card, p *card.Printing) int {
	for i := range c.Printings {
		if &c.Printings[i] == p {
			return i
		}
	}

	return 0
}

// SearchURL returns the page URL of a query.
func SearchURL(q string) string {
	if q == "" {
		return "/"
	}

	return "/?q=" + url.QueryEscape(q)
}

// JSONURL returns the export URL of a query.
func JSONURL(q string) string {
	return "/api/cards?q=" + url.QueryEscape(q)
}

// BatchURL returns the URL of the batch at the offset, or empty if the
// offset is past the end.
func BatchURL(q string, offset, total int) string {
	if offset >= total {
		return ""
	}

	return "/batch?q=" + url.QueryEscape(q) + "&offset=" + strconv.Itoa(offset)
}

// facetTop is the number of values that a long facet shows before "more".
const facetTop = 12

// sidebarHidden are the facet values that the sidebar leaves out while the
// query does not use them: the types and the sets of the variant cards. A
// search still finds them, such as t:boon or s:com25.
var sidebarHidden = map[string][]string{
	"type": {search.TypeCommunity, "boon", "title"},
	"set":  {search.SetCommunity2025, search.SetCommunity2026, search.SetVaultAssault},
}

// sidebarSolo are the facet values that the sidebar leaves out while the
// query does not use them and other values have results too. The Darkness
// house has only the Certain Darkness cards, so a row on every page is
// noise. It shows when the results are all Darkness cards, such as s:cd.
var sidebarSolo = map[string][]string{"house": {search.HouseDarkness}}

// NewFacets makes the facet groups of a result. Each link toggles its term
// in the query.
func NewFacets(e *search.Engine, q string, f search.Facets) []FacetGroup {
	filters := e.Filters(q)

	excluded := filters.Excluded()

	group := func(name, field string, counts []search.Count, long bool) FacetGroup {
		// An excluded value has no results, so it gets a row with a count
		// of 0. The row shows the exclusion, and a click removes it.
		for _, x := range excluded {
			if x.Field == field && !slices.ContainsFunc(counts, func(c search.Count) bool {
				return strings.EqualFold(c.Value, x.Value)
			}) {
				counts = append(counts, e.ZeroCount(x.Field, x.Value))
			}
		}

		g := FacetGroup{Name: name, Icon: StatIcon(name), Sort: facetSort(field)}
		top := 0

		for _, c := range counts {
			top = max(top, c.N)
		}

		for i, c := range counts {
			state, without := filters.State(c.Field, c.Value)
			if state == search.StateNone && slices.Contains(sidebarHidden[field], c.Key) {
				continue
			}

			if state == search.StateNone && len(counts) > 1 &&
				slices.Contains(sidebarSolo[field], c.Key) {
				continue
			}

			l := FacetLink{
				Label:    c.Label,
				N:        c.N,
				Term:     c.Term,
				Active:   state == search.StateActive,
				Excluded: state == search.StateExcluded,
				URL:      SearchURL(e.Toggle(q, c.Term)),
				Percent:  c.N * 100 / max(top, 1),
				Icon:     facetIcon(name, c.Key, c.Label),
				Order:    i,
				Last:     field == search.FieldArtist && c.Value == search.ArtistNone,
			}
			if state != search.StateNone {
				l.URL = SearchURL(without)
			}

			if long && i >= facetTop && !l.Active && !l.Excluded {
				g.More = append(g.More, l)
			} else {
				g.Counts = append(g.Counts, l)
			}
		}

		blankIcons(g.Counts)
		blankIcons(g.More)

		return g
	}

	var out []FacetGroup

	for _, g := range []FacetGroup{
		group("House", "house", f.Houses, false),
		group("Type", "type", f.Types, false),
		group("Rarity", "rarity", f.Rarities, false),
		group("Set", "set", f.Sets, false),
		group("Power", "power", f.Power, false),
		group("Armor", "armor", f.Armor, false),
		group("Æmber", "aember", f.Aember, false),
		group("Enhance", "enhance", f.Enhance, false),
		group("Keyword", "keyword", f.Keywords, false),
		group("Ability", "ability", f.Abilities, false),
		group("Flags", "is", f.Flags, false),
		group("Trait", "trait", f.Traits, true),
		group("Artist", "artist", f.Artists, true),
	} {
		if len(g.Counts) > 0 {
			out = append(out, g)
		}
	}

	return out
}

// CardView is the zoomed card: the image and every field of the card, in
// the shared card view of keyforge-ui (cardview.Card). House, Type, and the
// other values are filters: a click adds the value's term to the query
// (Field.Term).
type CardView struct {
	cardview.Card
	// LocalText is the translated card text of the shown printing, for the
	// link preview, or "" for English.
	LocalText string
	// LocalFlavor is the translated flavor text of the shown printing, or
	// "" for English.
	LocalFlavor string
	// LocalTraits are the translated traits of the card, or nil.
	LocalTraits []string
	// States are how the query uses the values, by term (Mark). A term
	// that is not in the map is not in the query.
	States map[string]search.FilterState
	// DecksURL is the decks search for the decks with the card, or "" for a
	// card that no deck has, such as a prophecy or a reference card.
	DecksURL string
}

// Field is one labeled value of the card view. In the card view, a click on
// a value with a term toggles that term in the query, and the card view's
// States say how the query uses it. Href is the browse page of the value
// (/house/dis), or empty: a value with a browse page is a link to it, so a
// crawler finds the page. A click still toggles the term.
type Field = cardview.Value

// PrintView is one printing in the card view.
type PrintView = cardview.Print

// RelatedView is one thread of related cards in the card view.
type RelatedView = cardview.Thread

// RelatedCard is a card in a thread. A click opens it in the card view.
type RelatedCard = cardview.Ref

// SetRow is one row of the set list of the card view.
type SetRow = cardview.SetRow

// State returns how the query uses the term of a value.
func (v CardView) State(f Field) search.FilterState {
	return v.States[f.Term]
}

// Rows returns the rows of the set list: one row for each set and number.
// The printings of one card in several houses of one set (Dark Æmber
// Vault) share a row, with a house button for each.
func (v CardView) Rows() []SetRow {
	return cardview.SetRows(v.Prints, v.Print)
}

// Lookup finds a card by ID for the card view. It returns nil for an
// unknown ID.
type Lookup func(id string) *card.Card

// SetNames gives the code and the full name of a set slug, for example "WoE"
// and "Winds of Exchange".
type SetNames func(slug string) (code, name string)

// NewCardView makes the card view. setNames gives the code and the full name
// of a set, and find gives the other cards of the mentions and the threads.
// The set list spells out the set names.
func NewCardView(
	c *card.Card, shown int, labels search.Labels, setNames SetNames, find Lookup,
) CardView {
	v := CardView{
		ID:    c.ID,
		Title: c.Title,
		House: Field{
			// A Mars faction (Elders) shows as Mars.
			Label: "House", Value: labels.House(search.ParentHouse(search.HouseOf(c))),
			Icon: HouseIcon(houseIconKey(c), labels.House(search.ParentHouse(search.HouseOf(c)))),
			Term: search.FieldTerm("house", search.ParentHouse(search.HouseOf(c))),
		},
		Type:     typeField(c, labels),
		Keywords: keywordFields(c.Keywords, labels),
		Enhance:  enhanceFields(c.Enhance, labels),
		Print:    shown}

	if inDecks(c) {
		v.DecksURL = DecksURL(c.Title)
	}

	for _, t := range c.Traits {
		v.Traits = append(v.Traits, Field{Value: capitalize(t), Term: search.FieldTerm("trait", t)})
	}

	for _, a := range c.Abilities {
		v.Abilities = append(v.Abilities, Field{
			Value: labels.Ability(a), Term: search.FieldTerm("ability", a),
		})
	}

	for _, f := range c.Flags {
		v.Flags = append(v.Flags, Field{Value: labels.Flag(f), Term: "is:" + f})
	}

	for _, n := range c.Notes {
		v.Notes = append(v.Notes, n.Text)
	}

	if c.Power != nil {
		power := "power=" + strconv.Itoa(c.Power.N)
		if c.Power.X {
			power = "power:x"
		}

		v.Stats = append(
			v.Stats,
			Field{Label: "Power", Value: c.Power.String(), Badge: "power", Term: power},
			Field{
				Label: "Armor", Value: strconv.Itoa(c.Armor), Badge: "armor",
				Term: "armor=" + strconv.Itoa(c.Armor),
			},
		)
	}

	if c.Aember > 0 {
		v.Stats = append(v.Stats, Field{
			Label: "Æmber", Value: strconv.Itoa(c.Aember), Icon: StatIcon("Æmber"),
			Term: "aember=" + strconv.Itoa(c.Aember),
		})
	}

	text := textLines(c.Text, c)

	for i, p := range c.Printings {
		code, name := setNames(p.Set)
		v.Prints = append(v.Prints, PrintView{
			Index:   i,
			Label:   printLabel(code, p.Number),
			Full:    name + " #" + p.Number,
			Name:    name + " #" + p.Number,
			SetIcon: SetIcon(p.Set, name),
			Image:   catalog.ImageURL(p.Image),
			Flavor:  flavorLines(p.Flavor, c),
			Text:    text,
			Changed: p.Text != "",
			Diff:    DiffParts(search.PlainText(c.Text), search.PlainText(c.Text)),
			Set: Field{
				Value: name, Icon: SetIcon(p.Set, name),
				Term: search.FieldTerm("set", p.Set),
			},
		})

		if p.Text != "" {
			v.Prints[i].Text = textLines(p.Text, c)
			v.Prints[i].Diff = DiffParts(search.PlainText(p.Text), search.PlainText(c.Text))
		}

		if p.House != "" {
			// A printing in a faction of the card's house (Elders for a Mars
			// card) names the faction in the tooltip only: it is Mars.
			if search.ParentHouse(p.House) != search.ParentHouse(search.HouseOf(c)) {
				v.Prints[i].HouseIcon = HouseIcon(p.House, labels.House(p.House))
			}

			v.Prints[i].Name += " · " + labels.House(p.House)
		}

		if from := artFrom(c, p); from != "" {
			v.Prints[i].ArtFrom, _ = setNames(from)
			v.Prints[i].Name += " · Maverick: art from " + v.Prints[i].ArtFrom
		}

		if p.Artist != "" {
			v.Prints[i].Artist = Field{Value: p.Artist, Term: ArtistTerm(p.Artist)}
		}

		for _, e := range p.Errors {
			v.Prints[i].Errors = append(v.Prints[i].Errors, capitalize(e))
		}

		r := printRarity(c, p)
		if !slices.ContainsFunc(
			v.Rarities,
			func(f Field) bool { return f.Value == rarityLabel(r) },
		) {
			v.Rarities = append(v.Rarities, Field{
				Label: "Rarity", Value: rarityLabel(r), Icon: RarityIcon(r),
				Term: search.FieldTerm("rarity", strings.ToLower(p.Rarity)),
			})
		}
	}

	v.Related = relatedViews(c, find)

	return v
}

// keywordFields returns the keywords as filters. A keyword with a number,
// such as assault 3, selects that number: keyword:assault=3.
func keywordFields(m map[string]int, labels search.Labels) []Field {
	var out []Field

	for _, k := range slices.Sorted(maps.Keys(m)) {
		f := Field{Value: labels.Keyword(k), Term: "keyword:" + k}
		if m[k] > 0 {
			f.Value += " " + strconv.Itoa(m[k])
			f.Term += "=" + strconv.Itoa(m[k])
		}

		out = append(out, f)
	}

	return out
}

// enhanceFields returns the enhance icons as filters with their icons:
// enhance:aember=2. The bonus icons come first, then the houses.
func enhanceFields(m map[string]int, labels search.Labels) []Field {
	var out []Field

	rank := func(k string) int {
		if i := slices.Index(derive.EnhanceIcons, k); i >= 0 {
			return i
		}

		return len(derive.EnhanceIcons)
	}

	keys := slices.SortedFunc(maps.Keys(m), func(a, b string) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(a, b))
	})

	for _, k := range keys {
		out = append(out, Field{
			Value: labels.Enhance(k) + " ×" + strconv.Itoa(m[k]),
			Icon:  EnhanceIcon(k, labels.Enhance(k)),
			Term:  "enhance:" + k + "=" + strconv.Itoa(m[k]),
		})
	}

	return out
}

// Mark sets the state of each value from the query's filters.
func (v *CardView) Mark(f *search.Filters) {
	v.States = map[string]search.FilterState{}
	mark := func(fs ...Field) {
		for _, x := range fs {
			if x.Term != "" {
				if st := f.TermState(x.Term); st != search.StateNone {
					v.States[x.Term] = st
				}
			}
		}
	}

	mark(v.House, v.Type)

	for _, fs := range [][]Field{v.Traits, v.Stats, v.Keywords, v.Abilities, v.Enhance, v.Flags, v.Rarities} {
		mark(fs...)
	}

	for i := range v.Prints {
		mark(v.Prints[i].Set, v.Prints[i].Artist)
	}
}

func capitalize(s string) string {
	if s == "" {
		return s
	}

	return strings.ToUpper(s[:1]) + s[1:]
}

// syntaxField is one row of the field table on the syntax page.
type syntaxField struct {
	Name, Alias, Example, Notes string
}

var syntaxFields = []syntaxField{
	{
		"name",
		"n",
		"n:anthony",
		"Part of the name. Spaces and punctuation do not matter. Also matches the aliases.",
	},
	{"text", "x", `x:"steal 2"`, "The card text."},
	{"flavor", "fl", "fl:smash", "The flavor text."},
	{"house", "h", "h:staralliance", "h:none gives the cards without a house."},
	{"set", "s", "s:gr", "The set code, slug, or name."},
	{"first", "", "first:gr", "The set of the card's first printing."},
	{"type", "t", "t:artifact", ""},
	{"rarity", "r", "r:rare", ""},
	{"keyword", "k", "k:assault>=2", "A keyword, with an optional number."},
	{
		"ability", "ab", "ab:reap,fight",
		"An ability trigger: play, reap, fight, action, omni, destroyed, beforefight, " +
			"leavesplay, scrap. After Fight counts as fight, and After Reap as reap.",
	},
	{"trait", "tr", "tr:giant", ""},
	{
		"packet", "", "packet:bot-team",
		"A Menagerie packet: the cards of its rules. Case, spaces, and punctuation do not " +
			"matter: packet:\"Bot Team\" is the same. is:packet gives the cards of any packet.",
	},
	{"number", "#", "#001", "The collector number. #S01 works too."},
	{"power", "p", "p:x", "p:x gives the cards with X power."},
	{"armor", "ar", "ar>=1", ""},
	{"aember", "a", "a>=2", "The bonus aember."},
	{"enhance", "en", "en:capture>=1", "The Enhance icons, in total or by icon."},
	{
		"note",
		"",
		"note:maverick",
		"The notes of a card about its decks. is:note gives the cards with a note.",
	},
	{
		"artist", "art", "art:fabio",
		"The artist of a printing. Accents do not matter: art:fabio finds Fábio Perez. " +
			"artist:none gives the printings without an artist.",
	},
	{
		"language", "lang", "lang:ru",
		"The languages of a printing on Master Vault: a translated title, text or image. " +
			"lang:ru gives the cards with a Russian image, also without Russian text.",
	},
}

// PageTitle returns the page title of a query.
func PageTitle(q string) string {
	if q == "" {
		return "KeyForge card gallery"
	}

	return q + " · KeyForge card gallery"
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}

	return many
}

// QueryEscape escapes a query for a URL.
func QueryEscape(q string) string {
	return url.QueryEscape(q)
}

// action returns a Datastar expression that sends an operation to the
// results endpoint.
func action(op string, params ...string) string {
	var u strings.Builder
	u.WriteString("/results?op=" + op)
	for i := 0; i+1 < len(params); i += 2 {
		u.WriteString("&" + params[i] + "=" + url.QueryEscape(params[i+1]))
	}

	return "@get('" + u.String() + "')"
}

// MaxRestore is the most tiles that a page renders to come back to a place
// in the results.
const MaxRestore = 6000

// FirstCount returns the number of tiles that the page renders first: one
// batch, or the batches up to the tile at the index at and one more batch.
// The extra batch lets the page scroll the tile to the top. The count is at
// most MaxRestore and at most the total.
func FirstCount(at, total int) int {
	n := BatchSize
	if at > 0 {
		n = min((at/BatchSize+2)*BatchSize, MaxRestore)
	}

	return min(n, total)
}

// examples are the one-term queries that the empty search bar shows as a
// hint, one at random on each page load.
var examples = []string{
	"house:dis", "h:brobnar", "power>=5", "p:x", "k:elusive", "k:assault>=2", "t:artifact",
	"tr:knight", "ab:reap", "a>=2", "ar>=1", "s:wc", "r:rare", "x:steal", "fl:smash",
	"en:capture>=1", "is:gigantic", "n:anthony",
}

// ExampleCount returns the number of example queries.
func ExampleCount() int { return len(examples) }

// Example returns one example query for the seed.
func Example(seed uint64) string {
	return examples[seed%uint64(len(examples))]
}

func toggleTitle(c FacetLink) string {
	switch {
	case c.Active:
		return "Remove the filter " + c.Label
	case c.Excluded:
		return "Remove the exclusion of " + c.Label
	}

	return "Add " + c.Term + " (Alt-click or long press to exclude)"
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

// printRarity returns the rarity icon name of a printing of c. An anomaly has
// the anomaly icon. A special skybeast or revenant has the rarity of its group,
// as on Master Vault. The rarity filters keep these cards under special.
func printRarity(c *card.Card, p card.Printing) string {
	if p.Anomaly {
		return "anomaly"
	}

	if g := c.Group; (g == "skybeast" || g == "revenant") &&
		strings.EqualFold(p.Rarity, "special") {
		return g
	}

	return p.Rarity
}

// blankIcons gives a blank icon to each value without an icon, if some
// values have one, so the labels line up.
func blankIcons(links []FacetLink) {
	if !slices.ContainsFunc(links, func(l FacetLink) bool { return l.Icon.URL != "" }) {
		return
	}

	for i := range links {
		if links[i].Icon.URL == "" {
			links[i].Icon.Blank = true
		}
	}
}

// rarityLabel returns the name of a rarity icon key: "anomaly" becomes
// "Anomaly".
func rarityLabel(r string) string {
	return capitalize(r)
}

// Thumb returns the image URL of a card's default printing: the newest
// printing that is not an anomaly, or the newest printing.
func Thumb(c *card.Card) string {
	for _, p := range slices.Backward(c.Printings) {
		if !p.Anomaly && !p.Maverick && p.House == "" && p.Image != "" {
			return catalog.ImageURL(p.Image)
		}
	}

	for _, p := range slices.Backward(c.Printings) {
		if !p.Anomaly && p.Image != "" {
			return catalog.ImageURL(p.Image)
		}
	}

	for _, p := range slices.Backward(c.Printings) {
		if p.Image != "" {
			return catalog.ImageURL(p.Image)
		}
	}

	return ""
}

// CardURL returns the page URL that opens the card view of a card.
func CardURL(id string) string {
	return "/?card=" + url.QueryEscape(id)
}

// CompleteJSON returns the completions as JSON for the page, with the house
// and the enhance icons of the values.
func CompleteJSON(c search.Completions) string {
	for i, f := range c.Fields {
		icon := map[string]func(string) Icon{
			"house":   func(v string) Icon { return HouseIcon(v, "") },
			"enhance": func(v string) Icon { return EnhanceIcon(v, "") },
		}[f.Name]
		if icon == nil {
			continue
		}

		c.Fields[i].Icons = map[string]search.CompleteIcon{}

		for _, v := range f.Values {
			if ic := icon(v); ic.URL != "" {
				c.Fields[i].Icons[v] = search.CompleteIcon{URL: ic.URL, Mask: ic.Mask}
			}
		}
	}

	b, err := json.Marshal(c)
	if err != nil {
		return "{}"
	}

	return string(b)
}

// flavorLines splits flavor text into lines, with the names of other cards
// as links.
func flavorLines(flavor string, c *card.Card) [][]TextPart {
	return cardview.FlavorLines(flavor, mentionsOf(c.Mentions), c.ID)
}

// mentionsOf returns the mentions of a card for the shared card view.
func mentionsOf(ms []card.Mention) []cardview.Mention {
	out := make([]cardview.Mention, len(ms))
	for i, m := range ms {
		out[i] = cardview.Mention{ID: m.ID, Title: m.Title}
	}

	return out
}

// commas writes a count with thousands separators: 1670 becomes "1,670".
func commas(n int) string {
	s := strconv.Itoa(n)
	if n < 0 {
		return "-" + commas(-n)
	}
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// ArtistTerm returns the query term for an artist: artist:"Fábio Perez".
func ArtistTerm(name string) string {
	return search.FieldArtist + `:"` + strings.ReplaceAll(name, `"`, "") + `"`
}

// filterAction is the Datastar action of a card view filter button. The
// script builds the URL: the term (negated for an Alt-click or a long
// press), the open card, and its shown printing.
const filterAction = "@get(window.kfsearch.filterURL(el, evt))"

// filterTitle is the tooltip of a card view filter button.
func filterTitle(f Field, st search.FilterState) string {
	switch st {
	case search.StateActive, search.StateExcluded:
		return "Remove " + f.Term
	case search.StateNone:
	}

	return "Add " + f.Term + " (Alt-click or long press to exclude)"
}

// PageMeta is the link preview of a page: the OpenGraph and Twitter tags.
type PageMeta struct {
	Title, Description string
	// Image is the absolute URL of the preview image, or empty.
	Image string
	// Path is the page's path, for og:url.
	Path string
}

// CardMeta returns the link preview of a card: the name, the card image of
// the shown printing, and readable text: house, type, and stats, then the
// card text. Power shows as "P 5" (or "P X"), and armor as "A 1" only when
// it is above 0. The preview has no flavor text.
func CardMeta(v CardView, c *card.Card) PageMeta {
	head := []string{v.House.Value, v.Type.Value}
	if c.Power != nil {
		head = append(head, "P "+c.Power.String())
	}

	if c.Armor > 0 {
		head = append(head, "A "+strconv.Itoa(c.Armor))
	}

	lines := []string{strings.Join(head, " · ")}

	text := search.PlainText(c.Text)
	if v.LocalText != "" {
		text = v.LocalText
	}

	for line := range strings.SplitSeq(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}

	if notes := strings.Join(v.Notes, " · "); notes != "" && len(notes) <= maxMetaNotes {
		lines = append(lines, notes)
	}

	return PageMeta{
		Title:       v.Title,
		Description: strings.Join(lines, "\n"),
		Image:       v.Current().Image,
		Path:        CardPageURL(c.ID),
	}
}

// maxMetaNotes is the longest notes line that a link preview shows. Longer
// notes stay in the card view.
const maxMetaNotes = 120

// CardPageURL returns the path of a card's own page, the link to share: a
// link preview shows the card.
func CardPageURL(id string) string {
	return "/card/" + url.PathEscape(id)
}

// textLines returns card text as lines of text parts: the triggers bold,
// the names of other cards as links, and the icon tokens as icons.
func textLines(text string, c *card.Card) [][]TextPart {
	return cardview.TextLines(text, mentionsOf(c.Mentions), c.ID)
}

// artFrom returns the set of the printing whose image a maverick printing
// shows: Master Vault has only maverick images of it, so keyforge-data
// gives it the image of the card's newest normal printing. It returns "" for
// a printing that is not a maverick or that keeps its own image.
func artFrom(c *card.Card, p card.Printing) string {
	if !p.Maverick || p.Image == "" {
		return ""
	}

	for _, o := range slices.Backward(c.Printings) {
		if !o.Maverick && o.Image == p.Image {
			return o.Set
		}
	}

	return ""
}

// relationRank is the precedence of a thread of related cards: a card that
// is in more than one thread shows only in the thread with the lowest rank.
// "Always together" comes first and "Mentioned by" last.
func relationRank(label string) int {
	switch label {
	case "Always together":
		return 0
	case "Sometimes with":
		return 2
	case "Mentioned by":
		return 3
	}

	return 1
}

// relatedViews returns the threads of related cards of the card view. Each
// card shows one time, in its thread of the highest precedence
// (relationRank). The dataset keeps every thread; only the view drops the
// repeats.
func relatedViews(c *card.Card, find Lookup) []RelatedView {
	best := map[string]int{}

	for _, rel := range c.Related {
		for _, id := range rel.Cards {
			if r, ok := best[id]; !ok || relationRank(rel.Label) < r {
				best[id] = relationRank(rel.Label)
			}
		}
	}

	var out []RelatedView

	shown := map[string]bool{}

	for _, rel := range c.Related {
		rv := RelatedView{Label: rel.Label}

		for _, id := range rel.Cards {
			if shown[id] || best[id] != relationRank(rel.Label) {
				continue
			}

			if o := find(id); o != nil && o.ID != c.ID {
				shown[id] = true
				rv.Cards = append(rv.Cards, RelatedCard{ID: o.ID, Title: o.Title, Image: Thumb(o)})
			}
		}

		if len(rv.Cards) > 0 {
			out = append(out, rv)
		}
	}

	return out
}

// facetSort returns the default order of a facet's values in the page.
// The houses (by name, Other last), the types, the sets (by set number), the
// numbers, the rarities, and the enhance icons keep the server order. The
// rest are by count.
func facetSort(field string) string {
	switch field {
	case "house", "type", "set", "power", "armor", "aember", "rarity", "enhance":
		return "natural"
	}

	return "count"
}

// SortLink is one chip of the sort panel. The chips build the sort list: a
// click on a chip that is not in the list adds its key at the end, a click
// on a key in the list turns it around, and a second click removes it.
type SortLink struct {
	Label string
	// Value is the sort value that a click writes, for example
	// "power,-rarity", or empty for the default order.
	Value string
	// URL is the page of the query with that sort.
	URL string
	// Active marks a key in the sort list, or "Default" without a sort.
	Active bool
	// Place is the place of the key in the sort list, from 1, or 0.
	Place int
	// Mode names the order icon of an active chip: "alpha", "ralpha",
	// "count", "rcount", or "natural" for the default order.
	Mode string
}

// sortLabels are the names of the sort keys in the sort panel.
var sortLabels = map[string]string{
	"name": "Name", "house": "House", "set": "Set", "type": "Type", "rarity": "Rarity",
	"power": "Power", "armor": "Armor", "aember": "Æmber", "enhance": "Enhance",
	"artist": "Artist",
}

// NewSortLinks makes the chips of the sort panel for the query: Default,
// then each key of search.SortKeys.
func NewSortLinks(e *search.Engine, q string) []SortLink {
	list := e.SortList(q)
	if len(list) == 1 && list[0].Name == search.SortRandom {
		// sort:random is not a list: a key replaces it, and no chip is on.
		list = []search.SortKey{}
	}

	out := []SortLink{{
		Label: "Default", URL: SearchURL(e.SetSort(q, "")),
		Active: len(e.SortList(q)) == 0, Mode: "natural",
	}}

	for _, k := range search.SortKeys {
		l := SortLink{Label: sortLabels[k]}
		next := slices.Clone(list)

		switch i := slices.IndexFunc(list, func(s search.SortKey) bool { return s.Name == k }); {
		case i < 0:
			next = append(next, search.SortKey{Name: k})
		case !list[i].Turned:
			next[i].Turned = true
			l.Active, l.Place = true, i+1
		default:
			next = slices.Delete(next, i, i+1)
			l.Active, l.Place = true, i+1
		}

		if l.Active {
			l.Mode = map[[2]bool]string{
				{true, false}: "count", {true, true}: "rcount",
				{false, false}: "alpha", {false, true}: "ralpha",
			}[[2]bool{search.IsNumberKey(k), list[l.Place-1].Turned}]
		}

		parts := make([]string, len(next))
		for j, s := range next {
			parts[j] = s.Name
			if s.Turned {
				parts[j] = "-" + s.Name
			}
		}

		l.Value = strings.Join(parts, ",")
		l.URL = SearchURL(e.SetSort(q, l.Value))
		out = append(out, l)
	}

	return out
}

// houseIconKey returns the house key of a card's icon: its house, or
// "reference" for a reference card, or "none" for another card without a
// house.
func houseIconKey(c *card.Card) string {
	if c.House == "" && c.HasFlag(search.FlagReference) {
		return "reference"
	}

	return search.ParentHouse(search.HouseOf(c))
}

// PacketViews are the sections of the Menagerie packets of the card c:
// the name, the description, and the other cards of each packet. byTitle
// finds a card by its title. A title that it does not find is left out.
func PacketViews(
	c *card.Card,
	ps []card.Packet,
	byTitle func(string) *card.Card,
) []cardview.Packet {
	out := make([]cardview.Packet, 0, len(ps))
	for _, p := range ps {
		v := cardview.Packet{Name: p.Name, Description: p.Description}

		for _, t := range search.PacketTitles(p) {
			if o := byTitle(t); o != nil && o.Title != c.Title {
				v.Cards = append(v.Cards, RelatedCard{ID: o.ID, Title: o.Title, Image: Thumb(o)})
			}
		}

		out = append(out, v)
	}

	return out
}

// typeField is the type of c: a reference card shows the kind of its group,
// such as "Prophecy" (cardview.TypeValue). The filter is the card type.
func typeField(c *card.Card, labels search.Labels) Field {
	f := cardview.TypeValue(c.Type, c.Group, labels.Type(c.Type))
	f.Label = "Type"
	f.Term = search.FieldTerm("type", strings.ToLower(c.Type))

	return f
}

// notDeckGroup is the card group (card.Card.Group) of the rules reference
// cards. No deck of Master Vault has them. The decks search finds the other
// cards outside the 36, such as the prophecies, the archon powers, the tide
// and the token creatures.
const notDeckGroup = "reference"

// inDecks reports whether a deck of Master Vault can have the card. A rules
// reference card, a variant card (Community, Vault Assault), and a Certain
// Darkness card are in no deck.
func inDecks(c *card.Card) bool {
	return c.Group != notDeckGroup && search.IsMasterVault(c)
}

// DecksOrigin is the decks site.
const DecksOrigin = "https://decks.keyforge.cards"

// DecksURL is the decks search for the decks with the card of the title: a
// card query with the exact name.
func DecksURL(title string) string {
	q := `card(name="` + strings.ReplaceAll(title, `"`, "") + `")`

	return DecksOrigin + "/?q=" + url.QueryEscape(q)
}

// AddVariant adds the facts of a variant card to the card view: the
// initiative, the ribbons, the writer, the QR link, the lore before the
// card text, and the skip ability in a box under the card text. It does
// nothing for a Master Vault card (nil).
func (v *CardView) AddVariant(x *search.Variant) {
	if x == nil {
		return
	}

	stat := func(label, value, href string) {
		if value != "" {
			v.Stats = append(v.Stats, Field{Label: label, Value: value, Href: href})
		}
	}

	if x.Initiative > 0 {
		stat("Initiative", strconv.Itoa(x.Initiative), "")
	}

	stat("Category", x.Category, "")
	stat("Detail", x.Detail, "")
	stat("Writer", x.Writer, "")
	stat("Link", linkLabel(x.Link), x.Link)

	if x.Skip != "" {
		skip := cardview.TextLines(x.Skip, nil, v.ID)
		skip[0] = slices.Concat([]TextPart{{Text: "Skip:", Bold: true}, {Text: " "}}, skip[0])

		for i := range v.Prints {
			v.Prints[i].After = skip
		}
	}

	if x.Lore == "" {
		return
	}

	var lore [][]TextPart
	if x.LoreEntry > 0 {
		lore = append(
			lore,
			[]TextPart{{Text: "Lore Entry #" + strconv.Itoa(x.LoreEntry), Bold: true}},
		)
	}

	for line := range strings.SplitSeq(x.Lore, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lore = append(lore, []TextPart{{Text: line}})
		}
	}

	for i := range v.Prints {
		v.Prints[i].Text = slices.Concat(lore, v.Prints[i].Text)
	}
}

// linkLabel returns the host and the path of a URL, without the scheme,
// "www." and the last slash: "https://www.example.com/" is "example.com".
func linkLabel(u string) string {
	s := strings.TrimPrefix(strings.TrimPrefix(u, "https://"), "http://")
	s = strings.TrimPrefix(s, "www.")

	return strings.TrimSuffix(s, "/")
}

// printLabel returns the set code and the number of a printing: "GR #239".
// A number that starts with the set code is the label alone: "VA04".
func printLabel(code, number string) string {
	if code != "" && strings.HasPrefix(number, code) {
		return number
	}

	return code + " #" + number
}
