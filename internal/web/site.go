// Package web renders the pages and serves the embedded static files.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"slices"

	"github.com/a-h/templ"
	kfui "github.com/dmikalova/keyforge-ui"
	"github.com/dmikalova/mklv-ui/assets"
	"github.com/dmikalova/mklv-ui/facets"
	"github.com/dmikalova/mklv-ui/layout"
	"github.com/dmikalova/mklv-ui/robots"
)

//go:embed static
var embedded embed.FS

// Static is the static file tree of the site: CSS, JS, fonts, and images.
var Static = func() fs.FS {
	sub, err := fs.Sub(embedded, "static")
	if err != nil {
		panic(err) // The embed directive guarantees the directory.
	}

	return sub
}()

// The localStorage keys of search.js. The About dialog lists them.
var storage = []layout.Entry{
	{Name: "kfsearch.size, kfsearch.cols", Purpose: "the card size that you chose"},
	{Name: "kfsearch.facetsort", Purpose: "the order of the values in each facet"},
}

// Site is the frame of every page: the header, the dialogs, the themes, and
// the static files. kfui.Themes builds the themes. Its test fails on a theme
// below the contrast minimums, so a bad theme cannot get here.
var Site = func() *layout.Site {
	s, err := kfui.NewSite(kfui.Site{
		App:         kfui.Gallery,
		Static:      Static,
		Title:       "KeyForge card gallery",
		Description: "Search every KeyForge card by house, set, type, keyword, power, and more.",
		Intro:       aboutIntro(),
		Credits: []layout.Credit{
			kfui.CreditMasterVault,
			{
				Text: "The card data is built with keyforge-data",
				URL:  "https://github.com/dmikalova/keyforge-data",
			},
			kfui.CreditEmoji,
			kfui.CreditDatastar,
		},
		Storage: storage,
		// The server sets the languages of each request (Lang).
		Languages: true,
		// WithFeedback turns the form off when the server has no webhook.
		Feedback: true,
		Help: layout.Help{
			Title:  "Search examples",
			Src:    "/syntax/content",
			Page:   "/syntax",
			Beside: true,
		},
		Search: true,
		Random: true,
		Shortcuts: []layout.Shortcut{
			{
				Keys: "← → ↑ ↓, h j k l",
				Text: "Move between the cards, or step through the card view",
			},
			{Keys: "+ / -", Text: "Make the cards larger or smaller"},
		},
		Manifest:       "/manifest.webmanifest",
		AppleTouchIcon: "img/apple-touch-icon.png",
		AppTitle:       "KF Gallery",
		Styles:         []string{assets.PeekCSS, kfui.CardViewCSS, facets.CSS, "css/app.css"},
		Scripts:        []string{assets.Peek, facets.JS, "js/text.js", "js/search.js"},
		Datastar:       true,
	})
	if err != nil {
		panic(err)
	}

	return s
}()

// WithFeedback returns a copy of Site with the feedback form on or off.
func WithFeedback(on bool) *layout.Site {
	s := *Site
	s.Feedback = on

	if !on {
		s.About.Privacy.Server = slices.DeleteFunc(
			slices.Clone(s.About.Privacy.Server),
			func(l string) bool { return l == kfui.ServerFeedback },
		)
	}

	return &s
}

// Asset returns the versioned URL of a static file.
func Asset(name string) string { return Site.Files.Asset(name) }

// HasAsset reports whether static file name exists.
func HasAsset(name string) bool { return Site.Files.HasAsset(name) }

// StaticHandler serves the static files under /static/, with the mklv-ui
// assets and the themes.
func StaticHandler() http.Handler { return Site.Files.Handler() }

// ManifestHandler serves the web app manifest, so a phone can install the
// site as a full-screen app.
func ManifestHandler() http.Handler { return Site.Files.File("manifest.webmanifest") }

// FaviconHandler serves the favicon of the default theme at /favicon.svg,
// for the manifest and for clients that ask for it there.
func FaviconHandler() http.Handler { return Site.Files.File(Site.Theme.DefaultFavicon()) }

// NoIndex is the path prefixes that search engines skip, with a query too:
// the batches, the live results, the random redirect, and the API.
var NoIndex = []string{"/api/", "/batch", "/results", "/random", "/peek/"}

// RobotsHandler serves robots.txt: the shared public policy, and the
// collage that link previews fetch, and the sitemap.
func RobotsHandler() http.Handler {
	return robots.Handler(robots.Extra("Allow: /og.jpg"), robots.Sitemap(Origin+"/sitemap.xml"))
}

// NoIndex reports whether the page shows a free query. A search engine
// indexes the empty search page, the browse pages, and the card pages, not
// each query.
func (v PageView) NoIndex() bool {
	return v.Query != "" && v.Landing == nil
}

// aboutIntro is the first part of the About dialog.
func aboutIntro() templ.Component { return aboutText() }
