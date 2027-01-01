package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dmikalova/mklv-ui/gate"
)

// TestPagesAreCompressed checks that a results page is sent with brotli.
func TestPagesAreCompressed(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/?q=house%3Abrobnar+sort%3Aname", nil)
	r.Header.Set("Accept-Encoding", "gzip, deflate, br")
	r.AddCookie(&http.Cookie{Name: gate.Cookie, Value: "1"})

	w := httptest.NewRecorder()
	handler(t).ServeHTTP(w, r)

	if w.Code != http.StatusOK || w.Header().Get("Content-Encoding") != "br" {
		t.Errorf("got %d %v", w.Code, w.Header())
	}
}
