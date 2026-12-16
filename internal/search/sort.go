package search

import (
	"fmt"
	"hash/fnv"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/dmikalova/keyforge-data/query"
)

// SortRandom is the sort key that shuffles the results with the seed.
const SortRandom = "random"

// SortDefault is the sort key of the order without a sort directive. A
// query can name it, so a link can show that order.
const SortDefault = "default"

// alone reports whether a sort key must be the only key: random and
// default are whole orders, not one key of a list.
func alone(name string) bool { return name == SortRandom || name == SortDefault }

// sortKey is one key of a sort list.
type sortKey struct {
	name string
	desc bool
}

// String returns the key as written in a query.
func (k sortKey) String() string {
	if k.desc {
		return "-" + k.name
	}

	return k.name
}

// sortList reads a sort value that normalizeSort made. An empty value is no
// keys.
func sortList(v string) []sortKey {
	var out []sortKey

	for part := range strings.SplitSeq(v, ",") {
		if part == "" {
			continue
		}

		name, desc := strings.CutPrefix(part, "-")
		out = append(out, sortKey{name: name, desc: desc})
	}

	return out
}

// normalizeSort checks the sort directives of the query and merges them
// into one, in canonical form: "sort:Set,-POWER sort:name" becomes
// "sort:set,-power,name". A key that comes again keeps its first place and
// takes the last direction. Another directive that comes again keeps only
// its last value, which is the one that counts.
func normalizeSort(q *query.Query) error {
	var (
		keys []sortKey
		out  []query.Directive
	)

	for _, d := range q.Directives {
		if d.Name != DirSort {
			out = slices.DeleteFunc(out, func(o query.Directive) bool { return o.Name == d.Name })
			out = append(out, d)

			continue
		}

		more, err := parseSort(d)
		if err != nil {
			return err
		}

		if !slices.ContainsFunc(out, func(o query.Directive) bool { return o.Name == DirSort }) {
			out = append(out, d)
		}

		for _, k := range more {
			if i := slices.IndexFunc(
				keys,
				func(x sortKey) bool { return x.name == k.name },
			); i >= 0 {
				keys[i].desc = k.desc
			} else {
				keys = append(keys, k)
			}
		}
	}

	if i := slices.IndexFunc(keys, func(k sortKey) bool { return alone(k.name) }); i >= 0 &&
		len(keys) > 1 {
		name := keys[i].name
		d := slices.IndexFunc(out, func(o query.Directive) bool { return o.Name == DirSort })

		return &query.Error{
			Pos:     out[d].Pos,
			Msg:     "sort:" + name + " cannot be in a list or descending",
			Suggest: name,
		}
	}

	for i := range out {
		if out[i].Name == DirSort {
			parts := make([]string, len(keys))
			for j, k := range keys {
				parts[j] = k.String()
			}

			out[i].Value = strings.Join(parts, ",")
		}
	}

	q.Directives = out

	return nil
}

// parseSort reads the comma list of one sort directive.
func parseSort(d query.Directive) ([]sortKey, error) {
	fail := func(msg, suggest string) error {
		return &query.Error{Pos: d.Pos, Msg: msg, Suggest: suggest}
	}

	var keys []sortKey

	for part := range strings.SplitSeq(d.Value, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fail("expected a sort key between the commas", "")
		}

		raw, desc := strings.CutPrefix(part, "-")
		name := query.Normalize(raw)
		if name == oldAmber {
			name = FieldAmber
		}

		if !slices.Contains(sortKeys, name) {
			return nil, fail(fmt.Sprintf("%q is not a sort key", raw), closestKey(name))
		}

		if slices.ContainsFunc(keys, func(k sortKey) bool { return k.name == name }) {
			return nil, fail(fmt.Sprintf("the sort key %q is in the list two times", name), "")
		}

		keys = append(keys, sortKey{name: name, desc: desc})
	}

	if i := slices.IndexFunc(keys, func(k sortKey) bool { return alone(k.name) }); i >= 0 &&
		(len(keys) > 1 || keys[i].desc) {
		name := keys[i].name

		return nil, fail("sort:"+name+" cannot be in a list or descending", name)
	}

	return keys, nil
}

// closestKey returns the sort key nearest to s, or empty.
func closestKey(s string) string {
	best, dist := "", 3

	for _, k := range sortKeys {
		if d := levenshtein(s, k); d < dist {
			best, dist = k, d
		}
	}

	return best
}

func levenshtein(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}

	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i

		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}

			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}

		prev = cur
	}

	return prev[len(b)]
}

// numberKeys are the sort keys of numbers. They sort most first, and
// "-power" sorts least first. The other keys sort A to Z.
var numberKeys = map[string]bool{
	"power": true, "armor": true, FieldAmber: true, "enhance": true,
}

