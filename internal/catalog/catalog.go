// Package catalog gives the server the search engine of the current card
// dataset.
//
// The site does not embed the dataset. Loader reads the dataset that
// keyforge-data publishes to the public bucket, and reads it again when it
// changes, so a new card or set needs no deploy. Static serves one dataset,
// for local work with the fixture package and for tests.
package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dmikalova/keyforge-data/card"

	"github.com/dmikalova/keyforge-gallery/internal/locale"
	"github.com/dmikalova/keyforge-gallery/internal/search"
)

// Source gives the engine of the current dataset.
type Source interface {
	// Engine returns the current engine. It is never nil.
	Engine() *search.Engine
	// Missing reports whether the dataset is not published yet.
	Missing() bool
	// Locales returns the current card translations. It is never nil.
	Locales() *locale.Catalog
}

// Static is a Source with one engine.
type Static struct {
	engine  *search.Engine
	locales *locale.Catalog
}

// NewStatic returns a Source of the dataset.
func NewStatic(ds *card.Dataset) (*Static, error) {
	e, err := search.New(ds)
	if err != nil {
		return nil, err
	}

	return &Static{engine: e, locales: locale.New(nil)}, nil
}

// Engine returns the engine.
func (s *Static) Engine() *search.Engine { return s.engine }

// Missing returns false.
func (*Static) Missing() bool { return false }

// Locales returns the translations: English only, or the catalog of
// WithLocales.
func (s *Static) Locales() *locale.Catalog { return s.locales }

// WithLocales sets the translations of the source.
func (s *Static) WithLocales(c *locale.Catalog) *Static {
	s.locales = c
	s.engine.SetLocal(c.Local())

	return s
}

// ImageURL returns the absolute URL of an image path. It returns an empty
// string for an empty path. An absolute URL, such as the image of a variant
// card, stays as it is.
func ImageURL(path string) string {
	if path == "" || strings.HasPrefix(path, "https://") {
		return path
	}

	return card.ImageBase + path
}

// DefaultInterval is the time between two checks of the dataset.
const DefaultInterval = 5 * time.Minute

// maxDataset is the largest dataset that the loader reads.
const maxDataset = 256 << 20

// Loader is a Source that reads the dataset from a URL and reads it again
// when it changes. On an error it keeps the last good dataset.
type Loader struct {
	URL      string
	HTTP     *http.Client
	Log      *slog.Logger
	Interval time.Duration

	engine  atomic.Pointer[search.Engine]
	missing atomic.Bool
	mu      sync.Mutex
	// version is the version of the loaded dataset.
	version string

	locales atomic.Pointer[locale.Catalog]
	// localized are the loaded language files by Master Vault code.
	localized map[string]*card.Localized
}

// NewLoader returns a Loader of the URL with an empty engine. Call Refresh
// or Run to read the dataset.
func NewLoader(url string, log *slog.Logger) (*Loader, error) {
	if log == nil {
		log = slog.Default()
	}

	empty, err := search.New(&card.Dataset{})
	if err != nil {
		return nil, err
	}

	l := &Loader{
		URL:      url,
		HTTP:     &http.Client{Timeout: time.Minute},
		Log:      log,
		Interval: DefaultInterval,
	}
	l.engine.Store(empty)
	l.locales.Store(locale.New(nil))

	return l, nil
}

// Locales returns the last good translations.
func (l *Loader) Locales() *locale.Catalog {
	return l.locales.Load()
}

// Engine returns the engine of the last good dataset.
func (l *Loader) Engine() *search.Engine {
	return l.engine.Load()
}

// Missing reports whether the URL gave 404 and no dataset is loaded.
func (l *Loader) Missing() bool {
	return l.missing.Load()
}

// errNotFound is the error of a dataset URL that gives 404.
var errNotFound = errors.New("catalog: the dataset is not published")

