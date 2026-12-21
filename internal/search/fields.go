package search

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/dmikalova/keyforge-data/card"
	"github.com/dmikalova/keyforge-data/cardquery"
	"github.com/dmikalova/keyforge-data/query"
	"github.com/dmikalova/keyforge-data/sets"
)

// Entry is a card with some of its printings: a card query item
// (cardquery.Item) with Printings. The query runs on entries. A printing
// field (set, rarity, number, flavor) matches if one of the entry's
// printings matches. A search uses an entry with all the printings, so a
// term matches a card if one of its printings matches. The printing that a
// result shows comes from entries with one printing each.
type Entry = cardquery.Item

// cardEntries returns an entry with all the printings of each card.
func cardEntries(cards []card.Card) []*Entry {
	out := make([]*Entry, len(cards))
	for i := range cards {
		c := &cards[i]
		en := &Entry{Card: c}

		for j := range c.Printings {
			en.Printings = append(en.Printings, &c.Printings[j])
		}

		out[i] = en
	}

	return out
}

// printingFields are the fields that test a printing, not the card.
var printingFields = []string{
	"set", "rarity", query.NumberField, "flavor", FieldArtist, "house", FieldLanguage,
}

// printingFlags are the flags that test a printing, not the card.
var printingFlags = []string{
	FlagAnomaly, FlagReprint, FlagErrata, FlagChanged, FlagMVError, FlagArchitect,
}

// The flags that every dataset has. The houseless kind labels come from the
// card data.
const (
	FlagAnomaly = "anomaly"
	FlagReprint = "reprint"
	// FlagErrata marks a printing whose card text differs from the card
	// text (card.Printing.Text): Master Vault changed the text of a reprint.
	FlagErrata = "errata"
	// FlagChanged is the old spelling of FlagErrata. Parse renames it.
	FlagChanged = "changed"
	// FlagMVError marks a printing with a Master Vault data error
	// (card.Printing.Errors), for example a blank art box.
	FlagMVError = "mverror"
	// FlagArchitect marks an Architects of the Crucible printing
	// (card.Printing.Architect).
	FlagArchitect     = cardquery.FlagArchitect
	FlagHouseless     = "houseless"
	FlagReference     = "reference"
	FlagTokenCreature = "tokencreature"
	FlagGigantic      = "gigantic"
	FlagEvilTwin      = "eviltwin"
	// FlagNote marks a card with a note (card.Note). It is the old
	// spelling of notes: without a text, so the site does not offer it.
	FlagNote = "note"
	// FlagPacket marks a card that is part of a Menagerie packet
	// (CardPackets).
	FlagPacket = "packet"
)

// hiddenFlags are the old flag spellings that the parser still reads, but
// that the site does not offer. The reference cards and the token creature
// are types now: is:prophecy is type:prophecy. An anomaly, a skybeast, a
// revenant and a mercenary are rarities: is:skybeast is rarity:skybeast.
var hiddenFlags = []string{
	FlagNote, FlagChanged, FlagReference, FlagTokenCreature,
	"thetide", "prophecy", "archonpower",
	FlagAnomaly, "skybeast", "revenant", "mercenary",
}

// The directives.
const (
	DirSort = "sort"
	// DirPrint picks the printings that a result shows (ADR 0015 of
	// keyforge-data): match (the default), newest, oldest, or all.
	DirPrint = "print"
	// DirOrder and DirSeed are old directives. Engine.Parse writes them as
	// a minus on the sort keys and sort:random(N).
	DirOrder = "order"
	DirSeed  = "seed"
	// DirLimit caps the number of results: sort:random limit:10.
	DirLimit = "limit"
)

// The values of the print directive.
const (
	PrintMatch = "match"
	// PrintNew keeps the cards whose matched printing is their first
	// printing: set:gr print:new finds the cards that are new in GR.
	PrintNew    = "new"
	PrintNewest = "newest"
	PrintOldest = "oldest"
	PrintAll    = "all"
)

// The sort keys of the sort directive.
var sortKeys = []string{
	"name", "set", "house", "type", "rarity", "power", "armor", FieldAmber, "enhance", "artist",
	SortRandom, SortDefault,
}

// FieldCounter is the field of the counter types of a card, such as
// counter:doom.
const FieldCounter = cardquery.FieldCounter

// FieldAmber is the field of the bonus æmber of a card. oldAmber is its
// old name, which a query can still use.
const (
	FieldAmber = "amber"
	oldAmber   = "aember"
)

// FieldNotes is the field of the note texts of a card. oldNote is its old
// name, which a query can still use.
const (
	FieldNotes = "notes"
	oldNote    = "note"
)

