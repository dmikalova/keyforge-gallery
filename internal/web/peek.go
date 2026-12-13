package web

import (
	"net/url"

	"github.com/a-h/templ"
	"github.com/dmikalova/keyforge-ui/cardview"
	"github.com/dmikalova/mklv-ui/peek"
)

// PeekPath is the path of the card view fragment of a card, for the hover
// peek in the gallery.
func PeekPath(id string) string {
	return "/peek/" + url.PathEscape(id)
}

// PeekView is the card view of the peek fragment (kfui.PeekURL): the
// standard card view of keyforge-ui (cardview.Standard), as the deck pages
// show it. It has no related cards and no Menagerie packets: the card page
// shows them.
func PeekView(v CardView) peek.View {
	v.Related, v.Packets = nil, nil

	return v.View(cardview.Standard())
}

// zoomView is the card view of the gallery: the shared card view of
// keyforge-ui with every printing, the filter buttons, the set filters, the
// All Sets view, the link to the decks with the card, and links that open
// the named and the related cards in place.
func zoomView(v CardView, h1 bool) peek.View {
	o := cardview.Options{
		H1:        h1,
		Close:     true,
		ImageID:   "zoom-img",
		AllPrints: true,
		Value: func(f Field, label templ.Component) templ.Component {
			return filterButton(f, v.State(f), label)
		},
		CardLink: cardLink,
		SetEnd: func(p PrintView) templ.Component {
			return setFilter(p.Set, v.State(p.Set))
		},
	}

	if len(v.Prints) > 1 {
		o.SetsEnd = allSetsRow()
		o.SetsAfter = allSets(v)
	}

	pv := v.View(o)

	// The card name opens the decks with the card, in a new tab.
	if v.DecksURL != "" {
		pv.TitleURL, pv.TitleNewTab = v.DecksURL, true
		pv.TitleIcon = cardview.DecklistIcon(
			templ.Attributes{"class": "mk-card-ext decks-title-icon"},
		)
		pv.TitleHint = "Decks with this card"
	}

	return pv
}

// cardLink is the link of a card name or a related card in the card view:
// a click opens the card in place, and a hover shows its peek.
func cardLink(id string) templ.Attributes {
	return templ.Attributes{
		"href":               templ.SafeURL(CardURL(id)),
		"rel":                "nofollow",
		"data-card":          id,
		"data-mk-peek":       PeekPath(id),
		"data-mk-peek-touch": "none",
	}
}
