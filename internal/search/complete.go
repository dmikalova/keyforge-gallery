package search

import (
	"cmp"
	"slices"
	"strings"

	"github.com/dmikalova/keyforge-data/derive"
	"github.com/dmikalova/keyforge-data/query"
)

// CompleteField is a field that the search bar can complete.
type CompleteField struct {
	Name  string `json:"name"`
	Alias string `json:"alias,omitempty"`
	// Desc says in a few words what the field matches.
	Desc string `json:"desc,omitempty"`
	// Values are the values that the bar suggests after "name:". A sort
	// value is a comma list, so the bar suggests each key after a comma.
	Values []string `json:"values,omitempty"`
	// List is true when the value is a comma list, so the bar completes
	// the part after the last comma.
	List bool `json:"list,omitempty"`
	// Num is true for a field that takes a number after it: power>=3,
	// power:2..4. The bar then suggests the comparison operators.
	Num bool `json:"num,omitempty"`
	// NumKeys are the keys of a keyed field that take a number:
	// keyword:assault>=2. The bar suggests the operators after them.
	NumKeys []string `json:"numkeys,omitempty"`
	// Labels are the names to show next to values, by value: the full set
	// name next to "wc", "Token Creature" next to "tokencreature". The bar
	// also matches the typed text against them.
	Labels map[string]string `json:"labels,omitempty"`
	// Icons are the icons to show next to values, by value: the house and
	// the enhance icons. The page fills them (web.CompleteJSON).
	Icons map[string]CompleteIcon `json:"icons,omitempty"`
	// Remote is the path of the values of a field with too many values for
	// the page, such as the card names. The bar fetches it once.
	Remote string `json:"remote,omitempty"`
}

// NamesPath is the path of the card name completions (Engine.NameValues).
const NamesPath = "/api/complete/name"

// Completions are the field names and the values that the search bar
// completes in the browser. They come from the dataset, so a new house or
// trait needs no code change.
type Completions struct {
	Version string          `json:"version"`
	Fields  []CompleteField `json:"fields"`
}

// Completions returns the completions of the dataset.
func (e *Engine) Completions() Completions {
	traits := []string{}
	for _, en := range e.cards {
		for _, t := range en.Card.Traits {
			traits = appendNew(traits, t)
		}
	}

	slices.Sort(traits)

	out := Completions{Version: e.version}

	for _, f := range e.reg.Fields() {
		if f.Hidden {
			continue
		}

		cf := CompleteField{Name: f.Name, Alias: f.Alias, Desc: fieldDocs[f.Name]}
		cf.Num = f.Kind == query.KindNumber || f.Name == "enhance"
		cf.NumKeys = numericKeys(f)

		switch {
		case f.Name == "trait":
			cf.Values, cf.List = traits, true
		case f.Name == FieldArtist:
			// A name has spaces, so the value is in quotes. The label is the
			// name with its diacritics, and the bar matches the typed text
			// against it folded: "fab" finds Fábio Perez.
			cf.Values, cf.Labels = e.artistValues()
		case f.Name == DirSort:
			cf.Values, cf.List = sortKeys, true
		case f.Name == "set" || f.Name == "first":
			cf.Values, cf.Labels, cf.List = e.setValues()
		case f.Name == FieldLanguage:
			cf.Values, cf.Labels, cf.List = languageTags(), languageNames, true
		case f.Name == "name":
			cf.Remote = NamesPath
		case f.Name == FieldNotes:
			cf.Values, cf.Labels = e.noteValues()
		case f.Name == "ability":
			cf.Values, cf.Labels = e.abilityValues()
			cf.List = true
		case f.Name == "house":
			cf.Values, cf.Labels = e.enumValues(f)
			cf.List = true
			e.sortHouses(cf.Values, cf.Labels)
		case f.Kind == query.KindEnum || f.Kind == query.KindFlag || f.Kind == query.KindKeyed:
			cf.Values, cf.Labels = e.enumValues(f)
			cf.List = true
		case f.Kind == query.KindDirective:
			cf.Values = f.Values
		}

		out.Fields = append(out.Fields, cf)
	}

	return out
}

