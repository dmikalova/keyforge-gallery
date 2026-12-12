package og

import (
	"image"
	"image/color"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/vector"
)

// seg is one segment of a badge outline in the 40×40 box of the badge
// icons (keyforge-data assets/icons/stat): a move, a line, or a quadratic
// curve with its control point first.
type seg struct {
	op  byte
	pts []float32
}

// powerOutline is the power badge of the card frame (power-badge.svg): the
// outline of the +1 power bonus icon.
var powerOutline = []seg{
	{'M', []float32{15.79, 3.52}}, {'Q', []float32{20, -0.68, 24.21, 3.52}},
	{'L', []float32{26.96, 6.28}}, {'Q', []float32{27.77, 7.08, 28.91, 7.08}},
	{'L', []float32{31.02, 7.08}}, {'Q', []float32{32.92, 7.08, 32.92, 8.98}},
	{'L', []float32{32.92, 11.09}}, {'Q', []float32{32.92, 12.23, 33.72, 13.04}},
	{'L', []float32{36.48, 15.79}}, {'Q', []float32{40.68, 20, 36.48, 24.21}},
	{'L', []float32{33.72, 26.96}}, {'Q', []float32{32.92, 27.77, 32.92, 28.91}},
	{'L', []float32{32.92, 31.02}}, {'Q', []float32{32.92, 32.92, 31.02, 32.92}},
	{'L', []float32{28.91, 32.92}}, {'Q', []float32{27.77, 32.92, 26.96, 33.72}},
	{'L', []float32{24.21, 36.48}}, {'Q', []float32{20, 40.68, 15.79, 36.48}},
	{'L', []float32{13.04, 33.72}}, {'Q', []float32{12.23, 32.92, 11.09, 32.92}},
	{'L', []float32{8.98, 32.92}}, {'Q', []float32{7.08, 32.92, 7.08, 31.02}},
	{'L', []float32{7.08, 28.91}}, {'Q', []float32{7.08, 27.77, 6.28, 26.96}},
	{'L', []float32{3.52, 24.21}}, {'Q', []float32{-0.68, 20, 3.52, 15.79}},
	{'L', []float32{6.28, 13.04}}, {'Q', []float32{7.08, 12.23, 7.08, 11.09}},
	{'L', []float32{7.08, 8.98}}, {'Q', []float32{7.08, 7.08, 8.98, 7.08}},
	{'L', []float32{11.09, 7.08}}, {'Q', []float32{12.23, 7.08, 13.04, 6.28}},
}

// armorOutline is the armor badge of the card frame (armor-badge.svg): a
// shield with a flat top.
var armorOutline = []seg{
	{'M', []float32{5.5, 5.5}},
	{'Q', []float32{20, 2, 34.5, 5.5}},
	{'L', []float32{34.5, 19}},
	{'Q', []float32{34.5, 31, 20, 38.2}},
	{'Q', []float32{5.5, 31, 5.5, 19}},
}

// The badge colors of the badge icons.
var (
	powerFill   = color.RGBA{0xc8, 0x22, 0x1e, 0xff}
	powerEdge   = color.RGBA{0x5c, 0x0b, 0x09, 0xff}
	armorLight  = color.RGBA{0xc3, 0xc8, 0xcd, 0xff}
	armorDark   = color.RGBA{0x7d, 0x83, 0x8a, 0xff}
	armorEdge   = color.RGBA{0x33, 0x37, 0x3c, 0xff}
	armorNumber = color.RGBA{0x1d, 0x1f, 0x22, 0xff}
)

// badgeEdge is the width of the badge edge in the 40×40 box.
const badgeEdge = 1.6

// fillOutline fills the outline, scaled from the 40×40 box to size pixels,
// with its top left corner at x, y. inset shrinks the outline about the
// center of the box, in box units.
func fillOutline(dst draw.Image, out []seg, x, y, size, inset float32, src image.Image) {
	z := vector.NewRasterizer(dst.Bounds().Dx(), dst.Bounds().Dy())
	z.DrawOp = draw.Over

	k := (40 - 2*inset) / 40
	at := func(px, py float32) (float32, float32) {
		return x + (20+(px-20)*k)*size/40, y + (20+(py-20)*k)*size/40
	}

	for _, s := range out {
		switch s.op {
		case 'M':
			z.MoveTo(at(s.pts[0], s.pts[1]))
		case 'L':
			z.LineTo(at(s.pts[0], s.pts[1]))
		case 'Q':
			cx, cy := at(s.pts[0], s.pts[1])
			px, py := at(s.pts[2], s.pts[3])
			z.QuadTo(cx, cy, px, py)
		}
	}

	z.ClosePath()
	z.Draw(dst, dst.Bounds(), src, image.Point{})
}

// diagonal is a gradient from a at the top left of a size×size box at x, y
// to b at its bottom right, as the armor badge has.
type diagonal struct {
	a, b       color.RGBA
	x, y, size int
}

func (g diagonal) ColorModel() color.Model { return color.RGBAModel }

func (g diagonal) Bounds() image.Rectangle {
	return image.Rect(-1e9, -1e9, 1e9, 1e9)
}

func (g diagonal) At(x, y int) color.Color {
	t := float64(x-g.x+y-g.y) / float64(2*g.size)

	return mix(g.a, g.b, min(max(t, 0), 1))
}

// badge draws a power or an armor badge, size pixels high, with its top
// left corner at x, y, and the number in its middle. It returns the width.
func (r *Renderer) badge(dst draw.Image, armor bool, x, y, size int, number string) int {
	fx, fy, fs := float32(x), float32(y), float32(size)

	out, edge, fill, ink := powerOutline, powerEdge, image.Image(
		image.NewUniform(powerFill),
	), color.Color(
		color.White,
	)
	if armor {
		out, edge, ink = armorOutline, armorEdge, armorNumber
		fill = diagonal{a: armorLight, b: armorDark, x: x, y: y, size: size}
	}

	fillOutline(dst, out, fx, fy, fs, 0, image.NewUniform(edge))
	fillOutline(dst, out, fx, fy, fs, badgeEdge, fill)

	// Center the ink of the digits, not the line box of the font.
	b, _ := font.BoundString(r.faces.badge, number)
	gw, gh := (b.Max.X - b.Min.X).Ceil(), (b.Max.Y - b.Min.Y).Ceil()
	drawText(dst, r.faces.badge, number,
		x+(size-gw)/2-b.Min.X.Floor(), y+(size-gh)/2-b.Min.Y.Floor(), ink)

	return size
}

// mix returns a+(b-a)*t, opaque.
func mix(a, b color.RGBA, t float64) color.RGBA {
	m := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }

	return color.RGBA{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 0xff}
}
