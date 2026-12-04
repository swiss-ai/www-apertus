# apertus-fetch — export API snapshots as JSON for Hugo

`scripts` is a small Go utility (stdlib only, no external dependencies) that
bundles the site's data export tools as subcommands. Each pulls content from
an external API and writes it as a JSON snapshot into the site's `data/`
folder, where Hugo consumes it at build time with the table shortcodes in
`layouts/shortcodes/` — no Markdown escaping round-trip.

| Subcommand | Source                                            | Snapshot            | Rendered by                        |
| ---------- | ------------------------------------------------- | ------------------- | ---------------------------------- |
| `baserow`  | [Baserow](https://baserow.io) table **view**       | `data/baserow.json` | `showcase-table`, `showcase-updated` |
| `zotero`   | [Zotero](https://www.zotero.org) **group library** | `data/zotero.json`  | `zotero-table`, `zotero-updated`   |

The program lives in the root Go module together with the Hugo site, so a
single `go.mod` (at the repository root) covers the theme and the scripts;
the subcommands use only the standard library.

## Prerequisites

- Go, the same toolchain the Hugo build uses (see `build.sh`)
- **baserow:** a Baserow *database token*: in Baserow go to
  *Settings → API tokens*, create a token and give it read access to the
  database containing your table
- **zotero:** the numeric *group ID* of the Zotero group, visible in the
  group URL: `https://www.zotero.org/groups/<group-id>/…`. For the Apertus
  group this is [6385576](https://www.zotero.org/groups/6385576/apertus).
  Public group libraries (like Apertus) need **no API key**; to read a
  *private* library, create a key at <https://www.zotero.org/settings/keys>.

## Configuration

| Environment variable | Purpose                                                       | Default                    |
| -------------------- | ------------------------------------------------------------- | -------------------------- |
| `BASEROW_API_KEY`    | Database token (required; `BASEROW_API_TOKEN` also accepted)   | –                          |
| `BASEROW_URL`        | Baserow API base URL                                          | `https://api.baserow.io`   |
| `ZOTERO_API_KEY`     | Zotero API key (optional; public groups need none)             | –                          |
| `ZOTERO_URL`         | Zotero API base URL                                           | `https://api.zotero.org`   |

Keep the secrets out of the shell history and the repository: put them in
your environment or a `.env` file (already git-ignored), e.g.

```sh
set -a; source scripts/.env; set +a
```

## Usage

Run from the repository root (table and view IDs are visible in the Baserow
web UI URL when you open a view: `…/database/<database-id>/table/<table-id>/<view-id>/…`):

```sh
# Showcase: writes data/baserow.json
go run ./scripts baserow -table 123 -view 45

# Research library: writes data/zotero.json
go run ./scripts zotero -group 6385576

# One collection, addressed by key or by exact name
go run ./scripts zotero -group 6385576 -collection DASRBNM5
go run ./scripts zotero -group 6385576 -collection "Apertus - Our papers"

# Several collections at once, comma-separated (keys or names, mixed freely)
go run ./scripts zotero -group 6385576 -collection "DASRBNM5,Performance"

# Custom output path
go run ./scripts baserow -table 123 -view 45 -out data/other.json

# Self-hosted Baserow instance
BASEROW_URL=https://baserow.example.org go run ./scripts baserow -table 123 -view 45
```

Each subcommand prints its flags and environment variables with `-h`.

### baserow flags

| Flag         | Purpose                                                       |
| ------------ | ------------------------------------------------------------- |
| `-table`     | Table ID (required; `-database` is an alias)                  |
| `-view`      | View ID; its filters, sortings and hidden columns are applied |
| `-out`       | Output path (default `data/baserow.json`)                     |
| `-page-size` | Rows per request, at most 200 (default 200)                   |
| `-url`       | Base URL, overrides `$BASEROW_URL`                            |

The tool paginates through the whole view
(`GET /api/database/rows/table/<table>/?user_field_names=true&view_id=<view>`)
and overwrites the output file with a JSON document:

```json
{
  "meta": {
    "table": 874809,
    "view": 2051696,
    "count": 72,
    "source": "https://api.baserow.io/api/database/rows/table/…",
    "generated": "2026-11-24T14:32:47Z"
  },
  "rows": [ … ]
}
```

The rows are passed through **byte-for-byte as the API returned them**
(field names in their human readable form, numbers as numbers, booleans as
booleans, multi-selects as arrays).

### zotero flags

| Flag          | Purpose                                                            |
| ------------- | ------------------------------------------------------------------ |
| `-group`      | Zotero group ID (required), e.g. `6385576`                         |
| `-collection` | Collection key(s) or name(s), comma-separated; limits the export   |
| `-out`        | Output path (default `data/zotero.json`)                           |
| `-limit`      | Items per request, at most 100 (default 100)                       |
| `-url`        | Base URL, overrides `$ZOTERO_URL`                                  |

The tool paginates through the whole library
(`GET /groups/<group>/items/top?limit=…&start=…`) and overwrites the output
file with a JSON document:

```json
{
  "meta": {
    "group": 6385576,
    "collection": "",
    "count": 33,
    "source": "https://api.zotero.org/groups/6385576/items/top?limit=100&start=0",
    "generated": "2026-11-24T14:32:47Z"
  },
  "collections": [
    {"key": "DASRBNM5", "name": "Apertus - Our papers", "numItems": 33}
  ],
  "items": [ … ]
}
```

The items are passed through **byte-for-byte as the API returned them**
(titles, creators and abstracts as strings, tags as arrays, dates as
strings). With several `-collection` values the items of each collection are
fetched separately and merged, keeping the first copy of items that belong
to more than one of them; `meta.collection` then lists the selected
collection names, comma-separated. Collection names that contain a comma
cannot be split reliably, so address those by their key.

Commit the generated files, so the site builds without API credentials.

## Rendering in Hugo

Snapshots are not part of Hugo's `.Site.Data` tree; templates load them with
`os.ReadFile` + `transform.Unmarshal`, which preserves the original field
names and types. Two shortcode pairs do this for you in any content page:

```markdown
{{< showcase-table id="usecases" types="Fine-tune,Hosting" >}}
{{< showcase-updated href="https://baserow.io/database/…" >}}
```

| Shortcode          | Source   | Purpose                                                             |
| ------------------ | -------- | ------------------------------------------------------------------- |
| `showcase-table`   | baserow  | Rows as a filterable, sortable table with expandable rows           |
| `showcase-updated` | baserow  | "Snapshot of the project database, generated …" provenance line     |
| `zotero-table`     | zotero   | Items as a filterable, sortable table with expandable rows          |
| `zotero-updated`   | zotero   | "Snapshot of the Zotero group library, generated …" provenance line |

`showcase-table` parameters:

| Parameter  | Purpose                                                      |
| ---------- | ------------------------------------------------------------ |
| `id`       | Unique DOM id of the table (required for several per page)   |
| `src`      | Snapshot path relative to `data/` (default `baserow.json`)   |
| `types`    | Comma-separated `Type` values to include; omit for all types |
| `active`   | `"false"` also renders rows with `Active = false`            |
| `truncate` | Maximum description length in the summary cell (default 160) |

`zotero-table` parameters:

| Parameter     | Purpose                                                                                   |
| ------------- | ----------------------------------------------------------------------------------------- |
| `id`          | Unique DOM id of the table (required for several per page)                                 |
| `src`         | Snapshot path relative to `data/` (default `zotero.json`)                                  |
| `collections` | Comma-separated collection names or keys to include; omit for all                          |
| `sort`        | `year` (default, reverse chronological by publication date) or `title` (alphabetical)      |

Pages using either table shortcode must set `data_tables: true` in their
front matter, so the table stylesheet and the
[List.js](https://listjs.com) script (vendored through the jsDelivr CDN) are
loaded on that page. Showcase rows are ordered newest first by their
`Created on` date. The table markup is plain HTML — without JavaScript it
still renders as a static table with native `<details>` accordions.

Templates can also call the underlying partials directly:

```go-html-template
{{ partial "showcase-table.html" (dict "id" "usecases" "types" "Fine-tune") }}
{{ partial "zotero-table.html" (dict "id" "papers" "collections" "Apertus - Our papers") }}
```

The shortcodes render nothing and log a Hugo warning when the snapshot is
missing or nothing matches, so a forgotten export never breaks a build.

## Tests

```sh
go test ./scripts
```

The tests cover pagination, the collection legend, deleted collections,
name/key resolution for one or several comma-separated collections,
cross-collection duplicate merging, authentication headers and JSON
passthrough (field order, value types, special characters) using fake HTTP
transports (no network access needed).

## Optional: refreshing in CI

Snapshots are committed, so the regular deploy workflow needs no secret. To
refresh them automatically, add a workflow (or a step in the existing deploy
workflow) before the build:

```yaml
- name: Refresh API snapshots
  env:
    BASEROW_URL: ${{ secrets.BASEROW_URL }}       # if self-hosted
    BASEROW_API_KEY: ${{ secrets.BASEROW_API_KEY }}
    ZOTERO_API_KEY: ${{ secrets.ZOTERO_API_KEY }} # only for private libraries
  run: |
    go run ./scripts baserow -table 123 -view 45
    go run ./scripts zotero -group 6385576
    # commit & push changes, e.g. with EndBug/add-and-commit
```
