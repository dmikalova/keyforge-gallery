//go:build devsignin

package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dmikalova/login/client/clienttest"
)

// Run with: go test -tags devsignin ./internal/server
func TestDevSignIn(t *testing.T) {
	s, err := clienttest.New(clienttest.Config{})
	if err != nil {
		t.Fatal(err)
	}

	h := New(testSource(t), nil).WithRoute("GET "+clienttest.Path, s.Handler()).Handler()
	who := signedIn(s.Client())

	for as, name := range map[string]string{
		"user": "Dev Tester", "other": "Other Tester",
		"admin": "Admin Tester", "roles": "Roles Tester",
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(
			http.MethodGet, "http://localhost/dev/sign-in?as="+as+"&next=/syntax", nil)
		req.RemoteAddr = "127.0.0.1:50000"
		h.ServeHTTP(w, req)

		if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/syntax" {
			t.Errorf("as=%s: %d to %q", as, w.Code, w.Header().Get("Location"))
		}

		r := httptest.NewRequest(http.MethodPost, "/api/feedback", nil)
		for _, c := range w.Result().Cookies() {
			r.AddCookie(c)
		}

		if p, ok := who(r); !ok || p.Name != name {
			t.Errorf("as=%s: reader %+v, %v; want %q", as, p, ok, name)
		}
	}

	w := httptest.NewRecorder()
	h.ServeHTTP(
		w,
		httptest.NewRequest(http.MethodGet, "http://gallery.keyforge.cards/dev/sign-in", nil),
	)

	if w.Code != http.StatusNotFound {
		t.Errorf("a public host: %d, want 404", w.Code)
	}

	// A loopback Host from a remote address is no local request.
	w = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://localhost/dev/sign-in", nil)
	req.RemoteAddr = "203.0.113.9:50000"
	h.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("a remote address: %d, want 404", w.Code)
	}
}
