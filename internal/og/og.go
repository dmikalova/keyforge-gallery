// Package og draws the link preview images (Open Graph) of the gallery: a
// collage of cards for the search page, and one card with its text for a
// card page. The images are 1200×630 JPEGs, the size that Discord, Slack,
// and iMessage show large.
package og

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	kfui "github.com/dmikalova/keyforge-ui"
	kfpreview "github.com/dmikalova/keyforge-ui/preview"
	"github.com/dmikalova/mklv-ui/preview"
	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/webp"
	"golang.org/x/sync/semaphore"
)

// The size of a preview image.
const (
	Width  = 1200
	Height = 630
)

// maxImage is the largest card image that the renderer reads.
const maxImage = 4 << 20

// Renderer draws the previews. It keeps the card images and the drawn
// previews in small caches, and it fetches at most a few card images at a
// time.
type Renderer struct {
	client *http.Client
	fetch  *semaphore.Weighted
	cards  *lru[image.Image]
	drawn  *lru[[]byte]
	faces  faces
	// look is the Cards spec of keyforge-ui without cards, for the collage.
	// Its palette and fonts are the look of the card previews too.
	look preview.Spec
	// base is the background of a card preview: the gradient and the glow
	// of the site look.
	base *image.RGBA
}

type faces struct {
	head, body, small, badge font.Face
}

// New returns a Renderer.
func New() (*Renderer, error) {
	look, err := galleryLook()
	if err != nil {
		return nil, err
	}

	// The card name is in the title font of the site, the rest in Inter.
	inter, err := preview.DefaultFonts()
	if err != nil {
		return nil, err
	}

	title, regular, bold := look.Fonts.Title, inter.Text, inter.Title

	face := func(f *opentype.Font, size float64) (font.Face, error) {
		return opentype.NewFace(
			f,
			&opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull},
		)
	}

	var fs faces
	if fs.head, err = face(title, 46*look.Fonts.TitleScale); err != nil {
		return nil, err
	}

	if fs.body, err = face(regular, 30); err != nil {
		return nil, err
	}

	if fs.small, err = face(regular, 24); err != nil {
		return nil, err
	}

	if fs.badge, err = face(bold, 24); err != nil {
		return nil, err
	}

	base, err := preview.Render(preview.Spec{Palette: look.Palette, Fonts: look.Fonts}, preview.OG)
	if err != nil {
		return nil, err
	}

	return &Renderer{
		base:   base,
		client: &http.Client{Timeout: 8 * time.Second},
		fetch:  semaphore.NewWeighted(4),
		cards:  newLRU[image.Image](96),
		drawn:  newLRU[[]byte](48),
		faces:  fs,
		look:   look,
	}, nil
}

// Collage returns the JPEG of a collage of the card images: the Cards
// preview of keyforge-ui with these cards in its fan and the subtitle, drawn
// by the mklv-ui preview package. A card image that does not load is left
// out, so the image never shows missing art. key names the result in the
// cache: the same key gives the same image.
func (r *Renderer) Collage(
	ctx context.Context,
	key, subtitle string,
	urls []string,
) ([]byte, error) {
	if b, ok := r.drawn.get("collage " + key); ok {
		return b, nil
	}

	s := r.look
	s.Subtitle = cmp.Or(subtitle, s.Subtitle)
	s.Cards = nil

	for _, img := range r.load(ctx, urls) {
		if img != nil {
			s.Cards = append(s.Cards, img)
		}
	}

	img, err := preview.Render(s, preview.OG)
	if err != nil {
		return nil, err
	}

	b, err := preview.JPEG(img, collageLimit)
	if err != nil {
		return nil, err
	}

	r.drawn.put("collage "+key, b)

	return b, nil
}

// collageLimit is the largest collage JPEG, in bytes.
const collageLimit = 150 << 10

// CardText is the text of a card preview.
type CardText struct {
	Title string
	// Head is the house and type line: "Shadows · Artifact".
	Head string
	// HouseIcon is the URL of the house icon before the head, or empty.
	HouseIcon string
	// Power and Armor are the numbers of the badges after the head. An
	// empty number has no badge.
	Power, Armor string
	// Traits is the trait line under the head: "Human · Thief".
	Traits string
	// Body is the card text, one paragraph in each line.
	Body string
	// Rarity and Sets are the footer lines under the card text.
	Rarity, Sets string
}

