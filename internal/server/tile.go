package server

import (
	"context"
	"encoding/json"
	"errors"
	"hash/fnv"
	"io"
	"net/http"

	kfui "github.com/dmikalova/keyforge-ui"
	"github.com/dmikalova/mklv-ui/preview"
)

// tileCacheSize is the number of seeds whose random tile the server keeps.
// A pair is about 70 KB, so a full cache is about 18 MB.
const tileCacheSize = 256

// errNoTile is the error of a random tile that the server cannot draw: the
// link preview images are off, or the cards have too few images.
var errNoTile = errors.New("no random tile")

// tileSpec returns the random tile of a seed: a fan of cards with images,
// picked by the seed from all cards, in the Cards look of keyforge-ui.
func (s *Server) tileSpec(ctx context.Context, seed int) (preview.Spec, error) {
	if s.og == nil {
		return preview.Spec{}, errNoTile
	}

	res, err := s.src.Engine().Search("")
	if err != nil {
		return preview.Spec{}, err
	}

	urls := pickImages(res.Items, uint64(seed), collageCards)
	if len(urls) < collageCards {
		return preview.Spec{}, errNoTile
	}

	return s.og.TileSpec(ctx, urls)
}

// tileCardsSize is the number of cards in the card pool of the Cards tile.
const tileCardsSize = 300

// cacheTileCards is the Cache-Control of the card pool. The landing page
// reads it about once an hour.
const cacheTileCards = "public, max-age=3600"

// tileCards serves the card pool of the Cards tile of the landing page
// (kfui.TileCardsPath): the image URLs of random cards, as kfui.TileCards.
// The landing page shows a fan of a few of them. The version of the dataset
// picks the cards, so the pool stays the same until a new dataset.
func (s *Server) tileCards(w http.ResponseWriter, _ *http.Request) {
	e := s.src.Engine()

	res, err := e.Search("")
	if err != nil {
		http.Error(w, "no cards", http.StatusInternalServerError)

		return
	}

	h := fnv.New64a()
	_, _ = io.WriteString(h, e.Version())

	b, err := json.Marshal(kfui.TileCards{Images: pickImages(res.Items, h.Sum64(), tileCardsSize)})
	if err != nil {
		http.Error(w, "no cards", http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", cacheTileCards)
	_, _ = w.Write(b)
}
