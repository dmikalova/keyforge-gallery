package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

// The checks of the mklv-ui page frame: the header, the menu, the dialogs,
// the themes and the modes.

// scheme sets the system color scheme of the browser: "dark" or "light".
func (c *checker) scheme(mode string) {
	c.must(chromedp.Run(c.ctx, emulation.SetEmulatedMedia().WithFeatures(
		[]*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: mode}},
	)))
}

// clearCookies removes the theme cookies, so the page has the defaults.
func (c *checker) clearCookies() {
	c.must(chromedp.Run(c.ctx, network.ClearBrowserCookies()))
}

// header checks the parts of the header, left to right.
func (c *checker) header() {
	c.clearCookies()
	c.search("")

	got := c.eval(`(() => {
		const h = document.getElementById('mk-header');
		if (!h) return 'no header';
		const mark = h.querySelector('a.mk-mark');
		const svg = mark?.querySelector('svg rect');
		const logo = h.querySelector('.mk-brand .mk-logo-text');
		const name = h.querySelector('.mk-brand .mk-name')?.textContent.trim();
		const parts = [
			mark?.href === 'https://keyforge.cards/' ? 'mark' : 'no mark link',
			svg && svg.getAttribute('fill') === 'var(--primary-container)' ? 'themed svg' : 'no themed svg',
			logo && logo.textContent === 'KF Cards' && getComputedStyle(logo).fontFamily.includes('TeutonFett') && logo.nextElementSibling?.classList.contains('mk-brand-sep') ? 'logo' : 'no logo',
			name === 'Gallery' ? 'Gallery' : 'name ' + name,
			h.querySelector('.mk-brand')?.getAttribute('href') === '/' ? 'home' : 'no home',
			h.querySelector('.mk-middle #q') ? 'search' : 'no search',
			h.querySelector('#mk-menu-button') ? 'menu' : 'no menu',
			getComputedStyle(h).position,
		];
		return parts.join(' ');
	})()`)
	c.expect("header has the mark, logo, name, search and menu",
		got == "mark themed svg logo Gallery home search menu sticky", got)

	// The mark takes the colors of the theme at once.
	fill := func() string {
		return c.eval(`getComputedStyle(document.querySelector('.mk-mark svg rect')).fill`)
	}
	before := fill()
	c.eval(`(() => { mklvTheme.set('untamed'); return '' })()`)
	c.wait(200 * time.Millisecond)
	after := fill()
	c.expect("the key icon follows the theme", before != after && after != "", before+" → "+after)
	c.eval(`(() => { mklvTheme.set('default'); return '' })()`)

	if c.w.mobile {
		// The phone header shows the page icons and the ? button, as the
		// desk header does, and the menu has no copy of them.
		shownIcons := c.eval(
			`[...document.querySelectorAll('.mk-actions .mk-icon-btn')].filter(e => e.checkVisibility()).map(e => e.id || e.className.split(' ').pop()).join(',')`,
		)
		c.expect("phone header shows the page icons and the help",
			shownIcons == "random,mk-help-btn", shownIcons)
		c.click("#mk-menu-button")
		shown := c.eval(
			`(() => { const m = document.getElementById('mk-menu'); return m.matches(':popover-open') + ' ' + [...m.querySelectorAll('.mk-item')].filter(e => e.offsetParent !== null).map(e => e.textContent.trim()).join('|') })()`,
		)
		c.expect("menu button opens the menu with Sign in, then the page items",
			shown == "true Sign in|Download JSON|Feedback|About|Theme" ||
				shown == "true Sign in|Download JSON|Install app|About|Theme" ||
				shown == "true Sign in|Download JSON|About|Theme",
			shown)
		c.shot("menu")
		c.eval(`(() => { document.getElementById('mk-menu').hidePopover(); return '' })()`)

		return
	}

	icons := c.eval(
		`[...document.querySelectorAll('.mk-actions .mk-icon-btn')].filter(e => e.offsetParent !== null).map(e => e.id || e.className.split(' ').pop()).join(',')`,
	)
	c.expect(
		"desk header shows the page icons and the help",
		icons == "random,mk-help-btn",
		icons,
	)

	c.click("#mk-menu-button")
	c.wait(300 * time.Millisecond)
	desk := c.eval(
		`[...document.querySelectorAll('#mk-menu .mk-item')].filter(e => e.offsetParent !== null).map(e => e.textContent.trim()).join('|')`,
	)
	c.expect(
		"desk menu holds Sign in and the download",
		strings.HasPrefix(desk, "Sign in|Download JSON|"),
		desk,
	)
	c.eval(`(() => { document.getElementById('mk-menu').hidePopover(); return '' })()`)

	c.must(chromedp.Run(c.ctx, emulation.SetDeviceMetricsOverride(700, c.w.h, 1, false)))
	c.wait(300 * time.Millisecond)
	// Below 720px the header has two lines: the name and the buttons, then
	// the search bar on its own line. No button is beside the search bar.
	folded := c.eval(`(() => {
		const q = document.getElementById('q').getBoundingClientRect();
		const m = document.getElementById('mk-menu-button').getBoundingClientRect();
		return [document.querySelector('#random').checkVisibility(), document.querySelector('.mk-help-btn').checkVisibility(), q.top >= m.bottom].join(' ');
	})()`)
	c.expect("below 720px the buttons stay, and the search bar has its own line",
		folded == "true true true", folded)
	c.must(chromedp.Run(c.ctx, emulation.SetDeviceMetricsOverride(c.w.w, c.w.h, 2, false)))
	c.wait(300 * time.Millisecond)
}

