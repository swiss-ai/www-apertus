# zotero-fetch — export a Zotero group library as JSON for Hugo

`scripts/zotero` is a small Go utility (stdlib only) that pulls the
top-level items of a [Zotero](https://www.zotero.org) **group library**
through the [Web API v3](https://www.zotero.org/support/dev/web_api/v3/basics)
and writes them as a JSON snapshot into the site's `data/` folder. Hugo
consumes that snapshot at build time with the `zotero-table` and
`zotero-updated` shortcodes (`layouts/shortcodes/`), which render the items
as a filterable, sortable table with expandable rows — no Markdown escaping
round-trip.

It is a self-contained Go module, so it does not interfere with Hugo's
module graph (`go.mod` / `hugo.toml` at the repository root).

## Prerequisites

- Go 1.21+
- The numeric **group ID** of the Zotero group, visible in the group URL:
  `https://www.zotero.org/groups/<group-id>/…`. For the Apertus group this
  is [6385576](https://www.zotero.org/groups/6385576/apertus).
- Public group libraries (like Apertus) need **no API key**. To read a
  *private* library, create a key at
  <https://www.zotero.org/settings/keys> and give it read access to the
  group.

## Configuration

| Environment variable | Purpose                                    | Default                    |
| -------------------- | ------------------------------------------ | -------------------------- |
| `ZOTERO_API_KEY`     | API key (optional; public groups need none) | –                        |
| `ZOTERO_URL`          | API base URL                              | `https://api.zotero.org`    |

Keep the key out of the shell history and the repository: put it in your
environment or a `.env` file (already git-ignored), e.g.

```sh
set -a; source .env; set +a
```

## Usage

Run the tool from **inside** `scripts/zotero` (it is its own Go module,
so the repository root does not see it):

```sh
cd scripts/zotero && go run . -group 6385576
```

Collection keys and names are visible in the Zotero web UI or via the
[collections endpoint](https://api.zotero.org/groups/6385576/collections):

```sh
# Whole library (all top-level items, all collections)
go run . -group 6385576

# One collection, addressed by key or by exact name
go run . -group 6385576 -collection DASRBNM5
go run . -group 6385576 -collection "Apertus - Our papers"

# Several collections at once, comma-separated (keys or names, mixed freely)
go run . -group 6385576 -collection "DASRBNM5,Performance"

# Custom output path
go run . -group 6385576 -out ../../data/zotero.json
```

Flags:

| Flag          | Purpose                                                     |
| ------------ | ----------------------------------------------------------- |
| `-group`      | Zotero group ID (required), e.g. `6385576`                  |
| `-collection` | Collection key(s) or name(s), comma-separated; limits the export |
| `-out`        | Output path (default `data/zotero.json`)                    |
| `-limit`      | Items per request, at most 100 (default 100)               |
| `-url`        | Base URL, overrides `$ZOTERO_URL`                            |

The tool paginates through the whole library
(`GET /groups/<group>/items/top?limit=…&start=…`) and overwrites the
output file with a JSON document:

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
strings). With several `-collection` values the items of each collection
are fetched separately and merged, keeping the first copy of items that
belong to more than one of them; `meta.collection` then lists the selected
collection names, comma-separated. Collection names that contain a comma
cannot be split reliably, so address those by their key. Commit the
generated file, so the site builds without API credentials.

## Rendering in Hugo

Snapshots are not part of Hugo's `.Site.Data` tree; templates load them with
`os.ReadFile` + `transform.Unmarshal`, which preserves the original field
names and types. Two shortcodes do this for you in any content page:

```markdown
{{< zotero-table id="papers" collections="Apertus - Our papers" >}}
{{< zotero-updated href="https://www.zotero.org/groups/6385576/apertus" >}}
```

| Shortcode         | Purpose                                                   |
| ----------------- | --------------------------------------------------------- |
| `zotero-table`    | Items as a filterable, sortable table with expandable rows |
| `zotero-updated`  | "Snapshot of the Zotero group library, generated …" provenance line |

`zotero-table` parameters:

| Parameter      | Purpose                                                       |
| -------------- | ------------------------------------------------------------- |
| `id`           | Unique DOM id of the table (required for several per page)     |
| `src`          | Snapshot path relative to `data/` (default `zotero.json`)      |
| `collections`  | Comma-separated collection names or keys to include; omit for all |
| `sort`         | `year` (default, reverse chronological by publication date) or `title` (alphabetical) |

Pages using `zotero-table` must set `data_tables: true` in their front
matter, so the table stylesheet and the [List.js](https://listjs.com) script
(vendored through the jsDelivr CDN) are loaded on that page. The table
markup is plain HTML — without JavaScript it still renders as a static
table with native `<details>` accordions.

Templates can call the underlying partial directly:

```go-html-template
{{ partial "zotero-table.html" (dict "id" "papers" "collections" "Apertus - Our papers") }}
```

The shortcodes render nothing and log a Hugo warning when the snapshot is
missing or no item matches, so a forgotten export never breaks a build.

## Tests

```sh
cd scripts/zotero && go test .
```

The tests cover pagination (limit/start), the collection legend, deleted
collections, name/key resolution for one or several comma-separated
collections, cross-collection duplicate merging, authentication headers
and JSON passthrough using a fake HTTP transport (no network access
needed).

## Optional: refreshing in CI

Snapshots are committed, so the regular deploy workflow needs no secret.
To refresh them automatically, add a workflow (or a step in the existing
deploy workflow) before the build:

```yaml
- name: Refresh Zotero snapshot
  env:
    ZOTERO_API_KEY: ${{ secrets.ZOTERO_API_KEY }}   # only for private libraries
  run: |
    cd scripts/zotero
    go run . -group 6385576
    # commit & push changes, e.g. with EndBug/add-and-commit
```
