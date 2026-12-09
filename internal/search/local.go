package search

import (
	"strings"

	"github.com/dmikalova/keyforge-data/card"
)

// FieldLanguage is the language field: the languages that Master Vault has
// a printing in. "language:de" finds each printing with a German title,
// text or image. Each printing is in English.
const FieldLanguage = "language"

// Local are the titles and the texts of the cards in the other languages,
// by card ID. A bare word and name: match a title in any language, and
// text: matches a text in any language, so a reader can search with the
// words of the cards in the language of the reader.
type Local struct {
	Titles map[string][]string
	Texts  map[string][]string
	// Langs are the language tags of each printing with a translation, by
	// card ID and printing key (card.Printing.Key), such as "zh-Hans".
	Langs map[string]map[string][]string
}

// SetLocal sets the titles and the texts of the other languages. It is
// safe while the engine searches.
func (e *Engine) SetLocal(l *Local) { e.local.Store(l) }

// localTitles returns the titles of a card in the other languages.
func (e *Engine) localTitles(id string) []string {
	if l := e.local.Load(); l != nil {
		return l.Titles[id]
	}

	return nil
}

// localTexts returns the texts of a card in the other languages, in the
// search form.
func (e *Engine) localTexts(id string) []string {
	if l := e.local.Load(); l != nil {
		return l.Texts[id]
	}

	return nil
}

// languages returns the language tags of each printing of the entry, in
// lowercase: "en" and each language with a translation of the printing.
// "zh-hans" also comes as "zhhans", the Master Vault code.
func (e *Engine) languages(en *Entry) []string {
	l := e.local.Load()

	return each(en, func(p *card.Printing) []string {
		out := []string{"en"}
		if l == nil {
			return out
		}

		for _, tag := range l.Langs[en.Card.ID][p.Key()] {
			t := strings.ToLower(tag)
			out = append(out, t)
			if c := strings.ReplaceAll(t, "-", ""); c != t {
				out = append(out, c)
			}
		}

		return out
	})
}