// themeDialog checks that a tile applies its theme at once, that the dialog
// stays open, that the mode switch works, and that the favicon follows.
func (c *checker) themeDialog() {
	c.clearCookies()
	c.search("")
	c.eval(
		`(() => { document.body.dispatchEvent(new KeyboardEvent('keydown', {key: 't', bubbles: true})); return '' })()`,
	)
	c.wait(300 * time.Millisecond)

	open := c.eval(`String(document.getElementById('mk-theme').open)`)
	tiles := c.eval(`String(document.querySelectorAll('#mk-theme .mk-tile').length)`)
	c.expect(
		"t opens the theme dialog with 17 tiles",
		open == "true" && tiles == "17",
		open+" "+tiles,
	)

	pressed := c.eval(
		`document.querySelector('#mk-theme .mk-tile[aria-pressed=true]')?.dataset.mkTile || ''`,
	)
	c.expect("the default tile is pressed", pressed == "default", pressed)

	// Each tile shows its own colors.
	bgs := c.eval(
		`new Set([...document.querySelectorAll('#mk-theme .mk-tile-mark svg rect')].map(r => getComputedStyle(r).fill)).size + ''`,
	)
	c.expect("each tile has its own key colors", bgs == "17", bgs)

	c.jsClick(`#mk-theme .mk-tile[data-mk-tile="logos"]`)

	got := c.eval(
		`[document.documentElement.dataset.theme, document.getElementById('mk-theme').open, document.cookie.includes('kf-theme=logos'), document.querySelector('link[rel~=icon]').getAttribute('href')].join(' ')`,
	)
	c.expect("a tile applies its theme, and the dialog stays open",
		strings.HasPrefix(got, "logos true true /static/mklv-theme/favicon/logos-"), got)
	c.expect("the favicon has its version",
		strings.Contains(got, ".svg?v="), got)
	c.shot("theme-dialog")

	c.jsClick(`#mk-theme input[data-mk-mode][value="light"]`)
	mode := c.eval(
		`document.documentElement.dataset.mode + ' ' + document.querySelector('#mk-theme .mk-tile').dataset.mode + ' ' + document.cookie.includes('kf-theme-mode=light') + ' ' + document.querySelector('link[rel~=icon]').getAttribute('href').includes('logos-light')`,
	)
	c.expect(
		"the mode switch sets light mode, the tiles and the favicon",
		mode == "light light true true",
		mode,
	)
	c.shot("theme-dialog-light")

	c.jsClick(`#mk-theme input[data-mk-mode][value="dark"]`)
	mode = c.eval(`document.documentElement.dataset.mode`)
	c.expect("the mode switch sets dark mode", mode == "dark", mode)

	c.jsClick(`#mk-theme [data-mk-close]`)
	closed := c.eval(`String(document.getElementById('mk-theme').open)`)
	c.expect("the close button closes the theme dialog", closed == "false", closed)
	c.clearCookies()
}

