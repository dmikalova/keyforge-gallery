package search

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/dmikalova/keyforge-data/card"
	"github.com/dmikalova/keyforge-data/cardquery"
	"github.com/dmikalova/keyforge-data/derive"
	"github.com/dmikalova/keyforge-data/query"
	"github.com/dmikalova/keyforge-data/sets"
)

// Entry is a card with some of its printings. The query runs on entries. A
// printing field (set, rarity, number, flavor) matches if one of the entry's
// printings matches. A search uses an entry with all the printings, so a
// term matches a card if one of its printings matches. The printing that a
// result shows comes from entries with one printing each.
type Entry struct {
	Card      *card.Card
	Printings []*card.Printing
	// FirstSet is the set slug of the card's oldest printing.
	FirstSet string
}

// printingFields are the fields that test a printing, not the card.
var printingFields = []string{
	"set", "rarity", query.NumberField, "flavor", FieldArtist, "house", FieldLanguage,
}

// printingFlags are the flags that test a printing, not the card.
var printingFlags = []string{FlagAnomaly, FlagReprint, FlagErrata, FlagChanged, FlagMVError}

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
	FlagMVError       = "mverror"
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
// are types now: is:prophecy is type:prophecy.
var hiddenFlags = []string{
	FlagNote, FlagChanged, FlagReference, FlagTokenCreature,
	"thetide", "prophecy", "archonpower",
}

