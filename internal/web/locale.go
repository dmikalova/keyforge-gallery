package web

import (
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/dmikalova/keyforge-data/card"
	"github.com/dmikalova/keyforge-ui/cardview"
	"github.com/dmikalova/mklv-ui/lang"
	"github.com/dmikalova/mklv-ui/layout"

	"github.com/dmikalova/keyforge-gallery/internal/catalog"
	"github.com/dmikalova/keyforge-gallery/internal/locale"
)

// Localize puts the text of a language in the card view: the title, the
// traits, the card text, the flavor text and the image of each printing.
// A field without a translation keeps the English value. The filter terms
// stay English, because the query is English. find gives the other cards
// of the mentions and the threads.
func (v *CardView) Localize(c *card.Card, t locale.Text, find Lookup) {
	if t.English() {
		return
	}

	v.Title = t.Title(c)
	mentions := localMentions(c, t, find)

	for i := range v.Prints {
		l := t.Printing(c, i)

		if l.Image != "" {
			v.Prints[i].Image = catalog.ImageURL(l.Image)
		}

		if l.Text != "" {
			v.Prints[i].Text = localLines(l.Text, mentions, c.ID, true)

			if i == v.Print {
				v.LocalText = l.Text
			}
		}

		if l.Flavor != "" {
			v.Prints[i].Flavor = localLines(l.Flavor, mentions, c.ID, false)

			if i == v.Print {
				v.LocalFlavor = l.Flavor
			}
		}

		// The traits of the card show in the language of the shown
		// printing. A list of another length cannot pair with the terms.
		if i == v.Print && len(l.Traits) == len(v.Traits) {
			v.LocalTraits = l.Traits

			for j := range v.Traits {
				v.Traits[j].Value = capitalize(l.Traits[j])
			}
		}
	}

	for i := range v.Related {
		for j, rc := range v.Related[i].Cards {
			if o := find(rc.ID); o != nil {
				v.Related[i].Cards[j].Title = t.Title(o)
			}
		}
	}
}

// LocalizeTiles puts the titles and the images of a language in the tiles.
func LocalizeTiles(tiles []Tile, t locale.Text, find Lookup) {
	if t.English() {
		return
	}

	for i := range tiles {
		c := find(tiles[i].ID)
		if c == nil {
			continue
		}

		tiles[i].Title = t.Title(c)

		if l := t.Printing(c, tiles[i].Print); l.Image != "" {
			tiles[i].Image = catalog.ImageURL(l.Image)
		}
	}
}

// localMentions returns the mentions of a card with the titles of the
// language, so the names in the translated text are links.
func localMentions(c *card.Card, t locale.Text, find Lookup) []card.Mention {
	out := make([]card.Mention, 0, len(c.Mentions))

	for _, m := range c.Mentions {
		if o := find(m.ID); o != nil {
			out = append(out, card.Mention{ID: m.ID, Title: t.Title(o)})
		}
	}

	return out
}

// maxTrigger is the longest trigger at the start of a line of translated
// text, in runes: "Nach dem Kampf/Nach der Ernte".
const maxTrigger = 40

// localLines splits translated text into lines, with the names of other
// cards as links. With triggers, the start of a line up to a colon is bold,
// as the English triggers are ("Spielen:", "Jouer :").
func localLines(text string, mentions []card.Mention, self string, triggers bool) [][]TextPart {
	var out [][]TextPart

	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		var parts []TextPart

		if head, rest, ok := strings.Cut(line, ":"); triggers && ok && isTrigger(head) {
			parts = append(parts, TextPart{Text: head + ":", Bold: true})
			if rest != "" {
				parts = append(parts, TextPart{Text: rest})
			}
		} else {
			parts = []TextPart{{Text: line}}
		}

		out = append(out, cardview.IconParts(cardview.LinkParts(parts, mentionsOf(mentions), self)))
	}

	return out
}

// isTrigger reports whether the text before a colon can be a trigger: short,
// and not a sentence.
func isTrigger(head string) bool {
	n := utf8.RuneCountInString(head)

	return n > 0 && n <= maxTrigger && !strings.ContainsAny(head, ".!?„“\"«»()")
}

// Lang is the language of a page: the language setting of the site, with
// the languages that have data, and the language of the request.
type Lang struct {
	Setting *lang.Setting
	Code    string
}

// pageSite returns the frame of a page: Site with the feedback form on or
// off, and the language setting of the request.
func pageSite(v PageView) *layout.Site {
	s := WithFeedback(v.Feedback)
	if v.Lang.Setting == nil {
		return s
	}

	c := *s
	c.Language = v.Lang.Setting

	return &c
}

// localize sets the language of a page: the lang attribute, the canonical
// path in the language, and the hreflang links of an indexed page.
func (l Lang) localize(p *layout.Page) {
	if l.Setting == nil {
		return
	}

	p.Lang = l.Code

	u, err := url.Parse(p.Path)
	if p.Path == "" || err != nil {
		return
	}

	if !p.NoIndex && len(l.Setting.Languages) > 1 {
		for _, lg := range l.Setting.Languages {
			p.Alternates = append(p.Alternates, layout.Alternate{
				Lang: lg.Code, URL: Origin + l.Setting.URL(u, lg.Code),
			})
		}

		p.Alternates = append(p.Alternates, layout.Alternate{
			Lang: "x-default", URL: Origin + l.Setting.URL(u, l.Setting.DefaultCode()),
		})
	}

	p.Path = l.Setting.URL(u, l.Code)
}

// LocalizeImages puts the images of a language in the tiles, and keeps
// their titles. A query for a language (lang:ru) shows the images of that
// language in the language of the page. English (lang:en) gives the
// English images.
func LocalizeImages(tiles []Tile, t locale.Text, find Lookup) {
	for i := range tiles {
		c := find(tiles[i].ID)
		if c == nil {
			continue
		}

		if p := tiles[i].Print; t.English() && p >= 0 && p < len(c.Printings) {
			tiles[i].Image = catalog.ImageURL(c.Printings[p].Image)
		} else if l := t.Printing(c, tiles[i].Print); l.Image != "" {
			tiles[i].Image = catalog.ImageURL(l.Image)
		}
	}
}