// aboutDialog checks the About dialog: the disclaimer, the privacy section
// and the source link.
func (c *checker) aboutDialog() {
	c.search("")
	c.click("#mk-menu-button")
	c.jsClick(`#mk-menu [data-mk-open="mk-about"]`)

	got := c.eval(
		`(() => { const d = document.getElementById('mk-about'); if (!d.open) return 'closed'; const t = d.innerText; return ['Ghost Galaxy', 'Privacy policy', 'Terms of use', 'Source code'].filter(w => !t.includes(w)).join(',') || 'all' })()`,
	)
	c.expect("About shows privacy, disclaimer and source", got == "all", got)

	link := c.eval(
		`String(!!document.querySelector('#mk-about a[href="https://keyforge.cards/credits"]'))`,
	)
	c.expect("About links to the credits page", link == "true", link)
	c.shot("about")
	c.eval(`(() => { document.getElementById('mk-about').close(); return '' })()`)

	foot := c.eval(`String(document.querySelectorAll('footer').length)`)
	c.expect("the page has no footer", foot == "0", foot)
}

// helpDialog checks that ? opens the search examples and the keys.
func (c *checker) helpDialog() {
	c.search("")
	c.eval(
		`(() => { document.body.dispatchEvent(new KeyboardEvent('keydown', {key: '?', bubbles: true})); return '' })()`,
	)
	c.waitFor("help loads", `document.querySelector('#mk-help .syntax table') !== null`)
	got := c.eval(
		`(() => { const d = document.getElementById('mk-help'); return d.open + ' ' + d.querySelectorAll('.mk-keys kbd').length })()`,
	)
	c.expect(
		"? opens the help with the search examples and the keys",
		strings.HasPrefix(got, "true ") && got != "true 0",
		got,
	)

	// The help is beside the page: the page is locked, and the search bar
	// over the scrim takes a click and the keys.
	c.wait(200 * time.Millisecond)
	got = c.eval(`(() => {
		const d = document.getElementById('mk-help');
		const q = document.getElementById('q');
		const r = q.getBoundingClientRect();
		const top = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
		const html = document.documentElement.classList;
		return [d.matches(':modal'), html.contains('mk-locked'), html.contains('mk-beside'), top === q].join(' ');
	})()`)
	c.expect("the help is beside the page, the page is locked, the bar takes a click",
		got == "false true true true", got)
	c.click("#q")
	c.must(chromedp.Run(c.ctx, chromedp.SendKeys("#q", "h:dis")))
	c.wait(1800 * time.Millisecond)
	got = c.eval(
		`document.getElementById('mk-help').open + ' ' + document.getElementById('q').value`,
	)
	c.expect("the bar takes the keys while the help is open", got == "true h:dis", got)
	c.shot("help")

	// The URL names the open dialog, so a reload opens it again.
	c.expect("the URL names the open help",
		strings.Contains(c.eval(`location.search`), "dialog=mk-help"), c.eval(`location.search`))
	c.must(chromedp.Run(c.ctx, chromedp.Reload()))
	c.waitFor(
		"help loads after a reload",
		`document.querySelector('#mk-help .syntax table') !== null`,
	)
	got = c.eval(
		`document.getElementById('mk-help').open + ' ' + document.getElementById('q').value`,
	)
	// The server writes the query of the URL in its canonical form.
	c.expect("a reload opens the help again, with the query", got == "true house:dis", got)

	// The sort button of the field table sorts the fields A to Z and back.
	// The flags and the directives have the button too.
	first := `document.querySelector('#mk-help .syntax-sort').closest('table').tBodies[0].rows[0].dataset.name`
	before := c.eval(first)
	c.jsClick("#mk-help .syntax-sort")
	sorted := c.eval(first)
	c.jsClick("#mk-help .syntax-sort")
	c.expect("the field sort goes A to Z and back",
		strings.HasPrefix(before, "set:") && strings.HasPrefix(sorted, "ability:") &&
			c.eval(first) == before,
		before+" | "+sorted+" | "+c.eval(first))
	sorts := c.eval(`String(document.querySelectorAll('#mk-help .syntax-sort').length)`)
	c.expect("the fields, the flags and the directives sort", sorts == "3", sorts)

	// A row term is a link to its search, and an order icon shows.
	got = c.eval(`(() => {
		const d = document.getElementById('mk-help');
		const icon = d.querySelector('.syntax-icon').getBoundingClientRect();
		return [d.querySelector('td a[href*="is%3Areprint"], td a[href*="is:reprint"]') !== null, icon.width > 0].join(' ');
	})()`)
	c.expect("a flag row links to its search, an order icon shows", got == "true true", got)

	// A click on an example adds it to the query, and the help stays open.
	c.jsClick(`#mk-help td a[href*="is%3Areprint"]`)
	c.wait(1500 * time.Millisecond)
	got = c.eval(
		`document.getElementById('mk-help').open + ' ' + document.getElementById('q').value`,
	)
	c.expect("an example click adds to the query, the help stays open",
		strings.HasPrefix(got, "true ") && strings.Contains(got, "house:dis") &&
			strings.Contains(got, "is:reprint"), got)

	// Esc closes the help and unlocks the page.
	c.eval(
		`(() => { document.getElementById('q').dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true})); return '' })()`,
	)
	c.wait(200 * time.Millisecond)
	got = c.eval(
		`document.getElementById('mk-help').open + ' ' + document.documentElement.classList.contains('mk-locked')`,
	)
	c.expect("Esc closes the help and unlocks the page", got == "false false", got)

	// The ? button in the header opens the help, and the menu has no help
	// item, on a phone too.
	got = c.eval(`(() => {
		const b = document.querySelector('.mk-help-btn');
		const item = document.querySelector('#mk-menu .mk-beside-item');
		return [b && b.checkVisibility(), item && getComputedStyle(item).display !== 'none'].join(' ');
	})()`)
	c.expect(
		"the ? button shows at the top of the page, not the menu item",
		got == "true false",
		got,
	)
	c.click(".mk-help-btn")
	c.wait(200 * time.Millisecond)
	c.expect(
		"the ? button opens the help",
		c.eval(`String(document.getElementById('mk-help').open)`) == "true",
		"closed",
	)
	c.click(".mk-help-btn")
	c.wait(200 * time.Millisecond)
	c.expect(
		"the ? button closes the help",
		c.eval(`String(document.getElementById('mk-help').open)`) == "false",
		"open",
	)
	c.search("")
}