// fieldDocs are the short descriptions that the search bar shows next to
// each field.
var fieldDocs = map[string]string{
	"name":            "Card name",
	"text":            "Card text",
	"flavor":          "Flavor text",
	"house":           "House",
	"set":             "Printed in the set",
	"first":           "First printed in the set",
	"type":            "Card type",
	"rarity":          "Rarity",
	"keyword":         "Keyword, with a number: keyword:assault>=2",
	"ability":         "Ability trigger: play, fight, reap",
	"trait":           "Trait",
	FieldCounter:      "Counter type, or any: counter:doom, counter:",
	FieldPacket:       "Menagerie packet: packet:bot-team",
	FieldArtist:       "Artist, or none: artist:none",
	FieldLanguage:     "Language of a printing: lang:ru",
	query.NumberField: "Collector number",
	"power":           "Power, or x",
	"armor":           "Armor",
	FieldAmber:        "Bonus æmber",
	"enhance":         "Enhance icons: enhance:damage>=1",
	query.FlagField:   "Flag: anomaly, reprint, houseless, packet",
	FieldNotes:        "Note text: notes:maverick",
	DirSort:           "Sort keys, comma list: numbers most first, -key turns one around",
	DirPrint:          "Printings: match, newest, oldest, all",
	DirLimit:          "Show the first N results: limit:10",
}

// numericKeys returns the keys of a keyed field that take a number: the
// keywords with a value (assault, hazardous, splash-attack), and every
// enhance icon, because enhance counts icons.
func numericKeys(f query.FieldInfo) []string {
	switch f.Name {
	case "keyword":
		var out []string
		for _, k := range derive.Keywords {
			if k.Valued {
				out = append(out, query.Normalize(k.Name))
			}
		}

		return out
	case "enhance":
		out := make([]string, len(f.Values))
		for i, v := range f.Values {
			out[i] = query.Normalize(v)
		}

		return out
	}

	return nil
}

// valueLabel returns the name to show for an enum value: the type with a
// capital letter, the rarity and the other values as the dataset has them.
func (e *Engine) valueLabel(field, v string) string {
	if field == "keyword" {
		return e.labels.Keyword(v)
	}

	if field == "type" {
		return e.labels.Type(v)
	}

	if field == "house" {
		return e.labels.House(v)
	}

	if field == "enhance" {
		return e.labels.Enhance(v)
	}

	if field == query.FlagField {
		return e.labels.Flag(v)
	}

	return v
}

// artistValues returns the artist values for the search bar, quoted, and
// their names. The first value is "none".
func (e *Engine) artistValues() ([]string, map[string]string) {
	var names []string

	for _, en := range e.cards {
		for _, a := range cardArtists(en.Card) {
			names = appendNew(names, a)
		}
	}

	slices.SortFunc(names, func(a, b string) int {
		return strings.Compare(query.Fold(a), query.Fold(b))
	})

	values := []string{ArtistNone}
	labels := map[string]string{ArtistNone: "No artist yet"}

	for _, n := range names {
		v := `"` + strings.ReplaceAll(n, `"`, "") + `"`
		values = append(values, v)
		labels[v] = n
	}

	return values, labels
}

// CompleteIcon is the icon of a value in the completion list. A mask icon
// draws in the text color.
type CompleteIcon struct {
	URL  string `json:"url"`
	Mask bool   `json:"mask,omitempty"`
}

// setValues returns the set codes and their names.
func (e *Engine) setValues() ([]string, map[string]string, bool) {
	values := make([]string, 0, len(e.sets))
	labels := map[string]string{}

	for _, s := range e.sets {
		code := strings.ToLower(s.Code)
		values = append(values, code)
		labels[code] = s.Name
	}

	return values, labels, true
}

// languageTags returns the language tags (lang:es), English first, then
// A to Z by the English name. The bar shows the name next to the tag.
func languageTags() []string {
	tags := make([]string, 0, len(languageNames))
	for t := range languageNames {
		if t != "en" {
			tags = append(tags, t)
		}
	}

	slices.SortFunc(tags, func(a, b string) int {
		return strings.Compare(languageNames[a], languageNames[b])
	})

	return append([]string{"en"}, tags...)
}

// sortHouses sorts the house values A to Z by their names, with "none"
// last.
func (e *Engine) sortHouses(values []string, labels map[string]string) {
	name := func(v string) string {
		if l, ok := labels[v]; ok {
			return query.Fold(l)
		}

		return v
	}

	slices.SortFunc(values, func(a, b string) int {
		return cmp.Or(
			cmp.Compare(boolInt(a == HouseNone), boolInt(b == HouseNone)),
			strings.Compare(name(a), name(b)),
		)
	})
}

