package og

import (
	"context"
	"errors"
	"image"

	"github.com/dmikalova/mklv-ui/preview"
	"golang.org/x/image/draw"
)

// The cells of a grid: one card image in each, in rows of GridColumns.
const (
	GridColumns = 6
	gridCellW   = 300
	gridCellH   = 420
	gridGap     = 12
)

// errNoCards is the error of a grid whose card images all failed to load.
var errNoCards = errors.New("og: no card image of the grid loaded")

// gridLimit is the largest grid JPEG, in bytes.
const gridLimit = 900 << 10

// Grid returns the JPEG of the card images in rows, left to right, over the
// background color of the site look. A card image that does not load is
// left out, so the grid never shows a hole. key names the result in the
// cache: the same key gives the same image.
func (r *Renderer) Grid(ctx context.Context, key string, urls []string) ([]byte, error) {
	if b, ok := r.drawn.get("grid " + key); ok {
		return b, nil
	}

	var cards []image.Image

	for _, img := range r.load(ctx, urls) {
		if img != nil {
			cards = append(cards, img)
		}
	}

	if len(cards) == 0 {
		return nil, errNoCards
	}

	cols := min(len(cards), GridColumns)
	rows := (len(cards) + cols - 1) / cols
	w := cols*gridCellW + (cols+1)*gridGap
	h := rows*gridCellH + (rows+1)*gridGap

	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(r.look.Palette.Bottom), image.Point{}, draw.Src)

	for i, img := range cards {
		x := gridGap + (i%cols)*(gridCellW+gridGap)
		y := gridGap + (i/cols)*(gridCellH+gridGap)
		draw.ApproxBiLinear.Scale(dst, fit(img.Bounds(), x, y), img, img.Bounds(), draw.Over, nil)
	}

	b, err := preview.JPEG(dst, gridLimit)
	if err != nil {
		return nil, err
	}

	r.drawn.put("grid "+key, b)

	return b, nil
}

// fit returns the largest rectangle with the shape of src that fits in the
// cell at x, y, centered in it.
func fit(src image.Rectangle, x, y int) image.Rectangle {
	sw, sh := src.Dx(), src.Dy()
	if sw == 0 || sh == 0 {
		return image.Rect(x, y, x+gridCellW, y+gridCellH)
	}

	w, h := gridCellW, sh*gridCellW/sw
	if h > gridCellH {
		w, h = sw*gridCellH/sh, gridCellH
	}

	x += (gridCellW - w) / 2
	y += (gridCellH - h) / 2

	return image.Rect(x, y, x+w, y+h)
}