// modes renders the page in dark and in light with no cookie: the System
// default follows the browser. It takes the screenshots of both modes.
func (c *checker) modes() {
	for _, mode := range []string{"dark", "light"} {
		c.clearCookies()
		c.scheme(mode)
		c.search("")
		got := c.eval(
			`document.documentElement.dataset.mode + ' ' + String(document.querySelectorAll('.grid .tile').length > 0)`,
		)
		c.expect(fmt.Sprintf("system %s mode renders the page", mode), got == mode+" true", got)

		// The body and the header use the theme surface of the mode.
		bg := c.eval(
			`(() => { const kind = (el) => { const [r, g, b] = getComputedStyle(el).backgroundColor.match(/\d+/g).map(Number); return (r + g + b) / 3 < 128 ? 'dark' : 'light' }; return kind(document.body) + ' ' + kind(document.getElementById('mk-header')) })()`,
		)
		c.expect(fmt.Sprintf("%s mode has a %s surface", mode, mode), bg == mode+" "+mode, bg)
		c.shot("home-" + mode)
		c.search("is:reprint")
		c.click(".grid .tile")
		c.shot("card-" + mode)
	}

	c.scheme("dark")
}

// noScriptMode checks the CSS alone: without data-mode, the light media
// query gives the light surface, so the page has no flash before the
// script.
func (c *checker) noScriptMode() {
	c.scheme("light")
	c.search("")
	got := c.eval(
		`(() => { const r = document.documentElement; delete r.dataset.mode; delete r.dataset.theme; const s = getComputedStyle(r).getPropertyValue('--surface').trim(); r.dataset.mode = 'dark'; const d = getComputedStyle(r).getPropertyValue('--surface').trim(); return s + ' ' + d })()`,
	)
	parts := strings.Fields(got)
	c.expect(
		"the CSS follows the system mode before the script",
		len(parts) == 2 && parts[0] != parts[1],
		got,
	)
	c.scheme("dark")
}

