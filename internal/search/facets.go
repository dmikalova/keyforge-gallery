package search

import (
	"cmp"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/dmikalova/keyforge-data/card"
	"github.com/dmikalova/keyforge-data/cardquery"
	"github.com/dmikalova/keyforge-data/derive"
	"github.com/dmikalova/keyforge-data/sets"
)

// Count is one value of a facet and the number of results with it.
type Count struct {
	// Value is the query value, for example "brobnar" or "GR".
	Value string
	// Label is the text to show, for example "Brobnar" or "GR".
	Label string
	N     int
	// Field is the full name of the facet field, for example "house".
	Field string
	// Term is the query term that selects the value, for example "h:brobnar".
	Term string
	// Key names the icon of the value: the house, type, set, keyword, or
	// ability slug, or the rarity. It is empty for a value without an icon.
	Key string
}

// Facets count the results by field.
type Facets struct {
	Houses   []Count
	Types    []Count
	Rarities []Count
	Sets     []Count
	// Power and Armor are histograms in numeric order. Power X is last.
	Power []Count
	Armor []Count
	// Aember counts the cards by bonus aember, in numeric order.
	Aember []Count
	// Keywords, Abilities, Traits, and Counters count the cards that have
	// each value, most first.
	Keywords  []Count
	Abilities []Count
	Traits    []Count
	Counters  []Count
	// Flags count the cards that have each "is:" flag, most first.
	Flags []Count
	// Enhance counts the cards that have each enhance icon: the icons
	// (aember, capture, damage, draw, discard), then the houses.
	Enhance []Count
	// Artists count the cards that have a printing by each artist, most
	// first. It is empty while the dataset has no artists.
	Artists []Count
}

// tally holds the counts of the facets while count reads the results.
type tally struct {
	houses, types, rarities, sets, power, armor, aember  map[string]int
	keywords, abilities, traits, artists, flags, enhance map[string]int
	counters                                             map[string]int
}

func newTally() *tally {
	return &tally{
		houses: map[string]int{}, types: map[string]int{}, rarities: map[string]int{},
		sets: map[string]int{}, power: map[string]int{}, armor: map[string]int{},
		aember: map[string]int{}, keywords: map[string]int{}, abilities: map[string]int{},
		traits: map[string]int{}, artists: map[string]int{}, flags: map[string]int{},
		enhance: map[string]int{}, counters: map[string]int{},
	}
}

// card counts the printing values of a card one time: each set, artist,
// rarity, house, and flag that one of its printings has.
func (t *tally) card(e *Engine, c *card.Card) {
	for _, code := range e.setCodes(c) {
		t.sets[code]++
	}

	for _, a := range cardArtists(c) {
		t.artists[a]++
	}

	// artist:none matches a card with a printing without an artist, so the
	// artist counts add up while some sets have no artists yet.
	if slices.ContainsFunc(c.Printings, func(p card.Printing) bool { return p.Artist == "" }) {
		t.artists[ArtistNone]++
	}

	for _, r := range cardRarities(c) {
		t.rarities[r]++
	}

	for _, h := range cardHouses(c) {
		t.houses[h]++
	}

	// A flag term matches a card if one of its printings has the flag.
	for _, fl := range e.flagTests {
		if fl.Test(e.entryOf[c]) {
			t.flags[fl.Name]++
		}
	}
}

// printing counts the printing values of one result of unique:prints: its
// set, artist, rarity, house, and flags.
func (t *tally) printing(e *Engine, it Item) {
	p := it.Printing
	t.sets[it.Set.Code]++
	if r := ShownRarity(it.Card, p); r != "" {
		t.rarities[r]++
	}
	for _, h := range []string{ParentHouse(PrintHouse(it.Card, p))} {
		t.houses[h]++
	}

	if p.Artist == "" {
		t.artists[ArtistNone]++
	} else {
		t.artists[p.Artist]++
	}

	one := &Entry{
		Card:      it.Card,
		Printings: []*card.Printing{p},
		FirstSet:  e.entryOf[it.Card].FirstSet,
	}
	for _, fl := range e.flagTests {
		if fl.Test(one) {
			t.flags[fl.Name]++
		}
	}
}