// FieldPacket is the field of the Menagerie packets of a card (CardPackets).
const FieldPacket = "packet"

// HouseNone is the house value of a card without a house.
const HouseNone = "none"

// fields returns the card fields: the fields of the card query language
// (cardquery.Fields), with the texts, the houses and the artists of this
// site, and the fields and directives that only this site has. The enum
// values come from the dataset, so a new house, type, rarity, or set in the
// data needs no code change.
func (e *Engine) fields(cards []card.Card) []query.Field[*Entry] {
	var setValues []string
	var setGroups [][]string

	for _, s := range e.sets {
		setValues = append(setValues, s.Code, s.Slug, s.Name)
		setGroups = append(setGroups, []string{s.Slug, s.Code, s.Name})
	}

	// The canonical form writes a set by its slug: set:men is set:menagerie.
	setCanon := query.CanonOf(setGroups...)

	setNames := func(slug string) []string {
		if s, ok := e.SetOf(slug); ok {
			return []string{s.Code, s.Slug, s.Name}
		}

		return []string{slug}
	}

	base := map[string]query.Field[*Entry]{}
	for _, f := range cardquery.Fields(cardEntries(cards), setValues, setNames) {
		base[f.Name] = f
	}

	with := func(name string, change func(f *query.Field[*Entry])) query.Field[*Entry] {
		f := base[name]
		if change != nil {
			change(&f)
		}

		return f
	}

	return withAnyValue([]query.Field[*Entry]{
		with("name", func(f *query.Field[*Entry]) {
			f.Strings = func(en *Entry) []string {
				out := append([]string{en.Card.Title}, en.Card.Aliases...)

				return append(out, e.localTitles(en.Card.ID)...)
			}
		}),
		with("text", func(f *query.Field[*Entry]) {
			f.Strings = func(en *Entry) []string {
				out := append([]string{searchText(en.Card.Text)}, e.localTexts(en.Card.ID)...)

				// The lore and the skip cost of a Community card are card
				// text too.
				if v := e.variants[en.Card.ID]; v != nil {
					out = append(out, v.Lore, v.Skip)
				}

				return out
			}
		}),
		with("flavor", func(f *query.Field[*Entry]) { f.Bare = true }),
		with("house", func(f *query.Field[*Entry]) {
			// A faction is in its house too: h:mars finds the Ironyx Rebels.
			f.Strings = func(en *Entry) []string {
				return each(en, func(p *card.Printing) []string {
					return withParent(PrintHouse(en.Card, p))
				})
			}
		}),
		with("set", func(f *query.Field[*Entry]) { f.Canon = setCanon }),
		// first: is the old form of print:new. The site does not offer it.
		with("first", func(f *query.Field[*Entry]) { f.Canon, f.Hidden = setCanon, true }),
		with("type", nil),
		// The rarity values are the shown rarities, in rarity order.
		with("rarity", func(f *query.Field[*Entry]) {
			f.Values = realRarities(cardsRarities(cards))
			f.Strings = func(en *Entry) []string {
				return each(en, func(p *card.Printing) []string {
					if r := ShownRarity(en.Card, p); r != "" {
						return []string{r}
					}

					return nil
				})
			}
		}),
		with("keyword", nil),
		with("ability", nil),
		with("trait", nil),
		with(FieldCounter, nil),
		{
			// A packet name is matched in the enum form: packet:bot-team and
			// packet:"Bot Team" are one value.
			Name: FieldPacket, Kind: query.KindEnum, Values: e.packetNames(),
			Strings: func(en *Entry) []string {
				ps := e.CardPackets(en.Card)

				out := make([]string, len(ps))
				for i, p := range ps {
					out[i] = p.Name
				}

				return out
			},
		},
		with(query.NumberField, nil),
		with("power", nil),
		with("armor", nil),
		with(FieldAmber, nil),
		with(oldAmber, nil),
		with("enhance", nil),
		// The artist of each printing, folded for search: "artist:fabio"
		// finds Fábio Perez. "artist:none" finds a printing without an
		// artist (forMatch).
		with(FieldArtist, func(f *query.Field[*Entry]) { f.Strings = e.artists }),
		{
			// The languages of each printing (Engine.languages): a tag or an
			// English name, such as lang:ru or lang:russian.
			Name: FieldLanguage, Alias: "lang", Kind: query.KindEnum, Values: languageValues(),
			Strings: e.languages,
		},
		{
			// The notes of a card (card.Note): how it appears in decks.
			Name: FieldNotes, Kind: query.KindText, Strings: noteTexts,
		},
		{
			// Parse renames the old spelling to notes.
			Name: oldNote, Kind: query.KindText, Hidden: true, Strings: noteTexts,
		},
		// The sort value is a comma list of sortKeys. Engine.Parse checks it.
		{Name: DirSort, Kind: query.KindDirective, Args: []string{SortRandom}},
		{
			Name: DirPrint, Kind: query.KindDirective,
			Values: []string{PrintMatch, PrintNew, PrintNewest, PrintOldest, PrintAll},
		},
		{Name: DirOrder, Kind: query.KindDirective, Values: []string{"asc", "desc"}, Hidden: true},
		{Name: DirSeed, Kind: query.KindDirective, Hidden: true},
		{Name: DirLimit, Kind: query.KindDirective},
	})
}

