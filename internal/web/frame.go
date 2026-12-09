package web

import (
	"cmp"
	"encoding/json"
	"net/url"
	"strconv"

	"github.com/a-h/templ"
	kfui "github.com/dmikalova/keyforge-ui"
	"github.com/dmikalova/mklv-ui/layout"
)

// frame returns the part of the page shell that the page gives: the title,
// the link preview, the search bar and the header actions.
func frame(title, description string, v PageView, live bool) layout.Page {
	p := layout.Page{
		FullTitle:   title,
		Description: description,
		NoIndex:     v.NoIndex(),
		HTML:        templ.Attributes{"data-size": SizeData(), "style": TileStyle()},
		Body:        templ.Attributes{"data-signals": v.Signals()},
		Middle:      SearchBar(v, live),
		Wide:        true,
		Actions:     []layout.Action{randomAction(live), downloadAction(v.Query)},
	}

	// The skip link of the search page jumps to the results.
	if live {
		p.Results = ResultsID
	}

	// The canonical URL is the site origin and the routed path. It keeps
	// only q of the query: a card page is its own canonical, a browse page
	// is its own path, and a query page (noindex) points at /?q=.
	switch {
	case v.Card != nil:
		p.Path = CardPageURL(v.Card.ID)
	case v.Landing != nil:
		p.Path = v.Landing.Path
	case v.Query != "":
		p.Path = "/?q=" + url.QueryEscape(v.Query)
	default:
		p.Path = cmp.Or(v.Path, "/")
	}

	v.Lang.localize(&p)

	p.Head = jsonLD()

	switch {
	case v.Meta != nil:
		p.FullTitle = v.Meta.Title + " · KeyForge card gallery"
		p.Description = v.Meta.Description
		p.OG = layout.OG{
			Type:        "article",
			Title:       v.Meta.Title,
			Description: v.Meta.Description,
			Image:       v.Meta.Image,
			ImageAlt:    v.Meta.Title,
		}
	case v.Landing != nil:
		p.FullTitle = v.Landing.Heading + " · KeyForge card gallery"
		p.Description = v.Landing.Description
		p.OG = layout.OG{
			Title:       v.Landing.Heading,
			Description: v.Landing.Description,
			Image:       v.Collage,
			ImageAlt:    v.Landing.Heading + " from the KeyForge card gallery",
		}
	case v.Collage != "":
		p.OG = layout.OG{
			Image:    v.Collage,
			ImageAlt: cmp.Or(v.CollageAlt, "KeyForge cards from the gallery"),
		}
	default:
		p.OG = galleryOG
	}

	return p
}

// randomAction opens a random card. On the search page it is a random card
// of the results, in the card view. On another page it is a link to one.
func randomAction(live bool) layout.Action {
	a := layout.Action{
		ID:    "random",
		Label: "Random card",
		Title: "Random card (r)",
		Icon:  randomIcon(),
		Attrs: templ.Attributes{"data-mk-random": true},
	}

	if live {
		a.Title = "Random card from the results (r)"
		a.Attrs["data-on:click"] = "@get('/card?random=1' + window.kfsearch.swapParam())"
	} else {
		a.Href = "/random"
		a.Attrs["rel"] = "nofollow"
	}

	return a
}

// downloadAction downloads the results of a query as JSON.
func downloadAction(q string) layout.Action {
	return layout.Action{
		ID:       "dl",
		ItemID:   "dl-item",
		Label:    "Download JSON",
		Title:    "Download the results as JSON",
		Icon:     downloadIcon(),
		Href:     JSONURL(q),
		Attrs:    templ.Attributes{"rel": "nofollow", "download": "cards.json"},
		MenuOnly: true,
	}
}

// eagerTiles is the number of tiles whose images load at once: about the
// first screen of a desk. The first image is the largest paint, so it gets
// a high fetch priority.
const eagerTiles = 12

// tileLoading returns the loading attribute of a tile image.
func tileLoading(t Tile) string {
	if t.Index < eagerTiles {
		return "eager"
	}

	return "lazy"
}

// tileClick opens the card view of a tile in place. A click with a
// modifier key, such as a new tab, follows the link to the card page.
func tileClick(t Tile) string {
	return "(evt.metaKey || evt.ctrlKey || evt.shiftKey || evt.altKey) || " +
		"(evt.preventDefault(), @get('/card?id=" + QueryEscape(t.ID) + "&p=" + strconv.Itoa(t.Print) + "'))"
}

// Origin is the canonical origin of the site. The canonical links and
// the sitemap use it, never the Host of a request.
const Origin = "https://gallery.keyforge.cards"

// jsonLD is the structured data of the site: a WebSite with a SearchAction,
// so a search engine can offer the search of the gallery.
func jsonLD() templ.Component {
	b, err := json.Marshal(map[string]any{
		"@context": "https://schema.org",
		"@type":    "WebSite",
		"name":     "KeyForge card gallery",
		"url":      Origin + "/",
		"potentialAction": map[string]any{
			"@type":       "SearchAction",
			"target":      Origin + "/?q={search_term_string}",
			"query-input": "required name=search_term_string",
		},
	})
	if err != nil {
		return templ.NopComponent
	}

	// json.Marshal escapes <, > and &, so the text cannot end the script.
	return templ.Raw(`<script type="application/ld+json">` + string(b) + `</script>`)
}

// galleryOG is the link preview of a page without its own: the Cards
// preview of keyforge-ui, at its versioned URL.
var galleryOG = func() layout.OG {
	a, _ := kfui.AppByID(kfui.Gallery)

	return a.OG()
}()
