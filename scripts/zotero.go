// The zotero command exports the top-level items of a Zotero group library
// as a JSON snapshot, ready to be committed to the Hugo site's data/ folder
// and rendered at build time with the zotero-table shortcode
// (layouts/shortcodes/zotero-table.html and its partial).
//
// Configuration is read from the environment:
//
//	ZOTERO_URL      API base URL, e.g. https://api.zotero.org (default)
//	ZOTERO_API_KEY  API key from https://www.zotero.org/settings/keys
//	                (optional: public group libraries need no key)
//
// The API key must never appear on the command line; use flags only for the
// non-secret parameters:
//
//	go run ./scripts zotero -group 6385576
//	go run ./scripts zotero -group 6385576 -collection "Apertus - Our papers"
//	go run ./scripts zotero -group 6385576 -collection "DASRBNM5,YYL96Y7A"
//	go run ./scripts zotero -group 6385576 -out data/zotero.json
//
// Items are fetched from
//
//	GET {ZOTERO_URL}/groups/{group}/items/top?limit=…&start=…
//
// so child attachments and trashed items are excluded, and the whole group
// library (or each requested collection) is paginated through with
// limit/start (the Zotero Web API allows at most 100 items per request; see
// https://www.zotero.org/support/dev/web_api/v3/basics). The collection
// legend is fetched from
//
//	GET {ZOTERO_URL}/groups/{group}/collections
//
// so -collection accepts one or more comma-separated collection keys
// (e.g. DASRBNM5,YYL96Y7A) or human-readable collection names (e.g.
// "Apertus - Our papers"). With several collections the items are fetched
// one collection at a time and merged, keeping the first copy of each item
// that belongs to more than one of them.
//
// The snapshot file has the shape
//
//	{"meta": {"group": …, "collection": …, "count": …, "source": …, "generated": …},
//	           ("collection" lists the selected collection names, comma-separated)
//	 "collections": [ {"key": …, "name": …, "numItems": …}, … ],
//	 "items": [ …the items, exactly as the API returned them… ]}
//
// Hugo templates load it with os.ReadFile + transform.Unmarshal, which keeps
// the original field names and value types (no Markdown escaping round-trip).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	zoteroDefaultURL = "https://api.zotero.org"
	zoteroPageSize   = 100 // the Zotero Web API returns at most 100 items per request
	zoteroMaxPages   = 1000
	zoteroUserAgent  = "www-apertus-zotero-fetch"
)

// zoteroSnapshot is the complete, paginated result of one export run. Items
// are kept as raw JSON, so they are written back byte-for-byte as Zotero
// sent them.
type zoteroSnapshot struct {
	groupID     int
	selected    []collectionEntry // the resolved -collection values; empty for the whole library
	count       int
	sourceURL   string
	collections []collectionEntry
	items       []json.RawMessage
}

// collectionEntry is one entry of the legend that maps collection keys to
// their human-readable names (and item counts).
type collectionEntry struct {
	key      string
	name     string
	numItems int
}

// zoteroExportFile is the on-disk shape of a snapshot.
type zoteroExportFile struct {
	Meta        zoteroExportMeta  `json:"meta"`
	Collections []exportEntry     `json:"collections"`
	Items       []json.RawMessage `json:"items"`
}

// zoteroExportMeta documents where a snapshot came from and when it was
// taken.
type zoteroExportMeta struct {
	Group      int       `json:"group"`
	Collection string    `json:"collection,omitempty"`
	Count      int       `json:"count"`
	Source     string    `json:"source"`
	Generated  time.Time `json:"generated"`
}

// exportEntry is the on-disk shape of one legend entry.
type exportEntry struct {
	Key      string `json:"key"`
	Name     string `json:"name"`
	NumItems int    `json:"numItems"`
}

type zoteroConfig struct {
	baseURL    string
	apiKey     string
	groupID    int
	collection string
	outPath    string
	pageSize   int
}

