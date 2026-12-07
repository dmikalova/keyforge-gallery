package web

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/dmikalova/mklv-ui/layout"
)

// SearchBar is the search bar of mklv-ui with the completion list of the
// gallery. The results change as the user types. A focus or a click opens
// the completion list (#ac), which search.js fills from the completions in
// the page. Without JavaScript, the form sends the query.
func SearchBar(v PageView, live bool) templ.Component {
	b := layout.Bar{
		Query:   v.Query,
		Example: v.Example,
		Hint:    "Search cards",
		Input: templ.Attributes{
			"role":              "combobox",
			"aria-expanded":     "false",
			"aria-autocomplete": "list",
			"aria-controls":     "ac",
		},
		Drop: completionList(),
	}

	if live {
		b.Form = templ.Attributes{"data-on:submit__prevent": action("commit")}
		b.Input["data-bind:q"] = true
		b.Input["data-on:input__debounce.250ms"] = action("type")
	}

	return layout.SearchBar(b)
}

// QueryError is the short error line under the search bar.
func QueryError(msg string) templ.Component { return layout.QueryError(msg) }

// ResultsID is the id of the results of the search page: the target of
// the skip link at the top of the page.
const ResultsID = "result-list"

// NotFoundHandler serves the 404 page in the page shell, with the search
// bar of the other pages. seed picks the example query of the bar.
func NotFoundHandler(feedback bool, seed func() uint64) http.Handler {
	s := WithFeedback(feedback)
	s.NotFoundPage = func(*http.Request) layout.Page {
		return layout.Page{Middle: SearchBar(PageView{Example: Example(seed())}, false), Wide: true}
	}

	return layout.NotFoundHandler(s)
}
