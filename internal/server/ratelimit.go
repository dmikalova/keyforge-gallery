package server

import (
	"log/slog"
	"net/http"

	"github.com/dmikalova/login/client"
	"github.com/dmikalova/mklv-ui/feedback"
	"github.com/dmikalova/mklv-ui/ratelimit"
)

// limits are the per-IP request limits of mklv-ui: the project-standards
// limits, with the shared exempt paths, such as the link preview images.
var limits = ratelimit.Config()

// limit puts h behind the per-IP request limits.
func limit(h http.Handler) http.Handler { return ratelimit.Wrap(h) }

// Feedback returns the handler of the feedback form. On Cloud Run it sends
// each message to the admin inbox, with the Discord webhook as the fallback
// (feedback.NewSender). Elsewhere it posts to the Discord webhook, and an
// empty webhook turns the form off. A nil auth is the login client of the
// live site.
func Feedback(webhook string, log *slog.Logger, auth *client.Client) *feedback.Handler {
	return feedback.New(feedback.Config{
		Site:     "gallery.keyforge.cards",
		Identify: signedIn(auth),
		Sender:   feedback.NewSender(webhook),
		Logger:   log,
	})
}
