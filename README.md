# keyforge-gallery

Part of [keyforge.cards](https://github.com/dmikalova/keyforge.cards).

The KeyForge card gallery at gallery.keyforge.cards.

- Go, templ, and Datastar.
- The card data and the query engine come from
  [keyforge-data](https://github.com/dmikalova/keyforge-data).
- Cloud Run, with the images in the public bucket of the keyforge-cards stack.

Read [CONTEXT.md](CONTEXT.md) for the vocabulary. Read [docs/adr](docs/adr) for
the design decisions. The open work is in Notion, on the "Projects / KeyForge"
page.

The card text, images, and icons are the property of Ghost Galaxy. This project
is a fan project and is not affiliated with Ghost Galaxy.

## Routes

| Route             | Purpose                                                       |
| ----------------- | ------------------------------------------------------------- |
| `GET /?q=`        | The search page with the first batch and the facets           |
| `GET /batch`      | The next batch, as a Datastar event stream                    |
| `GET /results`    | A search bar operation (type, Enter, facet), as events        |
| `GET /card`       | The card view, or a random card of the query, as events       |
| `GET /random?q=`  | A redirect to one random card of the query, without JS        |
| `GET /syntax`     | The search examples                                           |
| `GET /api/cards`  | The results as JSON, with absolute image URLs                 |
| `GET /static/*`   | The embedded CSS, JS, fonts, and images                       |
| `GET /health`     | The dataset version and card count, as JSON                   |

Run it locally with `mage dev` and open <http://localhost:8080>. It builds
the site again after each change in `internal/` or `cmd/` and reloads the open
pages. Set `DEV_PORT` to use another port. Without `DATASET_URL`, it serves the
hand-written fixture. With the real data:

```sh
DATASET_URL=https://storage.googleapis.com/mklv-keyforge-cards-public/data/latest.json mage dev
```

`mage dev` also serves `/dev/sign-in?as=user|other|admin|roles&next=/path`,
which signs a test person in (login `client/clienttest`), with no database or
secrets. The route and the `-dev-sign-in` flag are in a build with the tag
`devsignin` only (`mage dev`, `mage ui:check`). The production binary has
neither.

The text of the search examples page (`/syntax`) is in
`internal/web/syntax.toml`. Run `mage dev`, open
<http://localhost:8080/syntax>, and edit the file: the page reloads on each
save.
