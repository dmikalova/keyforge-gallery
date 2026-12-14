package web

import (
	_ "embed"

	"github.com/dmikalova/keyforge-ui/searchdoc"
)

// syntaxTOML is the text of the search examples page. Edit it to change
// the page.
//
//go:embed syntax.toml
var syntaxTOML []byte

var syntaxDoc = searchdoc.MustParse(syntaxTOML)

// SyntaxQueries returns every query that the search examples page runs, so
// a test can parse each one.
func SyntaxQueries() []string { return syntaxDoc.Queries() }