// Card returns the JPEG of one card: the image at the left, and the name,
// the house and type line, the traits, the text, and the rarity and sets
// at the right.
func (r *Renderer) Card(ctx context.Context, key, url string, t CardText) ([]byte, error) {
	if b, ok := r.drawn.get("card " + key); ok {
		return b, nil
	}

	dst := image.NewRGBA(r.base.Bounds())
	copy(dst.Pix, r.base.Pix)

	imgs := r.load(ctx, []string{url, t.HouseIcon})
	if img := imgs[0]; img != nil {
		h := Height - 60
		w := h * img.Bounds().Dx() / max(img.Bounds().Dy(), 1)
		draw.CatmullRom.Scale(
			dst,
			image.Rect(40, 30, 40+w, 30+h),
			img,
			img.Bounds(),
			draw.Over,
			nil,
		)
	}

	x, right := 520, Width-50
	y := 100
	for _, line := range wrap(r.faces.head, t.Title, right-x) {
		drawText(dst, r.faces.head, line, x, y, r.look.Palette.Title)
		y += 54
	}

	if t.Head != "" {
		r.head(dst, t, imgs[1], x, y)
		y += 44
	}

	for _, line := range wrap(r.faces.small, t.Traits, right-x) {
		drawText(dst, r.faces.small, line, x, y, r.look.Palette.Muted)
		y += 32
	}

	y += 16

	// The footer stays under the text. The text stops early to leave room
	// for it.
	var foot []string
	for _, s := range []string{t.Rarity, t.Sets} {
		foot = append(foot, wrapList(r.faces.small, s, right-x)...)
	}

	bottom := Height - 40 - len(foot)*32
	if len(foot) > 0 {
		bottom -= 20
	}

	y = r.paragraphs(dst, t.Body, x, y, right-x, bottom) + 10

	for _, line := range foot {
		drawText(dst, r.faces.small, line, x, y, r.look.Palette.Muted)
		y += 32
	}

	return r.store("card "+key, dst)
}

// head draws the house and type line with its baseline at y: the house
// icon, the text, and the power and armor badges.
func (r *Renderer) head(dst draw.Image, t CardText, house image.Image, x, y int) {
	const icon = 40

	// The middle of the icons lines up with the middle of the letters.
	top := y - icon/2 - r.faces.body.Metrics().CapHeight.Ceil()/2

	if house != nil {
		draw.CatmullRom.Scale(dst, image.Rect(x, top, x+icon, top+icon),
			house, house.Bounds(), draw.Over, nil)
		x += icon + 10
	}

	drawText(dst, r.faces.body, t.Head, x, y, r.look.Palette.Muted)
	x += font.MeasureString(r.faces.body, t.Head).Ceil() + 16

	if t.Power != "" {
		x += r.badge(dst, false, x, top, icon, t.Power) + 6
	}

	if t.Armor != "" {
		r.badge(dst, true, x, top, icon, t.Armor)
	}
}

// paragraphs draws the paragraphs of body from y down, and stops at bottom.
// If text is left over, the last line ends with an ellipsis. It returns the
// y of the next line.
func (r *Renderer) paragraphs(dst draw.Image, body string, x, y, width, bottom int) int {
	var lines []string

	for para := range strings.SplitSeq(body, "\n") {
		if len(lines) > 0 {
			lines = append(lines, "")
		}

		lines = append(lines, wrap(r.faces.body, para, width)...)
	}

	for i, line := range lines {
		if line == "" {
			y += 10

			continue
		}

		if y > bottom {
			break
		}

		if y+38 > bottom && i < len(lines)-1 {
			line = strings.TrimRight(line, " .,;:") + "…"
		}

		drawText(dst, r.faces.body, line, x, y, r.look.Palette.Text)
		y += 38
	}

	return y
}

func (r *Renderer) store(key string, img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 82}); err != nil {
		return nil, err
	}

	r.drawn.put(key, buf.Bytes())

	return buf.Bytes(), nil
}

