// Command uicheck drives the search page in headless Chrome and checks the
// parts that the Go tests do not reach: the layout at a desk width and a
// phone width, the size slider, the card view, and the filter marks. Run it
// with `mage ui:check`, which starts a local server with the fixture dataset.
//
// It is its own module, so the site's module does not depend on chromedp.
package main

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

func main() {
	base := flag.String("base", "http://localhost:8080", "the URL of the site")
	out := flag.String("out", "tmp/ui", "the directory for the screenshots")
	flag.Parse()

	if err := os.MkdirAll(*out, 0o750); err != nil {
		fmt.Println("ERROR", err)
		os.Exit(1)
	}

	failed := false
	for _, w := range []width{{"wide", 1280, 900, false}, {"narrow", 390, 844, true}} {
		if !run(*base, *out, w) {
			failed = true
		}
	}

	if failed {
		fmt.Println("FAILED")
		os.Exit(1)
	}

	fmt.Println("ALL UI CHECKS PASS")
}

// width is one screen size.
type width struct {
	name   string
	w, h   int64
	mobile bool
}

// checker runs the checks at one width.
type checker struct {
	ctx    context.Context
	base   string
	out    string
	w      width
	failed bool
	guard  *liveGuard
}

func run(base, out string, w width) bool {
	actx, cancel := chromedp.NewExecAllocator(
		context.Background(),
		chromedp.DefaultExecAllocatorOptions[:]...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(actx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()

	c := &checker{ctx: ctx, base: base, out: out, w: w}

	chromedp.ListenTarget(ctx, func(ev any) {
		switch e := ev.(type) {
		case *runtime.EventConsoleAPICalled:
			if e.Type == "error" {
				for _, a := range e.Args {
					c.fail("console error", string(a.Value)+" "+a.Description)
				}
			}
		case *runtime.EventExceptionThrown:
			c.fail(
				"exception",
				e.ExceptionDetails.Text+" "+e.ExceptionDetails.Exception.Description,
			)
		}
	})

	var guard *liveGuard
	if localSite(base) {
		guard = newLiveGuard([]string{base}, maps.Clone(accountStubs))
		c.must(guard.start(ctx))
		c.guard = guard
	}

	c.must(chromedp.Run(ctx, emulation.SetDeviceMetricsOverride(w.w, w.h, 2, w.mobile)))
	c.scheme("dark")

	// A headless Chrome has no mouse, so the focus of the search bar (which
	// asks for a hover and a fine pointer) would not run.
	c.must(chromedp.Run(ctx, chromedp.ActionFunc(func(ctx context.Context) error {
		_, err := page.AddScriptToEvaluateOnNewDocument(deskPointer).Do(ctx)

		return err
	})))

	// The first visit opens the quick examples. The check runs first, so the
	// other checks start with them seen.
	c.introDialog()
	c.pageRenders()
	c.loadFocus()
	c.marks()
	c.slider()
	c.sliderKeepsItsPlace()
	c.facetCountsMatch()
	c.header()
	c.themeDialog()
	c.aboutDialog()
	c.helpDialog()
	c.noScriptMode()
	c.notFound()
	c.tileLinks()
	c.flagsAndChips()
	c.activeHighlight()

	if !w.mobile {
		c.longPress()
	}
	c.typeOrder()
	c.limit()
	c.redemption()
	c.cardFilters()
	c.textChanges()
	c.cardPage()
	c.arrowSteps()
	c.facetSort()
	c.errorFloats()
	c.sortPanel()
	c.houseVariants()
	c.iconSizes()
	c.modes()

	if !w.mobile {
		c.headerOneLine()
	}

	c.browsePage()

	if w.mobile {
		c.cardViewHoldsScroll()
		c.phoneFacets()
		c.scrolledHeader()
	}

	c.noLiveRequests(guard)

	// A deployed site has no /dev/sign-in.
	if guard != nil {
		c.signedIn()
	}

	return !c.failed
}

func (c *checker) fail(label, got string) {
	c.failed = true
	fmt.Printf("FAIL %s %s: %s\n", c.w.name, label, got)
}

func (c *checker) expect(label string, ok bool, got string) {
	if !ok {
		c.fail(label, got)

		return
	}

	fmt.Printf("PASS %s %s: %s\n", c.w.name, label, got)
}

func (c *checker) must(err error) {
	if err != nil {
		fmt.Printf("ERROR %s: %v\n", c.w.name, err)
		os.Exit(1)
	}
}

func (c *checker) wait(d time.Duration) { c.must(chromedp.Run(c.ctx, chromedp.Sleep(d))) }

func (c *checker) eval(js string) string {
	var s string
	c.must(chromedp.Run(c.ctx, chromedp.Evaluate(js, &s)))

	return s
}

// open loads a page and waits for the body. It does not wait for the load
// event: the images and the fonts come from the public bucket, and a slow
// bucket would hold every step.
func (c *checker) open(path string) {
	c.must(chromedp.Run(
		c.ctx,
		chromedp.ActionFunc(func(ctx context.Context) error {
			_, _, errText, _, err := page.Navigate(c.base + path).Do(ctx)
			if err == nil && errText != "" {
				err = fmt.Errorf("navigate %s: %s", path, errText)
			}

			return err
		}),
		chromedp.WaitReady("body"),
	))
	c.wait(700 * time.Millisecond)
}

func (c *checker) search(q string) { c.open("/?q=" + url.QueryEscape(q)) }

func (c *checker) shot(name string) {
	var b []byte
	c.must(
		chromedp.Run(c.ctx, chromedp.Sleep(400*time.Millisecond), chromedp.CaptureScreenshot(&b)),
	)
	c.must(os.WriteFile(filepath.Join(c.out, c.w.name+"-"+name+".png"), b, 0o600))
}

func (c *checker) click(sel string) {
	c.must(chromedp.Run(c.ctx, chromedp.Click(sel, chromedp.ByQuery)))
	c.wait(900 * time.Millisecond)
}

func (c *checker) bar() string { return c.eval(`document.getElementById('q')?.value || ''`) }

// pageRenders checks that the page shows tiles and the sidebar.
func (c *checker) pageRenders() {
	c.search("")
	n := c.eval(`String(document.querySelectorAll('.grid .tile').length)`)
	c.expect("page shows tiles", n != "0" && n != "", n+" tiles")
	f := c.eval(`String(document.querySelectorAll('.mk-facet').length)`)
	c.expect("page shows facets", f != "0", f+" facets")
	c.shot("page")
}

// marked returns "label=state" for each marked row of a facet.
// loadFocus checks that the search page puts the caret in the bar on a
// screen with a mouse, without the completion list. A key opens the list.
func (c *checker) loadFocus() {
	c.open("/")
	got := c.eval(`(document.activeElement?.id || 'none') + ' ' + ` +
		`(document.getElementById('ac')?.hidden ? 'closed' : 'open')`)
	// The headless browser has a mouse at each width, so the narrow page
	// focuses the bar too. A phone skips the focus by its media query.
	c.expect("the search page focuses the bar without the list", got == "q closed", got)
	c.must(chromedp.Run(c.ctx, chromedp.SendKeys("#q", "h")))
	c.wait(300 * time.Millisecond)
	got = c.eval(`document.getElementById('ac')?.hidden ? 'closed' : 'open'`)
	c.expect("a key in the bar opens the list", got == "open", got)

	// Esc steps out of the bar: the first closes the list, the second
	// leaves the bar, and the query stays.
	state := `(document.activeElement?.id || 'none') + ' ' + ` +
		`(document.getElementById('ac')?.hidden ? 'closed' : 'open') + ' ' + document.getElementById('q').value`
	c.must(chromedp.Run(c.ctx, chromedp.KeyEvent(kb.Escape)))
	c.wait(200 * time.Millisecond)
	got = c.eval(state)
	c.expect("the first Esc closes the list", got == "q closed h", got)
	c.must(chromedp.Run(c.ctx, chromedp.KeyEvent(kb.Escape)))
	c.wait(200 * time.Millisecond)
	got = c.eval(state)
	c.expect("the second Esc leaves the bar", got == "none closed h", got)
}

func (c *checker) marked(name string) string {
	return c.eval(
		`(() => { const sec = [...document.querySelectorAll('.mk-facet')].find(s => s.querySelector('h2')?.innerText.trim().toLowerCase() === '` + name + `'); if (!sec) return 'none'; return [...sec.querySelectorAll('a.active, a.excluded')].map(a => a.querySelector('.mk-facet-label').innerText.trim() + '=' + (a.classList.contains('active') ? 'active' : 'excluded')).join('|') })()`,
	)
}

// marks checks the active filter marks of the sidebar.
func (c *checker) marks() {
	c.search("h:dis,logos")
	m := c.marked("house")
	c.expect("comma list marks both houses",
		strings.Contains(m, "Dis=active") && strings.Contains(m, "Logos=active"), m)

	c.search("-house:dis")
	m = c.marked("house")
	c.expect("negated house is struck", m == "Dis=excluded", m)

	c.openFilters()
	c.click(".mk-facet a.excluded")
	q := c.bar()
	c.expect("click removes the exclusion", !strings.Contains(q, "dis"), q)

	// An Alt-click on a facet value excludes it.
	c.search("")
	c.eval(
		`(() => { document.querySelector('.mk-facet a[data-term^="h:"]').dispatchEvent(new MouseEvent('click', {bubbles: true, cancelable: true, altKey: true})); return '' })()`,
	)
	c.wait(900 * time.Millisecond)
	q = c.bar()
	c.expect("facet Alt-click excludes the value", strings.HasPrefix(q, "-h"), q)
}

// columns returns the number of grid columns.
func (c *checker) columns() string {
	return c.eval(
		`String(getComputedStyle(document.querySelector('.grid')).gridTemplateColumns.split(' ').length)`,
	)
}

func (c *checker) setSlider(v int) {
	c.eval(
		fmt.Sprintf(
			`(() => { const s = document.getElementById('size'); s.value = '%d'; s.dispatchEvent(new Event('input', {bubbles: true})); return '' })()`,
			v,
		),
	)
	c.wait(200 * time.Millisecond)
}

// slider checks the size slider: on a phone it sets 7 to 1 columns.
func (c *checker) slider() {
	c.search("")

	if c.w.mobile {
		r := c.eval(
			`(() => { const s = document.getElementById('size'); return s.min + '-' + s.max })()`,
		)
		c.expect("phone slider range", r == "1-7", r)

		for v, want := range map[int]string{1: "7", 4: "4", 7: "1"} {
			c.setSlider(v)
			got := c.columns()
			c.expect(fmt.Sprintf("phone slider %d", v), got == want, got+" columns")
		}

		c.setSlider(6)

		return
	}

	c.setSlider(120)
	small := c.columns()
	c.setSlider(300)
	large := c.columns()
	c.expect(
		"desk slider changes the columns",
		atoi(small) > atoi(large) && atoi(large) > 0,
		small+" then "+large,
	)
	c.setSlider(180)
}

// zoomOpen reports whether the card view is open.
func (c *checker) zoomOpen() bool {
	return c.eval(
		`String(!!document.getElementById('zoom') && !document.getElementById('zoom').hidden)`,
	) == "true"
}

func (c *checker) buttonState(sel string) string {
	return c.eval(
		`(() => { const b = document.querySelector('` + sel + `'); if (!b) return 'missing'; return b.classList.contains('active') ? 'active' : b.classList.contains('excluded') ? 'excluded' : 'none' })()`,
	)
}

// cardSteps checks the step buttons of the card view of the first result:
// no Previous, a Next that opens the second result, and a Previous there
// that opens the first result again.
func (c *checker) cardSteps() {
	state := `(() => { const z = document.getElementById('zoom'); ` +
		`return z.querySelector('.mk-peek-prev').hidden + ' ' + z.querySelector('.mk-peek-next').hidden })()`
	c.expect(
		"the first result has a Next button only",
		c.eval(state) == "true false",
		c.eval(state),
	)

	count := c.eval(`document.querySelector('#zoom .zoom-count')?.textContent || ''`)
	c.expect("the step bar shows the place of the card", strings.HasPrefix(count, "1 / "), count)

	if c.w.mobile {
		// The bar sticks to the bottom of the screen, under the card view.
		bar := c.eval(
			`(() => { const r = document.querySelector('#zoom .zoom-bar').getBoundingClientRect(); ` +
				`return r.height > 0 && r.bottom <= innerHeight + 1 ? 'ok' : r.top + ' ' + r.bottom + ' ' + innerHeight })()`,
		)
		c.expect("the step bar is on the screen", bar == "ok", bar)
		c.shot("card-steps")
	}

	first := c.eval(`document.getElementById('zoom').dataset.card`)
	c.jsClick("#zoom .mk-peek-next")
	c.waitFor("Next opens the second result",
		`document.getElementById('zoom')?.dataset.card !== '`+first+`'`)
	c.expect("the second result has a Previous button",
		strings.HasPrefix(c.eval(state), "false"), c.eval(state))

	c.jsClick("#zoom .mk-peek-prev")
	c.waitFor("Previous opens the first result",
		`document.getElementById('zoom')?.dataset.card === '`+first+`'`)
}

// cardFilters checks the filter buttons of the card view.
func (c *checker) cardFilters() {
	c.search("is:reprint")
	c.click(".grid .tile")
	c.expect("card view opens", c.zoomOpen(), "")
	c.cardSteps()

	// The first reprint is a creature in the fixture and an action in the
	// live data, so the check reads the term from the button.
	typeBtn := `#zoom .cv-filter[data-term^="type:"]`
	term := c.eval(`document.querySelector('` + typeBtn + `')?.dataset.term || ''`)
	c.jsClick(typeBtn)
	q := c.bar()
	c.expect("type click adds the term", term != "" && strings.Contains(q, term), term+" in "+q)
	c.expect("card view stays open", c.zoomOpen(), "")

	// The value is a link to its browse page, and the click filtered in
	// place. The card view has no Browse line.
	link := c.eval(
		`document.querySelector('` + typeBtn + `')?.tagName + ' ' + ` +
			`document.querySelector('` + typeBtn + `')?.getAttribute('href') + ' ' + ` +
			`location.pathname + ' ' + !!document.querySelector('#zoom .browse')`,
	)
	f := strings.Fields(link)
	c.expect(
		"type value links to its browse page and filters in place",
		len(f) == 4 && f[0] == "A" && strings.HasPrefix(f[1], "/type/") &&
			!strings.HasPrefix(f[2], "/type/") && f[3] == "false",
		link,
	)
	c.expect("type value is marked", c.buttonState(typeBtn) == "active", c.buttonState(typeBtn))

	// The filter morphs the card view. A step button still shows: the
	// filtered results have more than one card.
	c.waitFor("a step button shows after the filter",
		`[...document.querySelectorAll('#zoom .mk-peek-step')].some((b) => !b.hidden)`)
	c.shot("card-filter")

	c.jsClick(typeBtn)
	q = c.bar()
	c.expect("second click removes the term", !strings.Contains(q, "type:"), q)

	// An Alt-click excludes the value.
	houseBtn := `#zoom .cv-filter[data-term^="house:"]`
	c.eval(
		`(() => { document.querySelector('` + houseBtn + `').dispatchEvent(new MouseEvent('click', {bubbles: true, cancelable: true, altKey: true})); return '' })()`,
	)
	c.wait(900 * time.Millisecond)
	q = c.bar()
	c.expect("Alt-click excludes the house", strings.Contains(q, "-house:"), q)
	c.expect(
		"house value is struck",
		c.buttonState(houseBtn) == "excluded",
		c.buttonState(houseBtn),
	)
	c.jsClick(houseBtn)
	q = c.bar()
	c.expect("click removes the exclusion", !strings.Contains(q, "house:"), q)

	// The set chip switches the printing. The funnel next to it filters.
	shown := c.eval(
		`document.querySelector('#zoom .kf-cv-print.active[data-print]')?.dataset.print || ''`,
	)
	c.jsClick(`#zoom .kf-cv-print[data-print]:not(.active)`)
	shown2 := c.eval(
		`document.querySelector('#zoom .kf-cv-print.active[data-print]')?.dataset.print || ''`,
	)
	c.expect(
		"set chip switches the printing",
		shown2 != shown && shown2 != "",
		shown+" then "+shown2,
	)
	c.expect("set chip does not filter", !strings.Contains(c.bar(), "set:"), c.bar())
	c.jsClick(`#zoom .set-filter`)
	q = c.bar()
	c.expect("funnel adds the set", strings.Contains(q, "set:"), q)

	// An artist adds its term; the query keeps its other terms.
	a := c.eval(
		`String(!!document.querySelector('#zoom .kf-cv-artist:not([hidden]) .cv-filter')) + " " + [...document.querySelectorAll('#zoom .kf-cv-artist')].map(e => e.dataset.print + (e.hidden ? "h" : "v")).join(",") + " active=" + document.querySelector('#zoom .kf-cv-print.active[data-print]')?.dataset.print`,
	)
	if strings.HasPrefix(a, "true") {
		c.jsClick(`#zoom .kf-cv-artist:not([hidden]) .cv-filter`)
		q = c.bar()
		c.expect(
			"artist adds to the query",
			strings.Contains(q, "artist:") && strings.Contains(q, "set:"),
			q,
		)
	}

	// Closing the card view shows the new results.
	c.must(chromedp.Run(c.ctx, chromedp.KeyEvent("\x1b")))
	c.wait(600 * time.Millisecond)
	u := c.eval(`location.pathname + location.search`)
	c.expect(
		"closed card view drops the card",
		!c.zoomOpen() && !strings.Contains(u, "card"), u,
	)
	c.expect("URL has the new query", strings.Contains(u, "set"), u)
}

// cardViewHoldsScroll checks that a drag on the card view's backdrop does
// not scroll the page under it.
func (c *checker) cardViewHoldsScroll() {
	c.search("")
	c.setSlider(7)
	c.eval(`(() => { window.scrollTo(0, 600); return '' })()`)
	c.wait(300 * time.Millisecond)
	c.click(".grid .tile")

	before := c.eval(`String(window.scrollY)`)
	c.must(chromedp.Run(c.ctx, chromedp.ActionFunc(func(ctx context.Context) error {
		return input.DispatchMouseEvent(input.MouseWheel, 20, float64(c.w.h-24)).
			WithDeltaY(800).
			Do(ctx)
	})))
	c.wait(600 * time.Millisecond)
	after := c.eval(`String(window.scrollY)`)
	c.expect("card view holds the page", before == after && before != "0", before+" then "+after)

	// On a touch screen the scroll lock of mklv-ui also holds the page: a
	// drag on the card view does not move the cards under it.
	if c.w.mobile {
		c.must(chromedp.Run(c.ctx, emulation.SetTouchEmulationEnabled(true)))
		c.wait(300 * time.Millisecond)
		got := c.eval(
			`[matchMedia('(pointer: coarse)').matches, getComputedStyle(document.documentElement).overflow, document.documentElement.classList.contains('mk-locked')].join(' ')`,
		)
		c.expect("touch: the page is locked",
			got == "true hidden true", got)

		before := c.eval(`String(window.scrollY)`)
		x, y := 20.0, float64(c.w.h-40)
		pt := func(y float64) []*input.TouchPoint { return []*input.TouchPoint{{X: x, Y: y}} }
		c.must(chromedp.Run(c.ctx,
			input.DispatchTouchEvent(input.TouchStart, pt(y)),
			input.DispatchTouchEvent(input.TouchMove, pt(y-150)),
			input.DispatchTouchEvent(input.TouchMove, pt(y-300)),
			input.DispatchTouchEvent(input.TouchEnd, []*input.TouchPoint{}),
		))
		c.wait(600 * time.Millisecond)
		after := c.eval(`String(window.scrollY)`)
		c.expect(
			"touch: a drag on the card view does not scroll the page",
			before == after,
			before+" then "+after,
		)
		c.must(chromedp.Run(c.ctx, emulation.SetTouchEmulationEnabled(false)))
	}

	c.setSlider(6)
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)

	return n
}

// cardPage checks the card page: the link preview tags that a chat app
// reads, and the card view that it opens.
func (c *checker) cardPage() {
	id := c.evalAsync(
		`(async () => { const r = await fetch('/api/cards?q=' + encodeURIComponent('n:troll')); const j = await r.json(); return j.cards[0].id })()`,
	)
	html := c.evalAsync(
		`(async () => { const r = await fetch('/card/` + id + `'); return await r.text() })()`,
	)
	tags := []string{
		`property="og:title" content="Troll"`,
		`property="og:description" content="Brobnar · Creature · P 8`,
		"Reap:",
	}
	// A printing with an image gives the preview image.
	if strings.Contains(html, `id="zoom-img"`) {
		tags = append(tags,
			`property="og:image" content="http`,
			`property="og:image:width" content="1200"`,
			`property="og:image:height" content="630"`,
			`name="twitter:card" content="summary_large_image"`,
		)
	}

	for _, tag := range tags {
		c.expect("card page has "+tag, strings.Contains(html, tag), id)
	}

	// The preview has no flavor text. The card view on the page has it.
	desc := html
	if _, after, ok := strings.Cut(html, `property="og:description" content="`); ok {
		desc, _, _ = strings.Cut(after, `"`)
	}

	c.expect("the preview has no flavor text", !strings.Contains(desc, "feed it"), desc)

	c.open("/card/" + id)
	u := c.eval(`location.pathname + location.search`)
	c.expect("card page opens the card view", c.zoomOpen() && u == "/card/"+id, u)
	c.must(chromedp.Run(c.ctx, chromedp.KeyEvent("\x1b")))
	c.wait(500 * time.Millisecond)
	u = c.eval(`location.pathname + location.search`)
	c.expect("closing the card page shows the search", !c.zoomOpen() && u == "/", u)
}

// evalAsync runs a script that returns a promise and returns its value.
func (c *checker) evalAsync(js string) string {
	var s string
	c.must(
		chromedp.Run(
			c.ctx,
			chromedp.Evaluate(js, &s, func(p *runtime.EvaluateParams) *runtime.EvaluateParams {
				return p.WithAwaitPromise(true)
			}),
		),
	)

	return s
}

// waitFor runs a script every 100 ms until it returns true, for up to 5
// seconds. It fails the check named label if the script never returns true.
func (c *checker) waitFor(label, js string) {
	for range 50 {
		var ok bool
		c.must(chromedp.Run(c.ctx, chromedp.Evaluate(js, &ok)))
		if ok {
			return
		}

		c.wait(100 * time.Millisecond)
	}

	c.fail(label, "timed out: "+js)
}

// jsClick clicks the first element that matches the selector with a script,
// so a missing element fails the check at once instead of waiting.
func (c *checker) jsClick(sel string) {
	ok := c.eval(
		`(() => { const e = document.querySelector('` + sel + `'); if (!e) return 'missing'; e.click(); return 'ok' })()`,
	)
	if ok != "ok" {
		c.fail("click "+sel, ok)

		return
	}

	c.wait(900 * time.Millisecond)
}

// textChanges checks the text of each printing: is:changed opens on a
// printing with the change icon, a set chip switches the card text, and
// "All sets" shows every printing with the changed words marked.
func (c *checker) textChanges() {
	c.search("is:changed")
	c.click(".grid .tile")
	c.expect("is:changed opens a card", c.zoomOpen(), "")

	off := c.eval(
		`(() => { const b = document.querySelector("#zoom .set-filter"); const p = b?.querySelector("path"); if (!p) return "none"; const r = b.getBoundingClientRect(), q = p.getBoundingClientRect(); return Math.max(Math.abs((r.left + r.right - q.left - q.right) / 2), Math.abs((r.top + r.bottom - q.top - q.bottom) / 2)).toFixed(2) })()`,
	)
	d, err := strconv.ParseFloat(off, 64)
	c.expect("the set funnel is centered within 1px", err == nil && d <= 1, off)

	icon := c.eval(`String(!!document.querySelector('#zoom .kf-cv-print.active .kf-cv-changed'))`)
	c.expect("the shown printing has the change icon", icon == "true", icon)

	shown := `[...document.querySelectorAll('#zoom .kf-cv-text')].filter(e => !e.hidden)`
	n := c.eval(`String(` + shown + `.length)`)
	c.expect("one card text shows", n == "1", n)

	before := c.eval(shown + `[0]?.dataset.print || ''`)
	c.jsClick(`#zoom .kf-cv-print[data-print]:not(.active)`)
	after := c.eval(shown + `[0]?.dataset.print || ''`)
	c.expect("a set chip switches the card text", after != "" && after != before, before+" "+after)

	c.jsClick(`#zoom .all-sets-toggle`)
	open := c.eval(`String(!document.getElementById('all-sets')?.hidden)`)
	c.expect("All sets opens", open == "true", open)

	figs := c.eval(`String(document.querySelectorAll('#all-sets figure').length)`)
	c.expect("All sets shows every printing", atoi(figs) >= 2, figs)

	marks := c.eval(`String(document.querySelectorAll('#all-sets mark.kf-cv-diff').length)`)
	c.expect("All sets marks the changed words", atoi(marks) >= 1, marks)
	c.shot("all-sets")

	c.jsClick(`#zoom .mk-card-close`)
}

// typeQuery types a query into the search bar, as a user does, so the
// results change without a page load.
func (c *checker) typeQuery(q string) {
	c.eval(fmt.Sprintf(
		`(() => { const i = document.getElementById('q'); i.value = %q; i.dispatchEvent(new Event('input', {bubbles: true})); return '' })()`,
		q,
	))
	c.wait(1800 * time.Millisecond)
}

// sliderState returns the slider value and its filled part.
func (c *checker) sliderState() string {
	return c.eval(
		`(() => { const s = document.getElementById('size'); return s.min + '-' + s.max + ':' + s.value + ':' + s.style.getPropertyValue('--fill') })()`,
	)
}

// sliderKeepsItsPlace checks that a search does not move the slider's thumb.
func (c *checker) sliderKeepsItsPlace() {
	c.search("")

	v := 260
	if c.w.mobile {
		v = 5
	}

	c.setSlider(v)
	before := c.sliderState()
	c.typeQuery("h:dis")
	after := c.sliderState()
	c.expect("slider keeps its place after a search", before == after, before+" then "+after)
}

// count returns the total of the results: the number before limit:N, so
// "10 of 2,457" is 2457.
func (c *checker) count() int {
	s := c.eval(`document.querySelector('.count')?.innerText || ''`)
	f := strings.Fields(strings.ReplaceAll(s, ",", ""))
	n := 0

	for _, w := range f {
		if v := atoi(w); v > 0 {
			n = v
		}
	}

	return n
}

// facetRow returns the label and count of the first row of a facet that the
// query does not filter on, or "".
func (c *checker) facetRow(name string) (string, int) {
	s := c.eval(
		`(() => { const sec = [...document.querySelectorAll('.mk-facet')].find(s => s.querySelector('h2')?.innerText.trim().toLowerCase() === '` + name + `'); if (!sec) return ''; const a = sec.querySelector('a:not(.active):not(.excluded)'); if (!a) return ''; a.setAttribute('data-check', '1'); return a.querySelector('.mk-facet-label').innerText.trim() + '|' + a.querySelector('.mk-facet-n').innerText.trim() })()`,
	)

	label, n, ok := strings.Cut(s, "|")
	if !ok {
		return "", 0
	}

	return label, atoi(strings.ReplaceAll(n, ",", ""))
}

// facetCountsMatch checks that a facet count is the number of results that
// a click on the value finds.
func (c *checker) facetCountsMatch() {
	facets := []string{
		"house", "type", "rarity", "set", "keyword", "ability", "trait", "artist", "flags",
		"power",
	}

	// A query whose value the data does not have gives an error page with
	// no facets, so its rows are skipped.
	for _, q := range []string{
		"", "type:reference", "h:redemption", "s:wc", "is:anomaly", "r:anomaly",
		"is:eviltwin", "k:assault", "-h:dis", "-h:brobnar,logos t:creature",
		"sort:random limit:10",
	} {
		for _, name := range facets {
			c.search(q)

			label, n := c.facetRow(name)
			if label == "" {
				continue
			}

			// The swap of the results replaces the marked row, so the mark
			// goes away when the new results are on the page.
			before := c.eval(`location.search`)
			c.eval(
				`(() => { document.querySelector('.mk-facet a[data-check="1"]').click(); return '' })()`,
			)
			c.waitFor(
				"results after a facet click",
				`location.search !== `+strconv.Quote(before)+
					` && !document.querySelector('[data-check]') && !!document.querySelector('.count')`,
			)
			got := c.count()
			c.expect(
				fmt.Sprintf("%q: %s %s count matches its click", q, name, label),
				got == n,
				fmt.Sprintf("facet %d, results %d", n, got),
			)
		}
	}
}

// flagsAndChips checks the Flags facet and the set names of the card view.
func (c *checker) flagsAndChips() {
	c.search("")

	flags := c.eval(
		`(() => { const sec = [...document.querySelectorAll('.mk-facet')].find(s => s.querySelector('h2')?.innerText.trim().toLowerCase() === 'flags'); return sec ? [...sec.querySelectorAll('.mk-facet-label')].map(l => l.innerText.trim()).join('|') : '' })()`,
	)
	c.expect(
		"flags facet shows flag names",
		flags != "" && !strings.Contains(flags, "tokencreature"),
		flags,
	)

	c.search("is:reprint")
	c.click(".grid .tile")
	chip := c.eval(`document.querySelector('#zoom .kf-cv-set-row')?.innerText.trim() || ''`)
	name := c.eval(`document.querySelector('#zoom .kf-cv-set-row')?.title || ''`)
	c.expect(
		"set row spells out the set name",
		chip != "" && strings.HasPrefix(name, chip),
		chip+" / "+name,
	)
}

// activeRow returns how the marked row of a facet looks: its label, the
// remove mark, and its background, or "none".
func (c *checker) activeRow(name string) string {
	return c.eval(
		`(() => { const sec = [...document.querySelectorAll('.mk-facet')].find(s => s.querySelector('h2')?.innerText.trim().toLowerCase() === '` + name + `'); const a = sec?.querySelector('a.active'); if (!a) return 'none'; const bg = getComputedStyle(a).backgroundColor; return a.querySelector('.mk-facet-label').innerText.trim() + '|' + (a.querySelector('.x') ? 'x' : 'no-x') + '|' + (bg !== 'rgba(0, 0, 0, 0)' && bg !== 'transparent' ? 'filled' : 'clear') })()`,
	)
}

// activeHighlight checks that an active filter is clearly marked in the
// sidebar, also after the results change by typing and by a click.
func (c *checker) activeHighlight() {
	c.search("h:dis")
	got := c.activeRow("house")
	// A marked row has no remove mark: the user wants the count in place.
	c.expect("active house is highlighted", got == "Dis|no-x|filled", got)

	c.typeQuery("h:dis t:creature")
	got = c.activeRow("house") + " " + c.activeRow("type")
	c.expect("highlight after typing", got == "Dis|no-x|filled Creature|no-x|filled", got)

	c.search("")
	label, _ := c.facetRow("flags")
	c.jsClick(`.mk-facet a[data-check="1"]`)
	c.wait(1200 * time.Millisecond)
	got = c.activeRow("flags")
	c.expect("highlight after a click", strings.HasPrefix(got, label+"|no-x|filled"), got)
	c.shot("active")
}

// longPress checks that a long press on a sidebar value excludes it at
// once, and that the release adds no second toggle.
func (c *checker) longPress() {
	c.search("")
	label, _ := c.facetRow("house")
	box := c.eval(
		`(() => { const a = document.querySelector('.mk-facet a[data-check="1"]'); a.scrollIntoView({block: 'center'}); const r = a.getBoundingClientRect(); return (r.left + r.width / 2) + ' ' + (r.top + r.height / 2) })()`,
	)

	var x, y float64
	if _, err := fmt.Sscan(box, &x, &y); err != nil {
		c.fail("long press target", box)

		return
	}

	press := func(t input.MouseType) chromedp.Action {
		return input.DispatchMouseEvent(t, x, y).WithButton(input.Left).WithClickCount(1)
	}
	c.must(chromedp.Run(c.ctx, press(input.MousePressed)))
	c.wait(900 * time.Millisecond)
	c.must(chromedp.Run(c.ctx, press(input.MouseReleased)))
	c.wait(1500 * time.Millisecond)

	q := c.eval(`new URLSearchParams(location.search).get('q') || ''`)
	c.expect("a long press on "+label+" excludes it", strings.HasPrefix(q, "-house:"), q)
	c.search("")
}

// typeOrder checks that Reference is the last type.
func (c *checker) typeOrder() {
	c.search("")
	types := c.eval(
		`(() => { const sec = [...document.querySelectorAll('.mk-facet')].find(s => s.querySelector('h2')?.innerText.trim().toLowerCase() === 'type'); return sec ? [...sec.querySelectorAll('.mk-facet-label')].map(l => l.innerText.trim()).join('|') : '' })()`,
	)
	c.expect("reference is the last type",
		!strings.Contains(types, "Reference") || strings.HasSuffix(types, "Reference"), types)
}

// limit checks limit:N: N tiles, and the count shows N of the total.
func (c *checker) limit() {
	c.search("sort:random limit:10")
	count := c.eval(`document.querySelector('.count')?.innerText.replace(/\s+/g, ' ').trim() || ''`)
	tiles := c.eval(`String(document.querySelectorAll('.grid .tile').length)`)
	c.expect("limit:10 shows 10 of the total",
		strings.HasPrefix(count, "10 of ") && tiles == "10", count+", "+tiles+" tiles")
}

// redemption checks a Redemption printing: h:redemption shows it, and its
// set chip has the Redemption icon. The fixture has no Redemption printing.
func (c *checker) redemption() {
	c.search("h:redemption is:reprint")
	if c.eval(`String(document.querySelectorAll('.grid .tile').length)`) == "0" {
		fmt.Printf("SKIP %s redemption: no Redemption printings in the data\n", c.w.name)

		return
	}

	c.click(".grid .tile")
	icons := c.eval(
		`[...document.querySelectorAll('#zoom .kf-cv-print[data-print]')].map(b => b.querySelectorAll('.kf-cv-icon').length + ':' + b.title).join(' | ')`,
	)
	c.expect("a Redemption chip has the house icon", strings.Contains(icons, "Redemption"), icons)
	c.shot("redemption")
}

// zoomCard returns the ID of the card in the card view.
func (c *checker) zoomCard() string {
	return c.eval(`document.getElementById('zoom')?.dataset.card || ''`)
}

// arrowSteps checks that the arrow keys in the card view open the next and
// the previous result.
func (c *checker) arrowSteps() {
	c.search("")
	ids := c.eval(
		`[...document.querySelectorAll('.grid .tile')].slice(0, 2).map(t => t.dataset.id).join(' ')`,
	)
	c.click(".grid .tile")
	c.must(chromedp.Run(c.ctx, chromedp.KeyEvent(kb.ArrowRight)))
	c.wait(900 * time.Millisecond)
	next := c.zoomCard()
	c.must(chromedp.Run(c.ctx, chromedp.KeyEvent(kb.ArrowLeft)))
	c.wait(900 * time.Millisecond)
	back := c.zoomCard()
	c.expect(
		"the arrow keys step through the results",
		c.zoomOpen() && ids == back+" "+next,
		ids+" / "+back+" "+next,
	)

	// The swapped view still works: a filter click adds its term.
	typeBtn := `#zoom .cv-filter[data-term^="type:"]`
	c.jsClick(typeBtn)
	c.expect("a filter in the swapped view works", strings.Contains(c.bar(), "type:"), c.bar())
	c.jsClick(typeBtn)

	// r swaps in a random card and never closes the view.
	c.eval(
		`(() => { window.__closed = 0; new MutationObserver(() => { const z = document.getElementById("zoom"); if (!z || z.hidden) window.__closed++ }).observe(document.querySelector("main"), { subtree: true, childList: true, attributes: true, attributeFilter: ["hidden"] }); return "" })()`,
	)
	for range 3 {
		c.must(chromedp.Run(c.ctx, chromedp.KeyEvent("r")))
		c.wait(900 * time.Millisecond)
	}
	closed := c.eval(`String(window.__closed)`)
	c.expect("r keeps the card view open", c.zoomOpen() && closed == "0", closed+" closes")
	c.must(chromedp.Run(c.ctx, chromedp.KeyEvent("\x1b")))
	c.wait(600 * time.Millisecond)
	c.expect("one Esc closes the stepped card view", !c.zoomOpen(), c.eval(`location.search`))
}

// facetSort checks that a click on a facet heading changes the order of
// its values, and that a reload keeps the order.
func (c *checker) facetSort() {
	c.search("")
	head := `[...document.querySelectorAll('.mk-facet')].find(s => s.dataset.facet === 'Type')`
	state := func() string {
		return c.eval(
			`(() => { const s = ` + head + `; return s.querySelector('.mk-facet-sort').dataset.mode + ' ' + [...s.querySelectorAll('.mk-facet-values .mk-facet-label')].map(l => l.innerText.trim()).join(',') })()`,
		)
	}
	before := state()
	c.jsClick(`.mk-facet[data-facet="Type"] .mk-facet-sort`)
	c.jsClick(`.mk-facet[data-facet="Type"] .mk-facet-sort`)
	after := state()
	c.expect(
		"a heading click sorts the values Z to A",
		strings.HasPrefix(before, "natural ") && strings.HasPrefix(after, "ralpha Upgrade,"),
		before+" / "+after,
	)
	c.search("")
	kept := state()
	c.expect("a reload keeps the order", kept == after, kept)
	c.eval(`(() => { localStorage.removeItem('kfsearch.facetsort'); return '' })()`)
}

// errorFloats checks that a query error shows under the search bar and
// moves nothing on the page.
func (c *checker) errorFloats() {
	c.search("")
	pos := func() string {
		return c.eval(
			`(() => { const r = document.getElementById('results').getBoundingClientRect(); const q = document.getElementById('q').getBoundingClientRect(); return Math.round(q.top) + ',' + Math.round(r.top) })()`,
		)
	}
	before := pos()
	c.typeQuery("enhance:zzz")
	c.wait(600 * time.Millisecond)
	msg := c.eval(`document.getElementById('qerror')?.innerText.trim() || ''`)
	after := pos()
	c.expect("a query error shows", msg != "", msg)
	c.expect("a query error moves nothing", before == after, before+" then "+after)
	c.shot("query-error")
}

// sortPanel checks the sort chips: a chip adds its key, a second click
// turns it around, a third click removes it, and Default removes the sort.
func (c *checker) sortPanel() {
	c.search("")
	c.openFilters()
	chip := func(label string) string {
		return `[...document.querySelectorAll('.mk-facet[data-facet=Sort] a')].find(a => a.querySelector('.mk-facet-label').innerText.trim() === '` + label + `')`
	}
	click := func(label string) {
		c.eval(`(() => { ` + chip(label) + `.click(); return '' })()`)
		c.wait(900 * time.Millisecond)
	}
	click("Power")
	first := c.bar()
	click("Power")
	second := c.bar()
	mode := c.eval(
		`document.querySelector(".mk-facet[data-facet=Sort] a.active .mk-facet-mode")?.dataset.mode || ""`,
	)
	click("Rarity")
	third := c.bar()
	place := c.eval(
		`[...document.querySelectorAll(".mk-facet[data-facet=Sort] a")].filter(a => a.querySelector(".mk-facet-place")).map(a => a.querySelector(".mk-facet-label").innerText + a.querySelector(".mk-facet-place").innerText).sort().join(",")`,
	)
	click("Power")
	fourth := c.bar()
	click("Default")
	fifth := c.bar()
	got := strings.Join([]string{first, second, mode, third, place, fourth, fifth}, " / ")
	c.expect(
		"the sort chips add, turn, and remove keys",
		got == "sort:power / sort:-power / rcount / sort:-power,rarity / Power1,Rarity2 / sort:rarity / ",
		got,
	)
}

// houseVariants checks the house buttons of a set row: Dark Æmber Vault has
// a printing in Dis and in Logos of one Mass Mutation number. The buttons
// sit side by side, and a click shows that house's image.
func (c *checker) houseVariants() {
	c.open("/?card=dark-aember-vault")
	got := c.eval(
		`(() => { const vs = [...document.querySelectorAll('#zoom .kf-cv-variant')]; if (vs.length < 2) return 'variants: ' + vs.length; const a = vs[0].getBoundingClientRect(), b = vs[1].getBoundingClientRect(); const row = Math.abs(a.top - b.top) < 2 && b.left > a.left ? 'row' : 'stacked'; const square = Math.abs(a.width - a.height) < 1 ? 'square' : 'not square ' + a.width + 'x' + a.height; return row + ' ' + square })()`,
	)
	c.expect("the house buttons sit side by side as squares", got == "row square", got)

	c.jsClick(`#zoom .kf-cv-variant:not(.active)`)
	got = c.eval(
		`(() => { const v = document.querySelector('#zoom .kf-cv-variant.active'); const img = document.getElementById('zoom-img')?.getAttribute('src') || ''; const row = document.querySelector('#zoom .kf-cv-set-row.active'); return (v && img === v.dataset.img ? 'image' : 'no image ' + img) + ' ' + (row ? 'row' : 'no row') })()`,
	)
	c.expect("a house button shows its image and marks its row", got == "image row", got)
	c.shot("house-variants")
}

// iconSizes checks that no icon in the card view is larger than 32px: a
// house icon in the all-sets captions once had the size of its image.
func (c *checker) iconSizes() {
	c.open("/?card=dark-aember-vault")
	c.jsClick(`#zoom .all-sets-toggle`)
	got := c.eval(
		`(() => { const big = [...document.querySelectorAll('#zoom .kf-cv-icon')].filter(i => { const r = i.getBoundingClientRect(); return r.width > 32 || r.height > 32 }); return big.length ? big.length + ' big, first ' + Math.round(big[0].getBoundingClientRect().width) + 'px ' + (big[0].getAttribute('src') || '') : 'ok' })()`,
	)
	c.expect("no card view icon is larger than 32px", got == "ok", got)
	c.shot("all-sets-houses")
}

// browsePage checks a browse page: its heading, its results, and the
// browse page URL that stays in the address bar.
func (c *checker) browsePage() {
	c.open("/house/dis")
	got := c.eval(
		`location.pathname + ' ' + document.querySelectorAll('h1').length + ' ' + ` +
			`(document.querySelector('.landing h1')?.textContent || '') + ' ' + ` +
			`document.querySelectorAll('.grid .tile').length`,
	)
	c.expect(
		"browse page has one h1 and results",
		strings.HasPrefix(got, "/house/dis 1 Dis cards ") &&
			!strings.HasSuffix(got, " 0"),
		got,
	)
	c.shot("browse")
}

// phoneFacets checks that on a phone no facet value is cut at the edge of
// its column, and that the cards start close under the facets.
func (c *checker) phoneFacets() {
	for _, path := range []string{"/", "/house/dis"} {
		c.open(path)
		cut := c.eval(
			`[...document.querySelectorAll('.mk-facets-strip .mk-facet a')].filter(a => ` +
				`[...a.children].some(e => e.getBoundingClientRect().right > ` +
				`a.getBoundingClientRect().right + 1)).map(a => a.textContent.trim()).join('|')`,
		)
		c.expect("phone facet values are not cut: "+path, cut == "", cut)

		gap := c.eval(
			`String(Math.round(document.querySelector('.grid').getBoundingClientRect().top - ` +
				`document.querySelector('.summary').getBoundingClientRect().bottom))`,
		)
		n, _ := strconv.Atoi(gap)
		c.expect("phone facets are short: "+path, n > 0 && n <= 320, gap+"px")
	}
}

// openFilters opens the sidebar on a phone: it is closed under its Filters
// button. It checks that the sidebar starts closed.
func (c *checker) openFilters() {
	if !c.w.mobile {
		return
	}

	open := c.eval(
		`String(document.querySelector('.mk-facets').classList.contains('mk-facets-open'))`,
	)
	c.expect("phone filters start closed", open == "false", open)
	c.click(".mk-facets-toggle")

	open = c.eval(
		`String(document.querySelector('.mk-facets').classList.contains('mk-facets-open'))`,
	)
	c.expect("the Filters button opens the filters", open == "true", open)
}

// noLiveRequests fails the run for each live request that the guard
// blocked, and for each request to /api/me (noMeRequests).
func (c *checker) noLiveRequests(g *liveGuard) {
	if g == nil {
		return
	}

	if hits := g.blocked(); len(hits) > 0 {
		c.fail("no request to a live "+liveDomain+" host", strings.Join(hits, " "))
	}

	c.noMeRequests(g)
}

// noMeRequests checks that a signed-out page sends no request to /api/me
// of login: only a page with the sign-in hint cookie asks it.
func (c *checker) noMeRequests(g *liveGuard) {
	if g == nil {
		return
	}

	asks := g.meAsks()
	c.expect("no request to /api/me while signed out", len(asks) == 0, strings.Join(asks, " "))
}

// introDialog checks the quick examples of the first visit: they open on
// the first visit only, and "Always show this" opens them on each visit.
func (c *checker) introDialog() {
	isOpen := `String(document.getElementById('intro')?.open === true)`
	pressed := `document.querySelector('#intro [data-intro-always]').getAttribute('aria-pressed')`

	c.open("/")
	c.wait(500 * time.Millisecond)
	c.expect("the first visit opens the quick examples", c.eval(isOpen) == "true", c.eval(isOpen))
	c.shot("intro")

	c.open("/")
	c.wait(500 * time.Millisecond)
	c.expect("the second visit does not open them", c.eval(isOpen) == "false", c.eval(isOpen))

	c.jsClick(`.syntax-quick-head [data-intro-always]`)
	c.open("/")
	c.wait(500 * time.Millisecond)
	got := c.eval(isOpen) + " " + c.eval(pressed)
	c.expect("Always show this opens them on each visit", got == "true true", got)

	c.jsClick(`#intro [data-intro-always]`)
	c.eval(`document.getElementById('intro').close(); ''`)
	c.open("/")
	c.wait(500 * time.Millisecond)
	c.expect("a second click stops it", c.eval(isOpen) == "false", c.eval(isOpen))
}

// deskPointer makes a run report a mouse: matchMedia says hover and fine
// pointer for the queries of mklv-ui.
const deskPointer = `(() => {
  const real = matchMedia.bind(window);
  window.matchMedia = (q) => {
    const m = real(q);
    if (!/hover: ?hover|pointer: ?fine/.test(q)) return m;
    return new Proxy(m, { get: (t, k) => (k === 'matches' ? !/any-|not |none|coarse/.test(q) : typeof t[k] === 'function' ? t[k].bind(t) : t[k]) });
  };
})();`
