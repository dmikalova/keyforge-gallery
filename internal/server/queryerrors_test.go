package server

import (
	"context"
	"encoding/json"
	"net/url"
	"testing"

	"github.com/dmikalova/mklv-ui/feedback"

	"github.com/dmikalova/keyforge-gallery/internal/catalog"
	"github.com/dmikalova/keyforge-gallery/internal/fixture"
)

// TestSearchCountsTheParseError checks that a search page and a commit
// count their parse error, and that the typing does not.
func TestSearchCountsTheParseError(t *testing.T) {
	ds, err := fixture.Dataset()
	if err != nil {
		t.Fatal(err)
	}

	src, err := catalog.NewStatic(ds)
	if err != nil {
		t.Fatal(err)
	}

	var body []byte

	qe := &feedback.QueryErrors{
		Site: "gallery.keyforge.cards",
		Post: func(_ context.Context, b []byte) error {
			body = b

			return nil
		},
	}
	h := New(src, nil).WithQueryErrors(qe).Handler()

	live := func(op, q string) {
		get(t, h, "/results?op="+op+"&datastar="+url.QueryEscape(`{"q":`+jsonString(q)+`}`))
	}

	live("type", "hosue:dis")
	live("commit", "hosue:x")
	get(t, h, "/?q=hosue%3Adis")
	get(t, h, "/?q=troll")

	if err := qe.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}

	var got struct {
		Errors []struct {
			Count   int    `json:"count"`
			Example string `json:"example"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("no post: %v", err)
	}

	if len(got.Errors) != 1 || got.Errors[0].Count != 2 || got.Errors[0].Example != "hosue:dis" {
		t.Fatalf("the page and the commit count, the typing does not: %+v", got.Errors)
	}
}
