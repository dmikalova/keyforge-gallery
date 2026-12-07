package server

import (
	"context"
	"errors"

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