// load fetches and decodes the card images, a few at a time. An image that
// fails to load is nil.
func (r *Renderer) load(ctx context.Context, urls []string) []image.Image {
	out := make([]image.Image, len(urls))

	var wg sync.WaitGroup

	for i, u := range urls {
		if u == "" {
			continue
		}

		if img, ok := r.cards.get(u); ok {
			out[i] = img

			continue
		}

		wg.Go(func() {
			if err := r.fetch.Acquire(ctx, 1); err != nil {
				return
			}
			defer r.fetch.Release(1)

			img, err := r.get(ctx, u)
			if err != nil {
				return
			}

			r.cards.put(u, img)
			out[i] = img
		})
	}

	wg.Wait()

	return out
}

var errStatus = errors.New("og: card image status")

func (r *Renderer) get(ctx context.Context, u string) (image.Image, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w %d: %s", errStatus, resp.StatusCode, u)
	}

	return webp.Decode(io.LimitReader(resp.Body, maxImage))
}

func drawText(dst draw.Image, f font.Face, s string, x, y int, c color.Color) {
	d := font.Drawer{Dst: dst, Src: image.NewUniform(c), Face: f, Dot: fixed.P(x, y)}
	d.DrawString(s)
}

// wrap splits s into lines that fit in width pixels.
func wrap(f font.Face, s string, width int) []string {
	var (
		out  []string
		line string
	)

	for w := range strings.FieldsSeq(s) {
		next := strings.TrimSpace(line + " " + w)
		if line != "" && font.MeasureString(f, next).Ceil() > width {
			out = append(out, line)
			next = w
		}

		line = next
	}

	if line != "" {
		out = append(out, line)
	}

	return out
}

// listSep separates the items of a list line: "CotA #048 · Disc #051".
const listSep = " · "

// wrapList splits a list line into lines that fit in width pixels. It breaks
// only between items, so no line starts with the separator.
func wrapList(f font.Face, s string, width int) []string {
	var (
		out  []string
		line string
	)

	for item := range strings.SplitSeq(s, listSep) {
		if item == "" {
			continue
		}

		next := item
		if line != "" {
			next = line + listSep + item
		}

		if line != "" && font.MeasureString(f, next).Ceil() > width {
			out = append(out, line)
			next = item
		}

		line = next
	}

	if line != "" {
		out = append(out, line)
	}

	return out
}

// lru is a small cache that drops the least recently used entry.
type lru[V any] struct {
	mu    sync.Mutex
	max   int
	order []string
	items map[string]V
}

func newLRU[V any](n int) *lru[V] {
	return &lru[V]{max: n, items: map[string]V{}}
}

func (c *lru[V]) get(k string) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	v, ok := c.items[k]
	if ok {
		c.touch(k)
	}

	return v, ok
}

func (c *lru[V]) put(k string, v V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.items[k]; !ok && len(c.order) >= c.max {
		delete(c.items, c.order[0])
		c.order = c.order[1:]
	}

	c.items[k] = v
	c.touch(k)
}

func (c *lru[V]) touch(k string) {
	for i, o := range c.order {
		if o == k {
			c.order = append(c.order[:i], c.order[i+1:]...)

			break
		}
	}

	c.order = append(c.order, k)
}

// galleryLook returns the Cards spec of keyforge-ui without cards: the
// fonts, the colors, the title and the host.
func galleryLook() (preview.Spec, error) {
	app, ok := kfui.AppByID(kfui.Gallery)
	if !ok {
		return preview.Spec{}, errors.New("og: no Cards app in keyforge-ui")
	}

	look := kfpreview.Looks[kfui.Gallery]
	look.Cards = nil

	return kfpreview.Spec(context.Background(), app, look, nil)
}

// errTileCard is the error of a random tile with a card image that did not
// load.
var errTileCard = errors.New("og: a card image of the tile did not load")

// TileSpec returns the spec of the random tile of the landing page: the
// Cards look of keyforge-ui with these cards in its fan. It fails if a card
// image does not load, so a tile never shows missing art.
func (r *Renderer) TileSpec(ctx context.Context, urls []string) (preview.Spec, error) {
	s := r.look
	s.Cards = r.load(ctx, urls)

	for _, img := range s.Cards {
		if img == nil {
			return preview.Spec{}, errTileCard
		}
	}

	return s, nil
}