// item counts the card values of one result.
func (t *tally) item(it Item) {
	c := it.Card
	t.types[cardquery.TypeOf(c)]++

	for k := range c.Keywords {
		t.keywords[k]++
	}

	for _, a := range c.Abilities {
		t.abilities[a]++
	}

	for _, tr := range c.Traits {
		t.traits[tr]++
	}

	for _, co := range c.Counters {
		t.counters[co]++
	}

	for k := range c.Enhance {
		t.enhance[k]++
	}

	t.aember[strconv.Itoa(c.Aember)]++

	if p := c.Power; p != nil {
		t.power[p.String()]++
		t.armor[strconv.Itoa(c.Armor)]++
	}
}

// count counts the results by facet value. A count is the number of
// results that a click on the value finds. A printing term (set, rarity,
// artist, a printing flag) matches a card if one of its printings matches,
// so the printing facets count each card one time for each value that one
// of its printings has. The house is a printing field too: a Redemption
// printing has its own house. With unique:prints each result is a
// printing, so the printing facets count each result by its own printing.
func (e *Engine) count(items []Item, prints bool) Facets {
	t := newTally()
	counted := map[*card.Card]bool{}

	for _, it := range items {
		switch {
		case prints:
			t.printing(e, it)
		case !counted[it.Card]:
			counted[it.Card] = true
			t.card(e, it.Card)
		}

		t.item(it)
	}

	// Without a named artist in the dataset, the artist facet has nothing
	// to choose: it is hidden. With artists, it stays, also when the
	// results have only "(no artist)", so art:none can be clicked off.
	if !e.hasArtists {
		clear(t.artists)
	}

	f := Facets{
		Houses: counts(t.houses, "h", e.labels.House, func(a, b string) int {
			return cmp.Or(cmp.Compare(bucketRank(a), bucketRank(b)), cmp.Compare(a, b))
		}),
		// The four card types come first, then the tide, the token creature,
		// the prophecy and the archon power, then the variant card types,
		// whatever their counts.
		Types: counts(t.types, "t", e.labels.Type, func(a, b string) int {
			return cmp.Or(cmp.Compare(typeRank(a), typeRank(b)), cmp.Compare(a, b))
		}),
		Rarities: counts(
			t.rarities,
			"r",
			func(s string) string { return s },
			func(a, b string) int {
				return cmp.Or(cmp.Compare(rarityRank(a), rarityRank(b)), cmp.Compare(a, b))
			},
		),
		// The sets are in set number order (the Master Vault expansion), which
		// is about the release order.
		Sets: counts(t.sets, "s", e.setLabel, func(a, b string) int {
			return cmp.Or(
				cmp.Compare(e.codeIndex(a), e.codeIndex(b)),
				cmp.Compare(a, b),
			)
		}),
		Power:     counts(t.power, "p", func(s string) string { return s }, compareNumbers),
		Armor:     counts(t.armor, "ar", func(s string) string { return s }, compareNumbers),
		Aember:    counts(t.aember, "a", func(s string) string { return s }, compareNumbers),
		Keywords:  counts(t.keywords, "k", e.labels.Keyword, byCount(t.keywords)),
		Abilities: counts(t.abilities, "ab", e.labels.Ability, byCount(t.abilities)),
		Traits:    counts(t.traits, "tr", traitLabel, byCount(t.traits)),
		Counters:  counts(t.counters, FieldCounter, traitLabel, byCount(t.counters)),
		Flags:     counts(t.flags, "is", e.labels.Flag, byCount(t.flags)),
		Enhance: counts(t.enhance, "en", e.labels.Enhance, func(a, b string) int {
			return cmp.Or(cmp.Compare(enhanceRank(a), enhanceRank(b)), cmp.Compare(a, b))
		}),
		Artists: counts(t.artists, "art", artistLabel, func(a, b string) int {
			return cmp.Or(compareBool(a == ArtistNone, b == ArtistNone), byCount(t.artists)(a, b))
		}),
	}

	for _, cs := range [][]Count{f.Houses, f.Types, f.Rarities, f.Enhance, f.Keywords, f.Abilities} {
		for i := range cs {
			cs[i].Key = cs[i].Value
		}
	}

	for i := range f.Sets {
		if j := e.codeIndex(f.Sets[i].Value); j < len(e.sets) {
			f.Sets[i].Key = e.sets[j].Slug
		}
	}

	return f
}