// withAnyValue lets each filter field take ":" with no value, so amber:
// finds the cards with bonus æmber. The number field stays out: "#" alone
// is no search.
func withAnyValue(fields []query.Field[*Entry]) []query.Field[*Entry] {
	for i := range fields {
		f := &fields[i]
		f.AnyValue = f.Kind != query.KindDirective && f.Name != query.NumberField
	}

	return fields
}

// cardsRarities returns the shown rarities of all the printings.
func cardsRarities(cards []card.Card) []string {
	var out []string

	for i := range cards {
		for j := range cards[i].Printings {
			if r := ShownRarity(
				&cards[i],
				&cards[i].Printings[j],
			); r != "" &&
				!slices.Contains(out, r) {
				out = append(out, r)
			}
		}
	}

	return out
}

// each returns the strings of each printing of the entry.
func each(en *Entry, get func(*card.Printing) []string) []string {
	var out []string
	for _, p := range en.Printings {
		out = append(out, get(p)...)
	}

	return out
}

// flags returns the "is:" flags: the flags of the card query language
// (cardquery.Flags) without the flags of a copy in a deck, the flags that
// only this site has, and a flag for each group of the variant cards.
func (e *Engine) flags(cards []card.Card) []query.Flag[*Entry] {
	deckOnly := []string{cardquery.FlagMaverick, cardquery.FlagEnhanced, cardquery.FlagToken}
	out := slices.DeleteFunc(cardquery.Flags(cardEntries(cards)), func(f query.Flag[*Entry]) bool {
		return slices.Contains(deckOnly, f.Name)
	})
	out = append(
		out,
		query.Flag[*Entry]{
			Name: FlagNote,
			Test: func(en *Entry) bool { return len(en.Card.Notes) > 0 },
		},
		query.Flag[*Entry]{Name: FlagPacket, Test: func(en *Entry) bool {
			return len(e.CardPackets(en.Card)) > 0
		}},
		query.Flag[*Entry]{
			Name: FlagMV,
			Test: func(en *Entry) bool { return IsMasterVault(en.Card) },
		},
	)

	// Each group of the cards without a house is a flag: is:prophecy, and
	// is:community for the variant cards. A card flag of the same name also
	// counts.
	for _, name := range groupOrder {
		if !slices.ContainsFunc(out, func(f query.Flag[*Entry]) bool { return f.Name == name }) {
			out = append(out, groupFlag(name))
		}
	}

	// The completions list the flags in this order, then the flags of the
	// card data.
	order := slices.Concat([]string{
		FlagAnomaly,
		FlagReprint,
		FlagErrata,
		FlagChanged,
		FlagMVError,
		FlagArchitect,
		FlagNote,
		FlagPacket,
		FlagMV,
		FlagHouseless,
		FlagReference,
		FlagTokenCreature,
		FlagGigantic,
		FlagEvilTwin,
	}, groupOrder)
	rank := func(name string) int {
		if i := slices.Index(order, name); i >= 0 {
			return i
		}

		return len(order)
	}
	slices.SortStableFunc(out, func(a, b query.Flag[*Entry]) int {
		return cmp.Compare(rank(a.Name), rank(b.Name))
	})

	return out
}

func groupFlag(name string) query.Flag[*Entry] {
	return query.Flag[*Entry]{
		Name: name,
		Test: func(en *Entry) bool {
			return en.Card.HasFlag(name) || lastGroup(en.Card) && cardquery.GroupOf(en.Card) == name
		},
	}
}