func boolInt(b bool) int {
	if b {
		return 1
	}

	return 0
}

// abilityNames are the names of the ability triggers as cards print them.
var abilityNames = map[string]string{
	"play": "Play", "fight": "Fight", "reap": "Reap", "beforefight": "Before Fight",
	"action": "Action", "omni": "Omni", "destroyed": "Destroyed", "leavesplay": "Leaves Play",
	"scrap": "Scrap", "fate": "Fate",
}

// minCombo is the fewest cards with a set of triggers for the bar to offer
// the set.
const minCombo = 3

// abilityValues returns the ability triggers, then the sets of triggers
// that cards have, the most cards first: "play ab:fight ab:reap" is
// "Play/Fight/Reap". A comma list is one of the values, so a set of
// triggers is a term for each.
func (e *Engine) abilityValues() ([]string, map[string]string) {
	values := slices.Clone(derive.Abilities)
	labels := map[string]string{}

	for _, a := range values {
		labels[a] = abilityNames[a]
	}

	counts := map[string]int{}

	for _, en := range e.cards {
		if len(en.Card.Abilities) > 1 {
			counts[strings.Join(en.Card.Abilities, ",")]++
		}
	}

	var combos []string

	for k, n := range counts {
		if n >= minCombo {
			combos = append(combos, k)
		}
	}

	slices.SortFunc(combos, func(a, b string) int {
		return cmp.Or(counts[b]-counts[a], strings.Compare(a, b))
	})

	for _, k := range combos {
		parts := strings.Split(k, ",")

		var name strings.Builder

		for i, p := range parts {
			if i > 0 {
				name.WriteByte('/')
			}

			name.WriteString(abilityNames[p])
		}

		v := strings.Join(parts, " ab:")
		values = append(values, v)
		labels[v] = name.String()
	}

	return values, labels
}

// noteValues returns the note texts in quotes, A to Z.
func (e *Engine) noteValues() ([]string, map[string]string) {
	var texts []string

	for _, en := range e.cards {
		for _, n := range en.Card.Notes {
			texts = appendNew(texts, n.Text)
		}
	}

	slices.Sort(texts)

	values := make([]string, len(texts))
	labels := map[string]string{}

	for i, t := range texts {
		values[i] = `"` + strings.ReplaceAll(t, `"`, "") + `"`
		labels[values[i]] = t
	}

	return values, labels
}

// NameValues returns the card names for the search bar: a name with a
// space in quotes, and the names A to Z.
func (e *Engine) NameValues() CompleteField {
	var names []string

	for _, en := range e.cards {
		names = appendNew(names, en.Card.Title)
	}

	slices.SortFunc(names, func(a, b string) int {
		return strings.Compare(query.Fold(a), query.Fold(b))
	})

	f := CompleteField{Name: "name", Labels: map[string]string{}}

	for _, n := range names {
		v := query.Normalize(n)
		if strings.ContainsAny(n, " ") {
			v = `"` + strings.ReplaceAll(n, `"`, "") + `"`
		}

		f.Values = append(f.Values, v)
		f.Labels[v] = n
	}

	return f
}

// enumValues returns the values of a field and the labels that differ from
// them.
func (e *Engine) enumValues(f query.FieldInfo) ([]string, map[string]string) {
	var (
		values []string
		labels map[string]string
	)

	for _, v := range f.Values {
		n := query.Normalize(v)
		// An old spelling, such as aember for amber, is not offered.
		if c, ok := f.Canon[n]; ok && c != n {
			continue
		}

		if f.Name == query.FlagField && slices.Contains(hiddenFlags, n) {
			continue
		}

		// The factions of a house (Elders) are not offered: the site shows
		// them as their house. Darkness is not offered either: its cards
		// show only for a search that names it, such as h:darkness or s:cd.
		if _, faction := HouseParents[n]; (faction && f.Name == "house") || n == HouseDarkness {
			continue
		}

		values = append(values, n)

		if label := e.valueLabel(f.Name, v); label != n {
			if labels == nil {
				labels = map[string]string{}
			}

			labels[n] = label
		}
	}

	return values, labels
}
