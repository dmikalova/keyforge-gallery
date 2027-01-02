package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestNoDevSignInByDefault checks that a server without WithDevSignIn, as in
// the production build, does not serve /dev/sign-in or set a session.
func TestNoDevSignInByDefault(t *testing.T) {
	h := handler(t)

	for _, target := range []string{"/dev/sign-in", "/dev/sign-in?as=admin&next=/"} {
		r := httptest.NewRequest(http.MethodGet, "http://localhost"+target, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)

		if w.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", target, w.Code)
		}

		if len(w.Result().Cookies()) != 0 {
			t.Errorf("%s set a cookie", target)
		}
	}
}
