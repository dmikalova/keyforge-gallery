//go:build mage

package main

import (
	"context"

	"github.com/dmikalova/project-standards/dev"
	"github.com/magefile/mage/sh"
)

// Dev runs the site at http://localhost:8080 with the fixture dataset, and
// builds and reloads it after each change in internal/ or cmd/, such as an
// edit of internal/web/syntax.toml. Set DATASET_URL to use a real dataset.
func Dev(ctx context.Context) error {
	return dev.Run(ctx, dev.Options{
		Main:     "./cmd/search",
		Generate: func() error { return sh.RunV("go", "tool", "templ", "generate", "-path", templDir) },
	})
}