// nullKeys report whether a result has no value for a sort key: a card
// that is not a creature has no power and no armor. Such results sort
// last in both directions.
var nullKeys = map[string]func(Item) bool{
	"power": noStats,
	"armor": noStats,
}

// noStats reports whether the card has no power and no armor: it is not a
// creature.
func noStats(it Item) bool {
	return it.Card.Power == nil || !strings.Contains(strings.ToLower(it.Card.Type), "creature")
}

// SortKeys are the sort keys that the sort panel of the page offers, in its
// order. sort:random has its own button.
var SortKeys = []string{
	"name", "house", "set", "type", "rarity", "power", "armor", FieldAmber, "enhance", "artist",
}

// IsNumberKey reports whether a sort key sorts numbers, most first.
func IsNumberKey(key string) bool { return numberKeys[key] }

// SortKey is one key of the query's sort: its name, and whether "-" turns
// it around.
type SortKey struct {
	Name   string
	Turned bool
}

// SortList returns the keys of the query's sort directive, in order. It is
// empty for a query without one or one that does not parse.
func (e *Engine) SortList(src string) []SortKey {
	q, err := e.Parse(src)
	if err != nil {
		return nil
	}

	v, _ := q.Directive(DirSort)

	var out []SortKey
	for _, k := range sortList(v) {
		// sort:default is the order of no keys.
		if k.name == SortDefault {
			continue
		}

		out = append(out, SortKey{Name: k.name, Turned: k.desc})
	}

	return out
}

// SetSort returns the query with its sort directive replaced by sort:value,
// or without a sort directive if value is empty. A query that does not
// parse stays as it is.
func (e *Engine) SetSort(src, value string) string {
	terms, err := e.Terms(src)
	if err != nil {
		return src
	}

	terms = slices.DeleteFunc(terms, func(t string) bool {
		return strings.HasPrefix(t, DirSort+":")
	})

	if value != "" {
		terms = append(terms, DirSort+":"+value)
	}

	return e.canonical(JoinTerms(terms))
}

// foldOld writes the old directives in the canonical form: order:desc as a
// minus on each sort key, seed: as the argument of sort:random(N), and
// unique:prints as print:all. order:desc stays when the query has no sort
// key that can turn, as for the default order.
func foldOld(q *query.Query) {
	var (
		out           []query.Directive
		order, seed   string
		hasOrd, hasSd bool
	)

	sortAt := -1

	for _, d := range q.Directives {
		switch d.Name {
		case DirOrder:
			order, hasOrd = d.Value, true

			continue
		case DirSeed:
			seed, hasSd = d.Value, true

			continue
		case DirUnique:
			d = query.Directive{Name: DirPrint, Value: PrintAll, Pos: d.Pos}
		}

		if d.Name == DirPrint {
			out = slices.DeleteFunc(out, func(o query.Directive) bool { return o.Name == DirPrint })
		}

		if d.Name == DirSort {
			sortAt = len(out)
		}

		out = append(out, d)
	}

	if hasSd && sortAt >= 0 && out[sortAt].Value == SortRandom && out[sortAt].Arg == "" {
		out[sortAt].Arg = seedArg(seed)
	}

	if hasOrd && order == "desc" {
		if sortAt >= 0 && turnable(out[sortAt].Value) {
			out[sortAt].Value = turned(out[sortAt].Value)
		} else {
			out = append(out, query.Directive{Name: DirOrder, Value: order})
		}
	}

	q.Directives = out
}

// turnable reports whether each key of a sort list can turn around: the
// whole orders random and default cannot.
func turnable(v string) bool {
	keys := sortList(v)

	return len(keys) > 0 &&
		!slices.ContainsFunc(keys, func(k sortKey) bool { return alone(k.name) })
}

// turned turns each key of a sort list around.
func turned(v string) string {
	keys := sortList(v)
	parts := make([]string, len(keys))

	for i, k := range keys {
		k.desc = !k.desc
		parts[i] = k.String()
	}

	return strings.Join(parts, ",")
}

// seedArg returns the sort:random(N) argument of an old seed: value.
func seedArg(seed string) string {
	seed = strings.ToLower(seed)
	if query.IsArg(seed) {
		return seed
	}

	return strconv.FormatUint(seedNumber(seed), 10)
}

// seedNumber returns the number of a seed: the number itself, or a hash of
// a word.
func seedNumber(seed string) uint64 {
	if n, err := strconv.ParseUint(seed, 10, 64); err == nil {
		return n
	}

	h := fnv.New64a()
	_, _ = io.WriteString(h, seed)

	return h.Sum64()
}

// printMode returns the value of the print directive, or PrintMatch.
func printMode(q *query.Query) string {
	if v, ok := q.Directive(DirPrint); ok {
		return v
	}

	return PrintMatch
}