// The directives.
const (
	DirSort = "sort"
	// DirPrint picks the printings that a result shows (ADR 0015 of
	// keyforge-data): match (the default), newest, oldest, or all.
	DirPrint = "print"
	// DirOrder, DirUnique, and DirSeed are old directives. Engine.Parse
	// writes them as a minus on the sort keys, print:all, and
	// sort:random(N).
	DirOrder  = "order"
	DirUnique = "unique"
	DirSeed   = "seed"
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

// fields returns the card fields. The enum values come from the dataset, so
// a new house, type, rarity, or set in the data needs no code change.
func (e *Engine) fields(cards []card.Card) []query.Field[*Entry] {
	var houses, types, rarities []string

	for _, c := range cards {
		houses = appendNew(houses, HouseOf(&c))
		types = appendNew(types, cardquery.TypeOf(&c))

		for _, p := range c.Printings {
			rarities = appendNew(rarities, p.Rarity)
			houses = appendNew(houses, p.House)
		}
	}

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

	return withAnyValue([]query.Field[*Entry]{
		{
			Name: "name", Alias: "n", Kind: query.KindName, Bare: true,
			Strings: func(en *Entry) []string {
				out := append([]string{en.Card.Title}, en.Card.Aliases...)

				return append(out, e.localTitles(en.Card.ID)...)
			},
		},
		{
			Name: "text", Alias: "x", Kind: query.KindText, Bare: true,
			Strings: func(en *Entry) []string {
				out := append([]string{searchText(en.Card.Text)}, e.localTexts(en.Card.ID)...)

				// The lore and the skip cost of a Community card are card text
				// too.
				if v := e.variants[en.Card.ID]; v != nil {
					out = append(out, v.Lore, v.Skip)
				}

				return out
			},
		},
		{
			Name: "flavor", Alias: "fl", Kind: query.KindText, Bare: true,
			Strings: func(en *Entry) []string {
				return each(en, func(p *card.Printing) []string { return []string{p.Flavor} })
			},
		},
		{
			// A printing in another house (Redemption) has its own house, so
			// h:redemption finds the card and shows that printing.
			Name: "house", Alias: "h", Kind: query.KindEnum, Values: houses,
			Strings: func(en *Entry) []string {
				return each(en, func(p *card.Printing) []string {
					return withParent(PrintHouse(en.Card, p))
				})
			},
		},
		{
			Name: "set", Alias: "s", Kind: query.KindEnum, Values: setValues, Canon: setCanon,
			Strings: func(en *Entry) []string {
				return each(en, func(p *card.Printing) []string { return setNames(p.Set) })
			},
		},
		{
			// first: is the old form of print:new. The site does not offer it.
			Name: "first", Kind: query.KindEnum, Values: setValues, Canon: setCanon, Hidden: true,
			Strings: func(en *Entry) []string { return setNames(en.FirstSet) },
		},
		{
			Name: "type", Alias: "t", Kind: query.KindEnum, Values: types,
			Strings: func(en *Entry) []string { return []string{cardquery.TypeOf(en.Card)} },
		},
		{
			// The rarity values are the printed rarities only. An anomaly or a
			// token creature is a flag: is:anomaly, is:tokencreature.
			Name: "rarity", Alias: "r", Kind: query.KindEnum, Values: realRarities(rarities),
			Strings: func(en *Entry) []string {
				return each(en, func(p *card.Printing) []string { return []string{p.Rarity} })
			},
		},
		{
			Name: "keyword", Alias: "k", Kind: query.KindKeyed, Values: derive.KeywordNames(),
			Keyed: func(en *Entry) map[string]int { return en.Card.Keywords },
		},
		{
			Name: "ability", Alias: "ab", Kind: query.KindEnum, Values: derive.Abilities,
			Strings: func(en *Entry) []string { return en.Card.Abilities },
		},
		{
			// Traits are open: any value is allowed.
			Name: "trait", Alias: "tr", Kind: query.KindEnum,
			Strings: func(en *Entry) []string { return en.Card.Traits },
		},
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
		{
			Name: query.NumberField, Kind: query.KindNumber,
			Numbers: func(en *Entry) []query.Num {
				out := make([]query.Num, len(en.Printings))
				for i, p := range en.Printings {
					n, _ := strconv.Atoi(p.Number)
					out[i] = query.Num{N: n, S: p.Number}
				}

				return out
			},
		},
		{
			Name: "power", Alias: "p", Kind: query.KindNumber,
			Numbers: func(en *Entry) []query.Num {
				if en.Card.Power == nil {
					return nil
				}

				return []query.Num{{N: en.Card.Power.N, X: en.Card.Power.X}}
			},
		},
		{
			Name: "armor", Alias: "ar", Kind: query.KindNumber,
			Numbers: func(en *Entry) []query.Num {
				if en.Card.Power == nil {
					return nil
				}

				return []query.Num{{N: en.Card.Armor}}
			},
		},
		{
			Name: FieldAmber, Alias: "a", Kind: query.KindNumber, AtLeast: true,
			Numbers: func(en *Entry) []query.Num { return []query.Num{{N: en.Card.Aember}} },
		},
		{
			// Parse renames the old spelling to amber.
			Name: oldAmber, Kind: query.KindNumber, Hidden: true, AtLeast: true,
			Numbers: func(en *Entry) []query.Num { return []query.Num{{N: en.Card.Aember}} },
		},
		{
			// The keys are the enhance icons, the houses, and "house", the sum
			// of the houses: en:house>=2. The dataset names the æmber icon
			// aember, so the key amber is a group of that one key, and the
			// canonical form writes aember as amber.
			Name: "enhance", Alias: "en", Kind: query.KindKeyed,
			Values:    enhanceKeys(),
			Canon:     map[string]string{oldAmber: FieldAmber},
			KeyGroups: enhanceGroups(),
			Keyed:     func(en *Entry) map[string]int { return en.Card.Enhance },
		},
		{
			// The artist of each printing, folded for search: "artist:fabio"
			// finds Fábio Perez. "artist:none" finds a printing without an
			// artist (forMatch).
			Name: FieldArtist, Alias: "art", Kind: query.KindText,
			Strings: e.artists,
		},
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
		{Name: DirUnique, Kind: query.KindDirective, Values: []string{"prints"}, Hidden: true},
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

// each returns the strings of each printing of the entry.
func each(en *Entry, get func(*card.Printing) []string) []string {
	var out []string
	for _, p := range en.Printings {
		out = append(out, get(p)...)
	}

	return out
}

// flags returns the "is:" flags: the fixed flags and every other flag in the
// card data (the houseless kind labels).
func (e *Engine) flags(cards []card.Card) []query.Flag[*Entry] {
	out := []query.Flag[*Entry]{
		{Name: FlagAnomaly, Test: func(en *Entry) bool {
			return slices.ContainsFunc(
				en.Printings,
				func(p *card.Printing) bool { return p.Anomaly },
			)
		}},
		{Name: FlagReprint, Test: func(en *Entry) bool {
			return slices.ContainsFunc(en.Printings, func(p *card.Printing) bool {
				return p.Set != en.FirstSet
			})
		}},
		{Name: FlagErrata, Test: errata},
		{Name: FlagChanged, Test: errata},
		{Name: FlagMVError, Test: func(en *Entry) bool {
			return slices.ContainsFunc(
				en.Printings,
				func(p *card.Printing) bool { return len(p.Errors) > 0 },
			)
		}},
		{Name: FlagNote, Test: func(en *Entry) bool { return len(en.Card.Notes) > 0 }},
		{Name: FlagPacket, Test: func(en *Entry) bool { return len(e.CardPackets(en.Card)) > 0 }},
		{Name: FlagMV, Test: func(en *Entry) bool { return IsMasterVault(en.Card) }},
	}
	known := []string{
		FlagAnomaly, FlagReprint, FlagErrata, FlagChanged, FlagMVError, FlagNote, FlagPacket,
		FlagMV,
	}

	for _, name := range []string{
		FlagHouseless, FlagReference, FlagTokenCreature, FlagGigantic, FlagEvilTwin,
	} {
		known = append(known, name)
		out = append(out, cardFlag(name))
	}

	// Each group of the cards without a house is a flag: is:prophecy, and
	// is:community for the variant cards. A card flag of the same name also
	// counts.
	for _, name := range groupOrder {
		if !slices.Contains(known, name) {
			known = append(known, name)
			out = append(out, groupFlag(name))
		}
	}

	for _, c := range cards {
		for _, f := range c.Flags {
			if !slices.Contains(known, f) {
				known = append(known, f)
				out = append(out, cardFlag(f))
			}
		}
	}

	return out
}

func errata(en *Entry) bool {
	return slices.ContainsFunc(en.Printings, func(p *card.Printing) bool { return p.Text != "" })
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
		FlagAnomaly, FlagReprint, FlagErrata, FlagMVError, FlagPacket, FlagMV,
		FlagHouseless, FlagTokenCreature, FlagGigantic, FlagEvilTwin,
	}
	out = append(out, slices.Collect(maps.Keys(flagNames))...)
	out = append(out, card.HouselessGroups...)

	return slices.DeleteFunc(slices.Compact(slices.Sorted(slices.Values(out))),
		func(f string) bool { return slices.Contains(hiddenFlags, f) })
}

func cardFlag(name string) query.Flag[*Entry] {
	return query.Flag[*Entry]{
		Name: name,
		Test: func(en *Entry) bool { return en.Card.HasFlag(name) },
	}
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

// enhanceKeys are the keys of the enhance field: amber in the place of
// aember, and aember last, so the parser still takes it.
func enhanceKeys() []string {
	out := derive.EnhanceKeys()
	for i, k := range out {
		if k == oldAmber {
			out[i] = FieldAmber
		}
	}

	return append(out, oldAmber)
}

// enhanceGroups are the key groups of the enhance field: the houses, and
// amber for the aember key of the dataset.
func enhanceGroups() map[string][]string {
	out := derive.EnhanceGroups()
	out[FieldAmber] = []string{oldAmber}

	return out
}

// noteTexts returns the texts of the notes of a card.
func noteTexts(en *Entry) []string {
	out := make([]string, len(en.Card.Notes))
	for i, n := range en.Card.Notes {
		out[i] = n.Text
	}

	return out
}

// printedRarities are the rarities printed on the cards, in order.
var printedRarities = []string{"common", "uncommon", "rare", "special"}

// realRarities returns the printed rarities among the rarities of the data,
// in the printed order.
func realRarities(have []string) []string {
	var out []string

	for _, r := range printedRarities {
		if slices.ContainsFunc(have, func(h string) bool { return strings.EqualFold(h, r) }) {
			out = append(out, r)
		}
	}

	return out
}