func runZotero(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	cfg, err := parseZoteroFlags(args, getenv, stderr)
	if err != nil {
		return 2 // the message has already been printed
	}

	snap, err := fetchAll(cfg, &http.Client{Timeout: 30 * time.Second})
	if err != nil {
		fmt.Fprintf(stderr, "zotero: %v\n", err)
		return 1
	}

	data, err := renderZoteroJSON(snap, time.Now().UTC())
	if err != nil {
		fmt.Fprintf(stderr, "zotero: encoding JSON: %v\n", err)
		return 1
	}
	if err := os.MkdirAll(filepath.Dir(cfg.outPath), 0o755); err != nil {
		fmt.Fprintf(stderr, "zotero: creating output directory: %v\n", err)
		return 1
	}
	if err := os.WriteFile(cfg.outPath, data, 0o644); err != nil {
		fmt.Fprintf(stderr, "zotero: writing %s: %v\n", cfg.outPath, err)
		return 1
	}

	fmt.Fprintf(stdout, "wrote %s (%d items)\n", cfg.outPath, len(snap.items))
	return 0
}

func parseZoteroFlags(args []string, getenv func(string) string, stderr io.Writer) (zoteroConfig, error) {
	fs := flag.NewFlagSet("zotero", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, zoteroUsage)
	}
	fail := func(err error) (zoteroConfig, error) {
		fmt.Fprintf(stderr, "zotero: %v\n\n", err)
		fmt.Fprint(stderr, zoteroUsage)
		return zoteroConfig{}, err
	}

	var (
		groupFlag      = fs.Int("group", 0, "Zotero group ID (required)")
		collectionFlag = fs.String("collection", "", "comma-separated collection keys or names (optional)")
		outFlag        = fs.String("out", "", "output JSON path (default data/zotero.json)")
		limitFlag      = fs.Int("limit", zoteroPageSize, "items per request (Zotero allows at most 100)")
		urlFlag        = fs.String("url", "", "API base URL (overrides $ZOTERO_URL)")
	)
	if err := fs.Parse(args); err != nil {
		return zoteroConfig{}, err
	}
	if fs.NArg() > 0 {
		return fail(fmt.Errorf("unexpected argument %q", fs.Arg(0)))
	}

	if *groupFlag <= 0 {
		return fail(fmt.Errorf("the -group flag is required"))
	}
	if *limitFlag <= 0 || *limitFlag > zoteroPageSize {
		return fail(fmt.Errorf("invalid -limit %d (must be between 1 and %d)", *limitFlag, zoteroPageSize))
	}

	apiKey := getenv("ZOTERO_API_KEY") // optional: public group libraries need no key

	baseURL := *urlFlag
	if baseURL == "" {
		baseURL = getenv("ZOTERO_URL")
	}
	if baseURL == "" {
		baseURL = zoteroDefaultURL
	}

	outPath := *outFlag
	if outPath == "" {
		outPath = filepath.Join("data", "zotero.json")
	}

	return zoteroConfig{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiKey:     apiKey,
		groupID:    *groupFlag,
		collection: *collectionFlag,
		outPath:    outPath,
		pageSize:   *limitFlag,
	}, nil
}

// fetchAll collects the collection legend and the (optionally filtered)
// top-level items of a group library. With one or more -collection values,
// the items of each collection are fetched separately and merged, dropping
// items that appear in more than one of them.
func fetchAll(cfg zoteroConfig, client *http.Client) (*zoteroSnapshot, error) {
	legend, err := fetchCollections(cfg, client)
	if err != nil {
		return nil, err
	}

	snap := &zoteroSnapshot{groupID: cfg.groupID, collections: legend}

	if selectors := splitCollectionSelectors(cfg.collection); len(selectors) > 0 {
		selected, err := resolveCollections(selectors, legend)
		if err != nil {
			return nil, err
		}
		snap.selected = selected
		items, source, err := fetchCollectionItems(cfg, client, selected)
		if err != nil {
			return nil, err
		}
		snap.items = items
		snap.sourceURL = source
	} else {
		items, source, err := fetchItems(cfg, client, fmt.Sprintf("%s/groups/%d/items/top", cfg.baseURL, cfg.groupID))
		if err != nil {
			return nil, err
		}
		snap.items = items
		snap.sourceURL = source
	}
	snap.count = len(snap.items)
	return snap, nil
}

// splitCollectionSelectors splits a comma-separated -collection value into
// individual selectors. Collection keys never contain commas, so collection
// names that do must be addressed by their key.
func splitCollectionSelectors(value string) []string {
	var selectors []string
	for _, part := range strings.Split(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			selectors = append(selectors, part)
		}
	}
	return selectors
}