func counts(
	m map[string]int,
	field string,
	label func(string) string,
	order func(a, b string) int,
) []Count {
	keys := slices.SortedFunc(maps.Keys(m), order)
	out := make([]Count, len(keys))

	// A count field reads ":" as "that count or more", so its rows use "="
	// to select one value.
	op := ":"
	if field == "a" {
		op = "="
	}

	for i, k := range keys {
		term := field + op + quote(k)

		out[i] = Count{Value: k, Label: label(k), N: m[k], Term: term, Field: facetFields[field]}
	}

	return out
}

// compareNumbers orders numbers numerically, with other values (X) last.
func compareNumbers(a, b string) int {
	na, ea := strconv.Atoi(a)
	nb, eb := strconv.Atoi(b)

	return cmp.Or(compareBool(ea != nil, eb != nil), cmp.Compare(na, nb), cmp.Compare(a, b))
}

// houseBucket returns the house facet bucket of a card: its house, or
// HouseNone for every card without a house (anomalies,
// houseless kinds, and reference cards). The facet shows that bucket as
// "Other", and `house:none` selects the same cards. The group field and
// is:houseless or is:reference select one part of it.
func houseBucket(c *card.Card) string {
	if c.House != "" {
		return c.House
	}

	return HouseNone
}

// bucketRank puts the Master Vault houses first, then Darkness, and the
// bucket Other last.
func bucketRank(b string) int {
	switch b {
	case HouseNone:
		return 2
	case HouseDarkness:
		return 1
	default:
		return 0
	}
}

// codeIndex returns the position of the set with the code, or the end.
func (e *Engine) codeIndex(code string) int {
	i := slices.IndexFunc(e.sets, func(s sets.Set) bool { return s.Code == code })
	if i < 0 {
		return len(e.sets)
	}

	return i
}

// quote puts a value in quotes if it has a space or a quote.
func quote(v string) string {
	if strings.ContainsAny(v, " \"()") {
		return `"` + strings.ReplaceAll(v, `"`, "") + `"`
	}

	return v
}

// AddTerm returns the query with a term added at the end.
func AddTerm(q, term string) string {
	q = strings.TrimSpace(q)
	if q == "" {
		return term
	}

	return q + " " + term
}

// randomTerm finds a plain sort:random term.
var randomTerm = regexp.MustCompile(`(?i)(?:^|\s)sort:random(?:\s|$)`)

// WithSeed returns the query with a seed for its sort:random: it writes
// sort:random(N), or adds seed:N when it does not find the term.
func WithSeed(q string, seed uint64) string {
	n := strconv.FormatUint(seed, 10)

	loc := randomTerm.FindStringIndex(q)
	if loc == nil {
		return AddTerm(q, DirSeed+":"+n)
	}

	end := loc[0] + strings.Index(strings.ToLower(q[loc[0]:]), "sort:random") + len("sort:random")

	return q[:end] + "(" + n + ")" + q[end:]
}

// byCount orders the values by count, most first, then by name.
func byCount(m map[string]int) func(a, b string) int {
	return func(a, b string) int {
		return cmp.Or(cmp.Compare(m[b], m[a]), cmp.Compare(a, b))
	}
}

func keywordLabel(k string) string {
	return capitalize(strings.ReplaceAll(k, "-", " "))
}

func traitLabel(t string) string {
	return capitalize(t)
}

func capitalize(s string) string {
	if s == "" {
		return s
	}

	return strings.ToUpper(s[:1]) + s[1:]
}

