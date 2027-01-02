//go:build devsignin

package main

import (
	"flag"
	"testing"
)

// Run with: go test -tags devsignin ./cmd/...
func TestDevSignInFlag(t *testing.T) {
	if flag.Lookup("dev-sign-in") == nil || devSignIn == nil {
		t.Error("the build with the tag devsignin has no -dev-sign-in flag")
	}
}
