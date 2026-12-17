package web

import (
	_ "embed"
	"strings"

	"github.com/dmikalova/keyforge-ui/searchdoc"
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

// SyntaxIcons returns the icon names of the rows of the syntax file that
// the page does not know, so a test can fail on a typo.
func SyntaxIcons() []string {
	var out []string

	for _, s := range syntaxDoc.Sections {
		for _, r := range s.Rows {
			if _, ok := syntaxIcons[r.Icon]; !r.Query() && !ok {
				out = append(out, r.Icon)
			}
		}
	}

	return out
}

// SyntaxRows returns the row terms of the section with the title, so a
// test can check that the flags and directives of the site have a row.
func SyntaxRows(title string) []string {
	var out []string

	for _, s := range syntaxDoc.Sections {
		if s.Title != title {
			continue
		}

		for _, r := range s.Rows {
			out = append(out, r.Term)
		}
	}

	return out
}

// SyntaxFields returns the field names of the field table.
func SyntaxFields() []string {
	out := make([]string, 0, len(syntaxDoc.Fields))
	for _, f := range syntaxDoc.Fields {
		out = append(out, f.Name)
	}

	return out
}

// sortableSections are the sections whose table the reader can sort A to
// Z. The field table is sortable too.
var sortableSections = map[string]bool{"Flags": true, "Directives": true}

// fieldRows are the rows of the field table: the examples of each field,
// the full name first, and its notes.
func fieldRows() []searchdoc.Row {
	out := make([]searchdoc.Row, 0, len(syntaxDoc.Fields))
	for _, f := range syntaxDoc.Fields {
		out = append(out, searchdoc.Row{Term: strings.Join(f.Examples, ", "), Text: f.Notes})
	}

	return out
}

// sortName is the sort key of a row: its first query, without a leading
// minus sign.
func sortName(r searchdoc.Row) string {
	if q := r.Queries(); len(q) > 0 {
		return strings.ToLower(strings.TrimPrefix(q[0], "-"))
	}

	return r.Term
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
