//go:build mage

package main

import (
	"context"
	"os"
	"strings"

	"github.com/dmikalova/project-standards/dev"
	"github.com/magefile/mage/sh"
)

// Dev runs the site at http://localhost:8080 with the fixture dataset, and
// builds and reloads it after each change in internal/ or cmd/, such as an
// edit of internal/web/syntax.toml. Set DATASET_URL to use a real dataset.
// /dev/sign-in?as=user|other|admin|roles&next=/path signs a test person in.
func Dev(ctx context.Context) error {
	// The test sign-in is in this build only, never in the production one.
	if err := os.Setenv(
		"GOFLAGS",
		strings.TrimSpace(os.Getenv("GOFLAGS")+" -tags=devsignin"),
	); err != nil {
		return err
	}

	return dev.Run(ctx, dev.Options{
		Main:     "./cmd/search",
		Args:     []string{"-dev-sign-in"},
		Generate: func() error { return sh.RunV("go", "tool", "templ", "generate", "-path", templDir) },
	})
}