// setCodes returns the codes of the sets that a card has a printing in, one
// time each.
func (e *Engine) setCodes(c *card.Card) []string {
	var out []string

	for _, p := range c.Printings {
		code := p.Set
		if s, ok := e.SetOf(p.Set); ok {
			code = s.Code
		}

		if !slices.Contains(out, code) {
			out = append(out, code)
		}
	}

	return out
}

// setLabel returns the full name of the set with the code, or the code.
func (e *Engine) setLabel(code string) string {
	if j := e.codeIndex(code); j < len(e.sets) {
		return e.sets[j].Name
	}

	return code
}

// facetFields maps the alias of each facet field to its full name.
var facetFields = map[string]string{
	"h": "house", "t": "type", "r": "rarity", "s": "set", "p": "power", "ar": "armor",
	"a": FieldAmber, "k": "keyword", "ab": "ability", "tr": "trait", "art": "artist",
	"is": "is", "en": "enhance", FieldCounter: FieldCounter,
}

// cardArtists returns the artists of a card's printings, one time each,
// without the empty artist.
func cardArtists(c *card.Card) []string {
	var out []string

	for _, p := range c.Printings {
		if p.Artist != "" && !slices.Contains(out, p.Artist) {
			out = append(out, p.Artist)
		}
	}

	return out
}

// cardRarities returns the shown rarities of a card's printings, one time
// each.
func cardRarities(c *card.Card) []string {
	var out []string

	for i := range c.Printings {
		if r := ShownRarity(c, &c.Printings[i]); r != "" && !slices.Contains(out, r) {
			out = append(out, r)
		}
	}

	return out
}

// cardHouses returns the houses of a card's printings, one time each: the
// card's house, and the house of a printing in another house (Redemption).
func cardHouses(c *card.Card) []string {
	var out []string

	for i := range c.Printings {
		for _, h := range []string{ParentHouse(PrintHouse(c, &c.Printings[i]))} {
			if !slices.Contains(out, h) {
				out = append(out, h)
			}
		}
	}

	if len(out) == 0 {
		out = append(out, houseBucket(c))
	}

	return out
}

// artistNoneLabel is the facet label of the printings without an artist.
const artistNoneLabel = "(no artist)"

// artistLabel returns the facet label of an artist value.
func artistLabel(a string) string {
	if a == ArtistNone {
		return artistNoneLabel
	}

	return a
}

// enhanceRank puts the enhance icons first, in the order of the card frame
// (derive.EnhanceIcons), and the houses after them.
func enhanceRank(k string) int {
	if i := slices.Index(derive.EnhanceIcons, k); i >= 0 {
		return i
	}

	return len(derive.EnhanceIcons)
}

// Zeroed returns the facets with every count set to 0. A query without
// results shows the values of all the cards with no results, so the reader
// can still see and change the filters.
func (f Facets) Zeroed() Facets {
	zero := func(cs []Count) []Count {
		out := slices.Clone(cs)
		for i := range out {
			out[i].N = 0
		}

		return out
	}

	return Facets{
		Houses: zero(f.Houses), Types: zero(f.Types), Rarities: zero(f.Rarities),
		Sets: zero(f.Sets), Power: zero(f.Power), Armor: zero(f.Armor),
		Aember: zero(f.Aember), Keywords: zero(f.Keywords), Abilities: zero(f.Abilities),
		Traits: zero(f.Traits), Counters: zero(f.Counters), Flags: zero(f.Flags),
		Enhance: zero(f.Enhance),
		Artists: zero(f.Artists),
	}
}

// typeRank puts the Master Vault card types first, then the types of the
// cards outside the 36 cards of a deck in the order of their first set, then
// the types of the variant cards.
func typeRank(t string) int {
	if i := slices.Index(cardquery.ExtraTypes, t); i >= 0 {
		return 1 + i
	}

	if t == TypeCommunity || slices.Contains(card.VaultAssaultTypes, t) {
		return 1 + len(cardquery.ExtraTypes)
	}

	return 0
}