// notFound checks the 404 page: the search page with the notice at the top,
// at the same URL, with the words of the path in the search bar.
func (c *checker) notFound() {
	c.open("/no-such-page")
	got := c.eval(
		`[location.pathname, document.querySelector('#mk-header') !== null, document.querySelector('.mk-not-found-note')?.textContent, document.querySelector('link[rel~=icon]') !== null, document.querySelector('#q')?.value, document.querySelector('#result-list') !== null].join(' / ')`,
	)
	c.expect(
		"the 404 page is the search page with the notice and the words of the path",
		got == "/no-such-page / true / Page not found / true / no such page / true",
		got,
	)
	c.shot("404")
}

// scrolledHeader checks that the phone header keeps its shape after a
// scroll down: the name and the buttons, and the search bar under them, at
// the top of the screen.
func (c *checker) scrolledHeader() {
	c.search("")
	c.eval(`(() => { window.scrollTo(0, 900); return '' })()`)
	c.wait(400 * time.Millisecond)
	got := c.eval(`(() => {
		const q = document.getElementById('q').getBoundingClientRect();
		const m = document.getElementById('mk-menu-button').getBoundingClientRect();
		const h = document.getElementById('mk-header').getBoundingClientRect();
		return [
			document.querySelector('.mk-brand').checkVisibility() ? 'name' : 'no name',
			document.querySelector('#random').checkVisibility() && document.querySelector('.mk-help-btn').checkVisibility() ? 'buttons' : 'no buttons',
			q.top >= m.bottom ? 'two lines' : 'one line',
			Math.abs(h.top) < 1 ? 'top' : 'moved ' + h.top,
		].join(' ');
	})()`)
	c.expect("scrolled phone header keeps its two lines at the top",
		got == "name buttons two lines top", got)
	c.shot("scrolled")
	c.eval(`(() => { window.scrollTo(0, 0); return '' })()`)
	c.wait(400 * time.Millisecond)
}

// headerOneLine checks that the desk header is one line at each width.
func (c *checker) headerOneLine() {
	for _, w := range []int64{740, 800, 860, 900, 1000, 1100, 1200, 1300} {
		c.must(chromedp.Run(c.ctx, emulation.SetDeviceMetricsOverride(w, c.w.h, 2, false)))
		c.search("")
		got := c.eval(
			`(() => { const mid = (e) => { const r = e.getBoundingClientRect(); return r.width ? (r.top + r.bottom) / 2 : null }; const els = [document.querySelector('.mk-mark'), document.querySelector('.mk-brand'), document.getElementById('q'), document.querySelector('#bar button[type=submit]'), ...document.querySelectorAll('.mk-actions .mk-icon-btn, #mk-menu-button')].filter(e => e && mid(e) !== null && e.offsetParent !== null); const ms = els.map(mid); const off = els.filter((e, i) => Math.abs(ms[i] - ms[2]) > 8).map(e => e.id || e.className); return off.length ? 'off: ' + off.join(' ') : 'one line' })()`,
		)
		c.expect(fmt.Sprintf("header is one line at %dpx", w), got == "one line", got)
	}

	c.must(chromedp.Run(c.ctx, emulation.SetDeviceMetricsOverride(c.w.w, c.w.h, 2, c.w.mobile)))
}

// tileLinks checks that a tile is a link to its card page, that a plain
// click opens the card view in place, and that the tap targets are 24px
// tall or more.
func (c *checker) tileLinks() {
	c.search("")
	href := c.eval(`document.querySelector('.grid a.tile')?.getAttribute('href') || ''`)
	c.expect("a tile links to its card page", strings.HasPrefix(href, "/card/"), href)
	c.click(".grid .tile")
	got := c.eval(`location.pathname + ' ' + String(!document.getElementById('zoom').hidden)`)
	c.expect(
		"a click on a tile opens the card view in place, at the card URL",
		got == href+" true", got,
	)
	c.eval(
		`(() => { document.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true})); return '' })()`,
	)
	c.wait(300 * time.Millisecond)

	c.openFilters()

	sizes := c.eval(
		`[document.querySelector('.mk-facet-sort'), document.querySelector('.size input[type=range]')].map(e => e ? Math.round(e.getBoundingClientRect().height) : 0).join(',')`,
	)
	ok := true
	for _, s := range strings.Split(sizes, ",") {
		var n int
		_, _ = fmt.Sscan(s, &n)
		ok = ok && n >= 24
	}
	c.expect("the facet sort and the size slider are 24px tall or more", ok, sizes)
}
