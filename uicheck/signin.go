package main

import (
	"strconv"
	"strings"
)

// settingsURL is the settings API of the login service, which a page of a
// signed-in reader saves to. meURL has no stub until a check signs a person
// in.
const settingsURL = meURL + "/settings"

// devAvatar is the avatar of the test people of /dev/sign-in, as login gives
// it in /api/me.
const devAvatar = `{"image":"https://storage.googleapis.com/mklv-keyforge-cards-public/images/cards/callofthearchons/002.webp",` +
	`"style":"width:166.667%;margin-left:-33.333%;margin-top:-22.222%"}`

// devSignIn signs a test person in at /dev/sign-in of the site, and answers
// /api/me of login for that person, as the live service would.
func (c *checker) devSignIn(name, path string) {
	if c.guard != nil {
		c.guard.mu.Lock()
		c.guard.stubs[meURL] = stub{status: 200, typ: "application/json", body: []byte(
			`{"user":{"name":` + strconv.Quote(name) + `,"avatar":` + devAvatar + `},` +
				`"urls":{"account":"https://login.` + liveDomain + `/account"},"identities":[]}`,
		)}
		c.guard.stubs[settingsURL] = stub{status: 204}
		c.guard.mu.Unlock()
	}

	c.open(path)
}

// signedIn checks the pages of a signed-in reader, for each test person: the
// script gate lets the reader through to a search page, and the header shows
// the reader. It runs last, because a signed-in page asks /api/me.
func (c *checker) signedIn() {
	for _, p := range []struct{ as, name string }{
		{"user", "Dev Tester"},
		{"other", "Other Tester"},
		{"admin", "Admin Tester"},
		{"roles", "Roles Tester"},
	} {
		c.clearCookies()
		c.devSignIn(p.name, "/dev/sign-in?as="+p.as+"&next=/%3Fq%3Dhouse%3Adis")

		c.expect(p.as+" lands on the search page",
			c.eval(`String(document.querySelectorAll('#mk-header #q').length === 1)`) == "true",
			c.eval(`location.pathname + location.search`))
		c.expect(
			p.as+" has the avatar in the header",
			c.eval(
				`String(!!document.querySelector('#mk-menu-button .mk-avatar') && !document.querySelector('#mk-menu-button .mk-avatar').hidden)`,
			) == "true",
			c.eval(
				`document.getElementById('mk-menu-button')?.outerHTML.slice(0, 200) || 'no menu button'`,
			),
		)
		c.shot("signed-in-" + p.as)
	}

	c.clearCookies()

	if c.guard != nil {
		c.guard.mu.Lock()
		delete(c.guard.stubs, meURL)
		delete(c.guard.stubs, settingsURL)
		c.guard.mu.Unlock()

		if hits := c.guard.blocked(); len(hits) > 0 {
			c.fail(
				"no request to a live "+liveDomain+" host while signed in",
				strings.Join(hits, " "),
			)
		}
	}
}