// resolveCollections resolves every selector by key or (case-insensitively)
// by name and returns the matching legend entries in the order requested,
// without duplicates. If any selector matches nothing, one error names all
// of the unknown values.
func resolveCollections(values []string, legend []collectionEntry) ([]collectionEntry, error) {
	var (
		selected []collectionEntry
		seen     = map[string]bool{}
		unknown  []string
	)
	for _, value := range values {
		entry, err := resolveCollection(value, legend)
		if err != nil {
			unknown = append(unknown, value)
			continue
		}
		if !seen[entry.key] {
			seen[entry.key] = true
			selected = append(selected, entry)
		}
	}
	if len(unknown) > 0 {
		quoted := make([]string, len(unknown))
		for i, value := range unknown {
			quoted[i] = strconv.Quote(value)
		}
		return nil, fmt.Errorf("collection(s) %s not found; pass collection keys (e.g. DASRBNM5) or exact names from the Zotero group", strings.Join(quoted, ", "))
	}
	return selected, nil
}

// fetchCollectionItems fetches the top-level items of each collection and
// merges them in the requested order, keeping the first copy of items that
// belong to more than one of the collections. The returned source URL is the
// first request of the run, for inclusion in the snapshot metadata.
func fetchCollectionItems(cfg zoteroConfig, client *http.Client, entries []collectionEntry) ([]json.RawMessage, string, error) {
	var (
		items  []json.RawMessage
		source string
		seen   = map[string]bool{}
	)
	for i, entry := range entries {
		endpoint := fmt.Sprintf("%s/groups/%d/collections/%s/items/top", cfg.baseURL, cfg.groupID, entry.key)
		pageItems, firstURL, err := fetchItems(cfg, client, endpoint)
		if err != nil {
			return nil, "", fmt.Errorf("collection %s (%s): %w", entry.key, entry.name, err)
		}
		if i == 0 {
			source = firstURL
		}
		for _, item := range pageItems {
			key := itemKey(item)
			if seen[key] {
				continue
			}
			seen[key] = true
			items = append(items, item)
		}
	}
	return items, source, nil
}

// itemKey extracts an item's unique key from its raw JSON. Zotero items
// always carry a top-level key; if one were ever missing, the raw bytes
// themselves stand in for it, so identical payloads still deduplicate.
func itemKey(item json.RawMessage) string {
	var probe struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(item, &probe); err != nil || probe.Key == "" {
		return string(item)
	}
	return probe.Key
}

// collectionRaw is the shape of one collection as the Zotero API returns it
// (only the fields the legend needs).
type collectionRaw struct {
	Key  string `json:"key"`
	Meta struct {
		NumItems int `json:"numItems"`
	} `json:"meta"`
	Data struct {
		Name    string `json:"name"`
		Deleted bool   `json:"deleted"`
	} `json:"data"`
}

// fetchCollections pages through the collections of a group library and
// returns them as a legend ordered by name, skipping collections that were
// deleted in Zotero.
func fetchCollections(cfg zoteroConfig, client *http.Client) ([]collectionEntry, error) {
	endpoint := fmt.Sprintf("%s/groups/%d/collections", cfg.baseURL, cfg.groupID)

	query := url.Values{}
	query.Set("format", "json")
	query.Set("limit", strconv.Itoa(zoteroPageSize))

	var legend []collectionEntry
	for start := 0; ; start += zoteroPageSize {
		query.Set("start", strconv.Itoa(start))
		body, err := zoteroGetJSON(client, cfg.apiKey, endpoint+"?"+query.Encode())
		if err != nil {
			return nil, err
		}

		var raw []collectionRaw
		if err := json.Unmarshal(body, &raw); err != nil {
			return nil, fmt.Errorf("%s returned invalid JSON: %w", endpoint, err)
		}
		for _, c := range raw {
			if c.Data.Deleted {
				continue
			}
			legend = append(legend, collectionEntry{key: c.Key, name: c.Data.Name, numItems: c.Meta.NumItems})
		}
		if len(raw) < zoteroPageSize {
			break // last page
		}
	}
	sort.Slice(legend, func(i, j int) bool { return legend[i].name < legend[j].name })
	return legend, nil
}