// Refresh reads the pointer file (card.LatestPath) at the loader URL, and
// then the version file that the pointer names when the version changed. On
// an error it keeps the last good dataset.
func (l *Loader) Refresh(ctx context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	var latest card.Latest
	if err := l.getJSON(ctx, l.URL, maxPointer, &latest); err != nil {
		return fmt.Errorf("the dataset pointer: %w", err)
	}

	if latest.Version == "" || latest.URL == "" {
		return errors.New("catalog: the dataset pointer has no version")
	}

	if latest.Version != l.version {
		var ds card.Dataset
		if err := l.getJSON(ctx, latest.URL, maxDataset, &ds); err != nil {
			return fmt.Errorf("the dataset %s: %w", latest.Version, err)
		}

		if err := l.store(&ds); err != nil {
			return err
		}
	}

	// The translations are extra: an error keeps the last good ones and
	// does not fail the refresh.
	if err := l.refreshLocales(ctx); err != nil && ctx.Err() == nil {
		l.Log.Warn("refresh the translations", "error", err)
	}

	return nil
}

// maxLocalized is the largest language file that the loader reads.
const maxLocalized = 64 << 20

// localesURL returns the URL of the list of the languages (card.LocalesPath)
// next to the dataset pointer, or "" if the pointer URL does not end with
// card.LatestPath.
func (l *Loader) localesURL() string {
	base, ok := strings.CutSuffix(l.URL, card.LatestPath)
	if !ok {
		return ""
	}

	return base + card.LocalesPath
}

// refreshLocales reads the list of the languages, and each language file
// whose version changed. A language that is not in the list goes away.
func (l *Loader) refreshLocales(ctx context.Context) error {
	u := l.localesURL()
	if u == "" {
		return nil
	}

	var entries map[string]card.LocaleEntry
	if err := l.getJSON(ctx, u, maxPointer, &entries); err != nil {
		return fmt.Errorf("the languages: %w", err)
	}

	files := make(map[string]*card.Localized, len(entries))
	changed := len(entries) != len(l.localized)

	for code, e := range entries {
		if old := l.localized[code]; old != nil && old.Version == e.Version {
			files[code] = old

			continue
		}

		var f card.Localized
		if err := l.getJSON(ctx, e.URL, maxLocalized, &f); err != nil {
			l.Log.Warn("read a language", "locale", code, "error", err)

			if old := l.localized[code]; old != nil {
				files[code] = old
			}

			continue
		}

		if f.Locale == "" {
			f.Locale = code
		}

		// The entry names the version that the next refresh compares.
		if f.Version == "" {
			f.Version = e.Version
		}

		files[code] = &f
		changed = true

		l.Log.Info("language loaded", "locale", code, "version", f.Version,
			"translated", f.Translated, "cards", f.Cards)
	}

	if changed {
		l.localized = files
		l.locales.Store(locale.New(slices.Collect(maps.Values(files))))
		l.Engine().SetLocal(l.Locales().Local())
	}

	return nil
}

// maxPointer is the largest pointer file that the loader reads.
const maxPointer = 64 << 10

// getJSON reads a JSON file of at most limit bytes into v. A 404 before the
// first good dataset marks the dataset as missing.
func (l *Loader) getJSON(ctx context.Context, url string, limit int64, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	resp, err := l.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer l.close(resp)

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		if l.version == "" {
			l.missing.Store(true)
		}

		return errNotFound
	default:
		return errors.New(resp.Status)
	}

	return json.NewDecoder(io.LimitReader(resp.Body, limit)).Decode(v)
}

// store indexes a dataset and makes it the current one.
func (l *Loader) store(ds *card.Dataset) error {
	e, err := search.New(ds)
	if err != nil {
		return fmt.Errorf("index the dataset: %w", err)
	}

	e.SetLocal(l.Locales().Local())
	l.engine.Store(e)
	l.missing.Store(false)
	l.version = ds.Version
	l.Log.Info(
		"dataset loaded",
		"version",
		ds.Version,
		"cards",
		len(ds.Cards),
		"sets",
		len(ds.Sets),
		"community",
		len(ds.Community),
		"vaultAssault",
		len(ds.VaultAssault),
		"certainDarkness",
		len(ds.CertainDarkness),
	)

	return nil
}

func (l *Loader) close(resp *http.Response) {
	if err := resp.Body.Close(); err != nil {
		l.Log.Warn("close the dataset response", "error", err)
	}
}

// Run reads the dataset now and then at each interval, until the context
// ends. It logs the errors.
func (l *Loader) Run(ctx context.Context) {
	t := time.NewTicker(l.Interval)
	defer t.Stop()

	for {
		if err := l.Refresh(ctx); err != nil && ctx.Err() == nil {
			l.Log.Warn("refresh the dataset", "error", err)
		}

		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
