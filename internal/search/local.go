package search

import (
	"regexp"
	"slices"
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

// languageNames are the English names of the Master Vault languages, by
// tag in lowercase. language:russian is language:ru.
var languageNames = map[string]string{
	"en":      "English",
	"de":      "German",
	"es":      "Spanish",
	"fr":      "French",
	"it":      "Italian",
	"ko":      "Korean",
	"pl":      "Polish",
	"pt":      "Portuguese",
	"ru":      "Russian",
	"th":      "Thai",
	"vi":      "Vietnamese",
	"zh-hans": "Simplified Chinese",
	"zh-hant": "Traditional Chinese",
}

// languageList returns the English names of the languages, English first,
// then by tag.
func languageList() []string {
	var out []string

	v := languageValues()
	for i := 1; i < len(v); i += 2 {
		out = append(out, v[i])
	}

	return out
}

// languageValues are the values of the language field: each tag and its
// English name, English first.
func languageValues() []string {
	tags := make([]string, 0, len(languageNames))
	for t := range languageNames {
		if t != "en" {
			tags = append(tags, t)
		}
	}

	slices.Sort(tags)

	out := []string{"en", languageNames["en"]}
	for _, t := range tags {
		out = append(out, t, languageNames[t])
	}

	return out
}

// languageForms returns the forms of a language tag in lowercase: the tag,
// the tag without the hyphen (the Master Vault code, such as "zhhans") and
// the English name.
func languageForms(tag string) []string {
	t := strings.ToLower(tag)
	out := []string{t}

	if c := strings.ReplaceAll(t, "-", ""); c != t {
		out = append(out, c)
	}

	if n, ok := languageNames[t]; ok {
		out = append(out, n)
	}

	return out
}

// languages returns the language forms (languageForms) of each printing of
// the entry: English and each language with a translation of the printing.
func (e *Engine) languages(en *Entry) []string {
	l := e.local.Load()

	return each(en, func(p *card.Printing) []string {
		out := languageForms("en")
		if l == nil {
			return out
		}

		for _, tag := range l.Langs[en.Card.ID][p.Key()] {
			out = append(out, languageForms(tag)...)
		}

		return out
	})
}

// languageTerm is a language term of a query, such as lang:ru or
// language:"simplified chinese". A negated term (-lang:ru) does not match.
var languageTerm = regexp.MustCompile(`(?i)(?:^|[\s(])(?:lang|language)[:=]("[^"]*"|[^\s()]+)`)

// Language returns the language of the language terms of a query, as a
// tag in lowercase, such as "ru" for lang:ru or lang:russian. It gives ""
// for a query without a language term, or with two languages.
func Language(q string) string {
	tag := ""

	for _, m := range languageTerm.FindAllStringSubmatch(q, -1) {
		t := languageTag(strings.Trim(m[1], `"`))
		if t == "" || (tag != "" && t != tag) {
			return ""
		}

		tag = t
	}

	return tag
}

// languageTag returns the tag of a language value: a tag, a Master Vault
// code or an English name, in any case. An unknown value gives "".
func languageTag(v string) string {
	norm := func(s string) string {
		return strings.NewReplacer("-", " ", "_", " ").Replace(strings.ToLower(s))
	}

	v = norm(v)
	for t, name := range languageNames {
		if v == norm(t) || v == strings.ReplaceAll(t, "-", "") || v == norm(name) {
			return t
		}
	}

	return ""
}
