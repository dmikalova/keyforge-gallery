# keyforge-gallery

Conventions for this repository. The vocabulary is in [CONTEXT.md](CONTEXT.md).
The decisions are in [docs/adr](docs/adr). The open work is in Notion, on the
"Projects / KeyForge" page. Record new open work there, not in a file in this
repository.

## Validation

Run `mage ci:fix && mage ci:check` before you call work done. It must print
`ALL GREEN`. The build step also fails if a `.templ` file changed without
`mage templ`.

Run `mage ui:check` before you push a change to a page, the CSS, or
`search.js`. It starts the site with the fixture dataset and checks the page
in headless Chrome at a desk width and a phone width. It needs Chrome, so it
is not part of `ci:check`. Set `DATASET_URL` to check the live dataset. The
screenshots go to `tmp/ui`.

`mage dev` and `mage ui:check` build with the tag `devsignin`, which adds
`/dev/sign-in?as=user|other|admin|roles&next=/path` (login
`client/clienttest`) behind the flag `-dev-sign-in`. The production binary
and the image have no such flag or route (`cmd/search/devsignin.go`). `ci:check`
builds, vets and tests with the tag too. The check signs in each person and
answers `/api/me` with a stub.

A local `mage ui:check` sends no request to a live site. Chrome sends each
request to a keyforge.cards host to the guard in `uicheck/liveguard.go`. The
guard answers a stub URL, such as `/api/view` of login, and blocks every
other live request. A blocked request fails the check. A signed-out page
sends no request to `/api/me` of login, and the check fails if it does. Add a
stub in `accountStubs` for a new live URL of a page.

## Package layout

| Path               | Role                                                         |
| ------------------ | ------------------------------------------------------------ |
| `cmd/search`       | The Cloud Run entrypoint: start the dataset loader, serve    |
| `internal/catalog` | The dataset loader (`data/latest.json` pointer), image URLs  |
| `internal/fixture` | The hand-written dataset for local work and tests            |
| `internal/locale`  | The card translations of each language, English fallback     |
| `internal/search`  | The query fields, the default printing, the sort, the facets |
| `internal/server`  | The routes: page, card page, batch, random, syntax, JSON     |
| `internal/web`     | templ pages, view models, and the embedded static files      |
| `uicheck`          | The browser checks of `mage ui:check` (its own Go module)    |

## Rules

- **Use a new browser feature as an enhancement.** A Baseline Newly available
  feature is allowed if the page still works without it. Do not add a
  polyfill. Do not use a feature that only one browser engine has.
- **The query is the state.** Every page state is in `?q=`. Do not add page
  state that the URL does not hold. `sort:random` gets a seed, `sort:random(N)`, by redirect.
- **The query language is in keyforge-data.** Add a field in
  `internal/search/fields.go`. Change the grammar in keyforge-data/query.
- **The fixture is not card data.** `internal/fixture/testdata/cards.json` is
  hand-written for the special cases. Some of its numbers and texts are made
  up. The site serves it only when `DATASET_URL` is not set.
- **Do not embed the dataset.** The site reads it from the public bucket, so
  a new dataset needs no deploy.
- **Commit the generated templ code.** Run `mage templ` after you edit a
  `.templ` file.
- **The frame and the themes come from keyforge-ui and mklv-ui.** Do not
  add a header, a footer, a dialog or a theme file here. `web.Site` gets
  them from `kfui.NewSite`. Change the house themes in keyforge-ui, and the
  components in mklv-ui.
- **The card view is the keyforge-ui card view.** `zoomView` renders
  `cardview.Card` (keyforge-ui `cardview`) in the mklv-ui `peek.Card`. The
  gallery-only parts go in `cardview.Options`: the filter buttons, the set
  filters, the All Sets row and grid, the per-printing switch and the
  Menagerie packet sections. Change the shared sections in keyforge-ui, so
  the deck page gets the change too. `/peek/{key}`
  serves the card view of one card to the other sites (`kfui.PeekURL`),
  with any origin allowed. Keep it a fragment, not a page.
- **Keep the JavaScript small.** Datastar loads the batches.
  `internal/web/static/js/search.js` holds only the zoom view, the card size,
  and the keyboard shortcuts.
- **A search page and a card page need the script cookie.** The `gate`
  package of mklv-ui answers `/?q=`, `/?card=` and `/card/{id}` with a small
  page that sets the `mk_js` cookie and loads the URL again, because a crawler
  with thousands of IPs took most of the egress. `gateLevel` in `gate.go`
  picks the routes. A signed-in person and a link preview bot pass. A search
  engine passes on a card page without a query, so the cards stay in its
  index. Every other route passes. Do not put a route that a server or a bot
  reads behind it, such as `/api/cards` or `/peek/{key}`.