// OfferedFlags returns the flags that the site always offers, so a test can
// check that the syntax page names each one. The data can add more.
func OfferedFlags() []string {
	out := []string{
		FlagAnomaly, FlagReprint, FlagErrata, FlagMVError, FlagArchitect, FlagPacket, FlagMV,
		FlagHouseless, FlagTokenCreature, FlagGigantic, FlagEvilTwin,
	}
	out = append(out, slices.Collect(maps.Keys(flagNames))...)
	out = append(out, card.HouselessGroups...)

	return slices.DeleteFunc(slices.Compact(slices.Sorted(slices.Values(out))),
		func(f string) bool { return slices.Contains(hiddenFlags, f) })
}

// HouseOf returns the card's house, or HouseNone.
func HouseOf(c *card.Card) string {
	if c.House == "" {
		return HouseNone
	}

	return c.House
}

// lastGroup reports whether a card sorts after the other cards by default:
// a reference card or a card without a house.
func lastGroup(c *card.Card) bool {
	return c.House == "" || c.HasFlag(FlagReference)
}

func appendNew(list []string, v string) []string {
	if v == "" ||
		slices.ContainsFunc(list, func(s string) bool { return strings.EqualFold(s, v) }) {
		return list
	}

	return append(list, v)
}

// datasetSets returns the sets in sets.All that the cards use, for a
// dataset without a set list.
func datasetSets(cards []card.Card) []sets.Set {
	used := map[string]bool{}

	for _, c := range cards {
		for _, p := range c.Printings {
			used[p.Set] = true
		}
	}

	var out []sets.Set

	for _, s := range sets.All {
		if used[s.Slug] {
			out = append(out, s)
		}
	}

	return out
}

// textTokens are the icon tokens of the card text and the words that text
// search matches for them: "x:tide" finds the cards with the tide icon.
var textTokens = strings.NewReplacer("{tide}", "tide")

// searchText returns card text for text search, with the icon tokens as
// words.
func searchText(s string) string {
	if !strings.Contains(s, "{") {
		return s
	}

	return textTokens.Replace(s)
}

// PlainText returns card text with the icon tokens as words, for text that
// has no icons, such as a link preview: "{tide}" becomes "tide".
func PlainText(s string) string { return searchText(s) }

// PrintHouse returns the house of a printing: its own house (Redemption), or
// the card's house, or HouseNone.
func PrintHouse(c *card.Card, p *card.Printing) string {
	if p.House != "" {
		return p.House
	}

	return HouseOf(c)
}

// HouseParents maps a faction to its house: Elders and Ironyx Rebels are
// Mars factions in Martian Civil War. The site shows them as Mars: h:mars
// finds their cards, and the facet and the completions have only Mars.
// h:elders still finds only the Elders cards.
var HouseParents = map[string]string{"elders": "mars", "ironyxrebels": "mars"}

// withParent returns the house, and its parent house if it has one.
func withParent(h string) []string {
	if p, ok := HouseParents[h]; ok {
		return []string{h, p}
	}

	return []string{h}
}

// ParentHouse returns the house of a faction (Mars for Elders), or the house
// itself.
func ParentHouse(h string) string {
	if p, ok := HouseParents[h]; ok {
		return p
	}

	return h
}

// noteTexts returns the texts of the notes of a card.
func noteTexts(en *Entry) []string {
	out := make([]string, len(en.Card.Notes))
	for i, n := range en.Card.Notes {
		out[i] = n.Text
	}

	return out
}

// shownRarities are the rarities that a printing shows, in order. A
// skybeast, a revenant and an anomaly show their own rarity, as on Master
// Vault, so rarity:skybeast finds them and is:skybeast is not needed.
var shownRarities = []string{
	"common",
	"uncommon",
	"rare",
	"special",
	"skybeast",
	"revenant",
	"anomaly",
}

// realRarities returns the shown rarities among the rarities of the data,
// in the shown order.
func realRarities(have []string) []string {
	var out []string

	for _, r := range shownRarities {
		if slices.ContainsFunc(have, func(h string) bool { return strings.EqualFold(h, r) }) {
			out = append(out, r)
		}
	}

	return out
}

// ShownRarity is the rarity that a printing shows, in the case of the
// data ("Rare"), or "" for a printing with no printed rarity. An anomaly
// shows the anomaly rarity. A special skybeast or revenant shows the rarity
// of its group.
func ShownRarity(c *card.Card, p *card.Printing) string {
	if p.Anomaly {
		return "Anomaly"
	}

	if g := c.Group; (g == "skybeast" || g == "revenant") &&
		strings.EqualFold(p.Rarity, "special") {
		return strings.ToUpper(g[:1]) + g[1:]
	}

	if len(realRarities([]string{p.Rarity})) == 0 {
		return ""
	}

	return p.Rarity
}
