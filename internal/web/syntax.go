package web

import (
	_ "embed"
	"strings"

	"github.com/dmikalova/keyforge-ui/searchdoc"
	"github.com/dmikalova/mklv-ui/layout"
)

// syntaxTOML is the text of the search examples page. Edit it to change
// the page.
//
//go:embed syntax.toml
var syntaxTOML []byte

var syntaxDoc = searchdoc.MustParse(syntaxTOML)

// syntaxIcons are the icons that a row of the syntax file can name, with
// their text for a screen reader: the order icons of the sidebar.
var syntaxIcons = map[string]string{
	"natural": "Default order",
	"alpha":   "A to Z",
	"ralpha":  "Z to A",
	"count":   "Most cards first",
	"rcount":  "Fewest cards first",
}

// hintLen is the most characters of a hint that fit the search bar on a
// 390px phone after "Try ".
const hintLen = 15

// hints are the hints of the empty search bar.
var hints = syntaxDoc.HintPool(hintLen)

// SyntaxQueries returns every query that the search examples page runs, so
// a test can parse each one.
func SyntaxQueries() []string { return syntaxDoc.Queries() }

// SyntaxIcons returns the icon names of the sidebar rows of the syntax
// file that the page does not know, so a test can fail on a typo.
func SyntaxIcons() []string {
	var out []string

	for _, r := range syntaxDoc.Rows("sidebar") {
		if _, ok := syntaxIcons[r.Icon]; !ok {
			out = append(out, r.Icon)
		}
	}

	return out
}

// SyntaxRows returns the examples of each row of a table of the syntax
// file, such as "flag", so a test can check that the flags and directives
// of the site have a row.
func SyntaxRows(table string) [][]string {
	rows := syntaxDoc.Rows(table)
	out := make([][]string, 0, len(rows))

	for _, r := range rows {
		out = append(out, r.Examples)
	}

	return out
}

// SyntaxFields returns the field names of the field table.
func SyntaxFields() []string {
	out := make([]string, 0, len(syntaxDoc.Fields()))
	for _, f := range syntaxDoc.Fields() {
		out = append(out, f.Name)
	}

	return out
}

// keyTable is the table of the keys of the gallery. The Help dialog lists
// the keys on its own, so only the full page shows the Keys section.
const keyTable = "key"

// shortcuts are the keys of the gallery from the syntax file, for the
// Help dialog and the Keys section.
func shortcuts() []layout.Shortcut {
	rows := syntaxDoc.Rows(keyTable)
	out := make([]layout.Shortcut, 0, len(rows))

	for _, r := range rows {
		out = append(out, layout.Shortcut{Keys: strings.Join(r.Keys, ", "), Text: r.Notes})
	}

	return out
}

// sortName is the sort key of a row: its first query, without a leading
// minus sign.
func sortName(r searchdoc.Row) string {
	if len(r.Examples) > 0 {
		return strings.ToLower(strings.TrimPrefix(r.Examples[0], "-"))
	}

	return r.Icon
}

// quickTitle is the title of the quick examples section, which the first
// visit shows in a dialog.
const quickTitle = "Quick Examples"

// quickSection returns the quick examples section of the syntax file.
func quickSection() (searchdoc.Section, bool) {
	for _, s := range syntaxDoc.Sections {
		if s.Title == quickTitle {
			return s, true
		}
	}

	return searchdoc.Section{}, false
}