// resolveCollection finds a legend entry by key or (case-insensitively) by
// name.
func resolveCollection(value string, legend []collectionEntry) (collectionEntry, error) {
	for _, entry := range legend {
		if entry.key == value {
			return entry, nil
		}
	}
	for _, entry := range legend {
		if strings.EqualFold(entry.name, value) {
			return entry, nil
		}
	}
	return collectionEntry{}, fmt.Errorf("collection %q not found; pass a collection key (e.g. DASRBNM5) or exact name from the Zotero group", value)
}

// fetchItems pages through all items of an endpoint with the limit/start
// pagination described in the Zotero Web API docs. The returned source URL is
// the first request of the run, for inclusion in the snapshot metadata.
func fetchItems(cfg zoteroConfig, client *http.Client, endpoint string) ([]json.RawMessage, string, error) {
	query := url.Values{}
	query.Set("format", "json")
	query.Set("limit", strconv.Itoa(cfg.pageSize))

	var items []json.RawMessage
	var source string
	for page := 0; page < zoteroMaxPages; page++ {
		query.Set("start", strconv.Itoa(page*cfg.pageSize))
		reqURL := endpoint + "?" + query.Encode()
		if page == 0 {
			source = reqURL
		}

		body, err := zoteroGetJSON(client, cfg.apiKey, reqURL)
		if err != nil {
			return nil, "", err
		}

		var pageItems []json.RawMessage
		if err := json.Unmarshal(body, &pageItems); err != nil {
			return nil, "", fmt.Errorf("%s returned invalid JSON: %w", reqURL, err)
		}
		items = append(items, pageItems...)

		if len(pageItems) < cfg.pageSize {
			return items, source, nil // last page
		}
	}
	return nil, "", fmt.Errorf("gave up after %d pages of %s", zoteroMaxPages, endpoint)
}

// zoteroGetJSON performs one authenticated GET request and returns the
// response body. The Zotero-API-Version header selects Web API v3; the
// optional Zotero-API-Key header authenticates against private libraries
// (public group libraries need no key).
func zoteroGetJSON(client *http.Client, apiKey, reqURL string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Zotero-API-Version", "3")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", zoteroUserAgent)
	if apiKey != "" {
		req.Header.Set("Zotero-API-Key", apiKey)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		hint := ""
		switch resp.StatusCode {
		case http.StatusForbidden:
			hint = " (check the -group ID, or set ZOTERO_API_KEY for private libraries)"
		case http.StatusNotFound:
			hint = " (check the -group and -collection values)"
		}
		return nil, fmt.Errorf("%s: %s%s: %s",
			truncate(reqURL, 120), resp.Status, hint, truncate(strings.TrimSpace(string(body)), 300))
	}
	return body, nil
}

// renderZoteroJSON produces the data-file contents: the export metadata, the
// collection legend and the items exactly as the API returned them. With no
// items the items array is empty rather than null, so downstream templates
// can range over it directly.
func renderZoteroJSON(snap *zoteroSnapshot, generated time.Time) ([]byte, error) {
	items := snap.items
	if items == nil {
		items = []json.RawMessage{}
	}
	collections := make([]exportEntry, 0, len(snap.collections))
	for _, c := range snap.collections {
		collections = append(collections, exportEntry{Key: c.key, Name: c.name, NumItems: c.numItems})
	}
	names := make([]string, len(snap.selected))
	for i, entry := range snap.selected {
		names[i] = entry.name
	}
	data, err := json.MarshalIndent(zoteroExportFile{
		Meta: zoteroExportMeta{
			Group:      snap.groupID,
			Collection: strings.Join(names, ", "),
			Count:      snap.count,
			Source:     snap.sourceURL,
			Generated:  generated.UTC().Round(time.Second),
		},
		Collections: collections,
		Items:       items,
	}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

const zoteroUsage = `Export a Zotero group library as a JSON snapshot for Hugo's data/ folder.

Usage:
  go run ./scripts zotero -group <id> [-collection <key-or-name>] [flags]

Flags:
  -group int      Zotero group ID (required), e.g. 6385576 for the Apertus group
  -collection str Collection keys or names, comma-separated; limits the export
                  to those collections (their items are merged, duplicates dropped)
  -out string     Output JSON path (default data/zotero.json)
  -limit int      Items per request, at most 100 (default 100)
  -url string     API base URL (overrides $ZOTERO_URL)

Environment:
  ZOTERO_URL      API base URL, default https://api.zotero.org
  ZOTERO_API_KEY  API key (optional; public group libraries need no key)
`
