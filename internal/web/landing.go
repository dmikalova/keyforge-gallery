package web

import "strings"

// LandingInfo is the data of a browse page that NewLanding writes the
// text from.
type LandingInfo struct {
	// Kind is "house", "set", "type", or "rarity".
	Kind string
	// Label is the value for people: "Dis", "Grim Reminders".
	Label   string
	Path    string
	Heading string
	// Count is the number of results.
	Count int
	// Houses and Sets are the names of the houses and the sets of the
	// results. The sets are in set number order.
	Houses, Sets []string
}

// NewLanding returns the heading part of a browse page: the intro line and
// the meta description. A house page names its sets, and a set page names
// its houses.
func NewLanding(in LandingInfo) *Landing {
	count := commas(in.Count) + " " + plural(in.Count, "card", "cards")
	l := &Landing{Path: in.Path, Heading: in.Heading}

	switch in.Kind {
	case "house":
		l.Intro = count + " in " + listOf(in.Sets, "set", "sets") + "."
		l.Description = "Browse all " + count + " of the KeyForge house " + in.Label +
			span(in.Sets) + ". Filter them by set, type, keyword, power, and more."
	case "set":
		l.Intro = count + " in " + listOf(in.Houses, "house", "houses") + "."
		l.Description = "Browse all " + count + " of the KeyForge set " + in.Label +
			". Filter them by house, type, rarity, keyword, and more."
	default:
		l.Intro = count + " in " + commas(len(in.Houses)) + " " +
			plural(len(in.Houses), "house", "houses") + " and " + commas(len(in.Sets)) + " " +
			plural(len(in.Sets), "set", "sets") + "."
		l.Description = "Browse all " + count + " of the KeyForge " + in.Kind + " " + in.Label +
			span(in.Sets) + ". Filter them by house, set, keyword, power, and more."
	}

	return l
}

// listOf returns "3 sets: A, B, C" or "1 set: A".
func listOf(names []string, one, many string) string {
	return commas(len(names)) + " " + plural(len(names), one, many) + ": " +
		strings.Join(names, ", ")
}

// span returns ", from A to B" for a list of sets in set number order, or "".
func span(names []string) string {
	if len(names) < 2 {
		return ""
	}

	return ", from " + names[0] + " to " + names[len(names)-1]
}
