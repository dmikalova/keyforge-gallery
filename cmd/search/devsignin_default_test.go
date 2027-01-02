//go:build !devsignin

package main

import (
	"flag"
	"testing"
)

// TestNoDevSignInFlag checks that the build without the tag devsignin, which
// is the production build, has no -dev-sign-in flag and no hook.
func TestNoDevSignInFlag(t *testing.T) {
	if flag.Lookup("dev-sign-in") != nil {
		t.Error("the -dev-sign-in flag is in the build without the tag devsignin")
	}

	if devSignIn != nil {
		t.Error("the sign-in hook is set in the build without the tag devsignin")
	}
}
