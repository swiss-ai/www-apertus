package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// fakeTransport intercepts the client's requests and answers with canned
// responses, so the tests never touch the network. Item and collection
// payloads are raw JSON arrays, exactly as Zotero would send them.
type fakeTransport struct {
	collectionsJSON map[int]string // start offset -> raw JSON array of collections
	itemsJSON       map[int]string // start offset -> raw JSON array of items
	forceStatus     int            // if non-zero, every request fails with it

	requests []*http.Request
}

func (f *fakeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	f.requests = append(f.requests, req)

	if f.forceStatus != 0 {
		resp := &http.Response{StatusCode: f.forceStatus, Header: make(http.Header), Request: req}
		resp.Body = io.NopCloser(strings.NewReader("nope"))
		return resp, nil
	}

	q := req.URL.Query()
	start, _ := strconv.Atoi(q.Get("start"))

	var body string
	switch {
	case strings.HasSuffix(req.URL.Path, "/collections"):
		body = f.collectionsJSON[start]
	default: // items/top or collections/{key}/items/top
		body = f.itemsJSON[start]
	}

	resp := &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Request: req}
	resp.Body = io.NopCloser(bytes.NewReader([]byte(body)))
	resp.Header.Set("Content-Type", "application/json")
	return resp, nil
}

// patchTransport swaps http.DefaultTransport for the fake and returns a
// restore function; a client with no Transport of its own falls back to the
// default one, which is how run()'s inline client reaches the fake.
func patchTransport(fake http.RoundTripper) func() {
	original := http.DefaultTransport
	http.DefaultTransport = fake
	return func() { http.DefaultTransport = original }
}

// fixtureItems provides page payloads with fields in a deliberate,
// non-alphabetical order and with JSON values of mixed types (number,
// string, array), exactly as Zotero would send them. Page zero carries a
// full page of two items (matching the test's page size), page two a short
// page of one item, so the limit/start pagination is exercised.
var fixtureItems = map[int]string{
	0: `[
		{"key": "ZNB8Q8DX", "version": 1727, "data": {
			"key": "ZNB8Q8DX", "itemType": "preprint",
			"title": "Are Emergent Abilities of Large Language Models a Mirage?",
			"creators": [{"creatorType": "author", "firstName": "Rylan", "lastName": "Schaeffer"}],
			"abstractNote": "Recent work claims that large language models display emergent abilities.",
			"url": "http://arxiv.org/abs/2304.15004",
			"tags": [{"tag": "Computer Science - Machine Learning", "type": 1}],
			"collections": ["YYL96Y7A"]
		}},
		{"key": "PYHIE7HH", "version": 1731, "data": {"parentItem": "ZNB8Q8DX"}}
	]`,
	2: `[{"key": "HJZ88XN3", "data": {
		"key": "HJZ88XN3", "itemType": "preprint",
		"title": "Training Foundation Models with a Single Algorithm"
	}}]`,
}

// fixtureCollections provides a legend with one deleted collection, which
// the fetcher must skip.
var fixtureCollections = map[int]string{
	0: `[
		{"key": "DASRBNM5", "meta": {"numItems": 33}, "data": {"name": "Apertus - Our papers", "deleted": false}},
		{"key": "FBM8CAYP", "meta": {"numItems": 1}, "data": {"name": "Biblio-Bibtex", "deleted": true}}
	]`,
}

func testConfig(outDir string) config {
	return config{
		baseURL:  "https://api.zotero.org",
		apiKey:   "",
		groupID:  6385576,
		outPath:  filepath.Join(outDir, "zotero.json"),
		pageSize: 2, // small page size so the fixtures drive real pagination
	}
}

func TestFetchAllAndRenderJSON(t *testing.T) {
	transport := &fakeTransport{collectionsJSON: fixtureCollections, itemsJSON: fixtureItems}
	cfg := testConfig(t.TempDir())

	snap, err := fetchAll(cfg, &http.Client{Transport: transport})
	if err != nil {
		t.Fatalf("fetchAll: %v", err)
	}
	if len(snap.items) != 3 {
		t.Fatalf("fetched %d items, want 3 (a full page of two plus a short page of one)", len(snap.items))
	}
	if len(snap.collections) != 1 {
		t.Fatalf("legend has %d collections, want 1 (the deleted one is skipped)", len(snap.collections))
	}

	// Items are kept as raw JSON, byte-for-byte as the API sent them.
	if got := string(snap.items[0]); !strings.Contains(got, `"title": "Are Emergent Abilities of Large Language Models a Mirage?"`) {
		t.Errorf("first item = %s, want the untouched API item", got)
	}

	// Requests carry the Web API v3 version header.
	if got := transport.requests[0].Header.Get("Zotero-API-Version"); got != "3" {
		t.Errorf("Zotero-API-Version header = %q, want 3", got)
	}
	first := transport.requests[0].URL
	if first.Path != "/groups/6385576/collections" {
		t.Errorf("first request path = %q", first.Path)
	}
	if got := first.Query(); got.Get("format") != "json" || got.Get("limit") != "100" || got.Get("start") != "0" {
		t.Errorf("first request query = %v", got)
	}
	if got := transport.requests[1].URL; got.Path != "/groups/6385576/items/top" {
		t.Errorf("second request path = %q", got.Path)
	}
	if got := transport.requests[2].URL.Query().Get("start"); got != "2" {
		t.Errorf("third request start = %q, want 2 (pagination)", got)
	}

	generated := time.Date(2026, 11, 24, 14, 32, 47, 0, time.UTC)
	data, err := renderJSON(snap, generated)
	if err != nil {
		t.Fatalf("renderJSON: %v", err)
	}

	var export exportFile
	if err := json.Unmarshal(data, &export); err != nil {
		t.Fatalf("export is not valid JSON: %v\n%s", err, data)
	}
	if export.Meta.Group != 6385576 || export.Meta.Count != 3 {
		t.Errorf("meta = %+v, want group 6385576, count 3", export.Meta)
	}
	if !export.Meta.Generated.Equal(generated) {
		t.Errorf("meta.generated = %v, want %v", export.Meta.Generated, generated)
	}
	if len(export.Collections) != 1 || export.Collections[0].Name != "Apertus - Our papers" {
		t.Errorf("collections = %+v, want the one non-deleted collection", export.Collections)
	}
	if len(export.Items) != 3 {
		t.Errorf("export has %d items, want 3", len(export.Items))
	}
}

func TestResolveCollection(t *testing.T) {
	legend := []collectionEntry{
		{key: "DASRBNM5", name: "Apertus - Our papers", numItems: 33},
		{key: "YYL96Y7A", name: "Performance", numItems: 11},
	}

	// By key.
	if entry, err := resolveCollection("YYL96Y7A", legend); err != nil || entry.name != "Performance" {
		t.Errorf("resolveCollection by key: %v %+v", err, entry)
	}
	// By exact name (case-insensitive).
	if entry, err := resolveCollection("apertus - our papers", legend); err != nil || entry.key != "DASRBNM5" {
		t.Errorf("resolveCollection by name: %v %+v", err, entry)
	}
	// Unknown values must fail.
	if _, err := resolveCollection("No such collection", legend); err == nil {
		t.Error("resolveCollection with an unknown value should fail")
	}
}

func TestSplitCollectionSelectors(t *testing.T) {
	if got := splitCollectionSelectors(""); got != nil {
		t.Errorf("splitCollectionSelectors(\"\") = %v, want nil", got)
	}
	got := splitCollectionSelectors(" DASRBNM5 , apertus - our papers ,, ")
	want := []string{"DASRBNM5", "apertus - our papers"}
	if len(got) != len(want) {
		t.Fatalf("splitCollectionSelectors = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("splitCollectionSelectors = %q, want %q", got, want)
		}
	}
}

func TestResolveCollections(t *testing.T) {
	legend := []collectionEntry{
		{key: "DASRBNM5", name: "Apertus - Our papers", numItems: 33},
		{key: "YYL96Y7A", name: "Performance", numItems: 11},
	}

	// Mixed keys and names, resolved in the requested order, without
	// duplicates (the same collection named by key and by name).
	got, err := resolveCollections([]string{"Performance", "DASRBNM5", "apertus - our papers", "DASRBNM5"}, legend)
	if err != nil {
		t.Fatalf("resolveCollections: %v", err)
	}
	wantKeys := []string{"YYL96Y7A", "DASRBNM5"}
	if len(got) != len(wantKeys) {
		t.Fatalf("resolveCollections resolved %d entries, want %d", len(got), len(wantKeys))
	}
	for i, entry := range got {
		if entry.key != wantKeys[i] {
			t.Errorf("resolveCollections[%d] = %s, want %s", i, entry.key, wantKeys[i])
		}
	}

	// Unknown values fail the whole run, with all of them named.
	if _, err := resolveCollections([]string{"Nope", "DASRBNM5", "Nada"}, legend); err == nil ||
		!strings.Contains(err.Error(), "Nope") || !strings.Contains(err.Error(), "Nada") {
		t.Errorf("resolveCollections with unknown values = %v, want an error naming both", err)
	}
}

func TestFetchAllMultipleCollections(t *testing.T) {
	legend := map[int]string{
		0: `[
			{"key": "DASRBNM5", "meta": {"numItems": 33}, "data": {"name": "Apertus - Our papers", "deleted": false}},
			{"key": "YYL96Y7A", "meta": {"numItems": 2}, "data": {"name": "Performance", "deleted": false}}
		]`,
	}
	transport := &fakeTransport{collectionsJSON: legend, itemsJSON: fixtureItems}
	cfg := testConfig(t.TempDir())
	cfg.collection = "DASRBNM5,Performance" // one by key, one by name

	snap, err := fetchAll(cfg, &http.Client{Transport: transport})
	if err != nil {
		t.Fatalf("fetchAll: %v", err)
	}

	// Both collections are fetched in order, each with its own pagination.
	type request struct{ path, start string }
	var got []request
	for _, req := range transport.requests {
		got = append(got, request{req.URL.Path, req.URL.Query().Get("start")})
	}
	want := []request{
		{"/groups/6385576/collections", "0"},
		{"/groups/6385576/collections/DASRBNM5/items/top", "0"},
		{"/groups/6385576/collections/DASRBNM5/items/top", "2"},
		{"/groups/6385576/collections/YYL96Y7A/items/top", "0"},
		{"/groups/6385576/collections/YYL96Y7A/items/top", "2"},
	}
	if len(got) != len(want) {
		t.Fatalf("made %d requests, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("request %d = %v, want %v", i+1, got[i], want[i])
		}
	}

	// Both collections serve the same fixture items, so the merged list
	// must contain each item once, not twice.
	if len(snap.items) != 3 {
		t.Fatalf("merged %d items, want 3 (duplicates across collections are dropped)", len(snap.items))
	}

	// The metadata names both collections.
	data, err := renderJSON(snap, time.Date(2026, 11, 24, 14, 32, 47, 0, time.UTC))
	if err != nil {
		t.Fatalf("renderJSON: %v", err)
	}
	var export exportFile
	if err := json.Unmarshal(data, &export); err != nil {
		t.Fatalf("export is not valid JSON: %v\n%s", err, data)
	}
	if export.Meta.Collection != "Apertus - Our papers, Performance" {
		t.Errorf("meta.collection = %q, want both collection names", export.Meta.Collection)
	}

	// One unknown value fails the whole export, naming the offender.
	cfg.collection = "DASRBNM5,Missing"
	if _, err := fetchAll(cfg, &http.Client{Transport: transport}); err == nil || !strings.Contains(err.Error(), "Missing") {
		t.Errorf("fetchAll with an unknown collection = %v, want an error naming it", err)
	}
}

func TestGetJSONErrorHints(t *testing.T) {
	testcases := []struct {
		status int
		hint   string
	}{
		{http.StatusForbidden, "check the -group ID"},
		{http.StatusNotFound, "check the -group and -collection values"},
	}
	for _, tc := range testcases {
		transport := &fakeTransport{forceStatus: tc.status}
		client := &http.Client{Transport: transport}
		_, err := getJSON(client, "", "https://api.zotero.org/groups/6385576/items/top")
		if err == nil {
			t.Fatalf("status %d: expected an error", tc.status)
		}
		if !strings.Contains(err.Error(), tc.hint) {
			t.Errorf("status %d: error %q misses hint %q", tc.status, err, tc.hint)
		}
	}
}

func TestRunEndToEnd(t *testing.T) {
	restore := patchTransport(&fakeTransport{collectionsJSON: fixtureCollections, itemsJSON: fixtureItems})
	defer restore()

	out := filepath.Join(t.TempDir(), "data", "zotero.json")
	env := func(string) string { return "" } // neither ZOTERO_URL nor ZOTERO_API_KEY is set

	var stdout, stderr bytes.Buffer
	code := run([]string{"-group", "6385576", "-limit", "2", "-out", out}, env, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run exit code = %d, stderr: %s", code, stderr.String())
	}
	content, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("reading output: %v", err)
	}
	for _, want := range []string{"\"meta\"", "\"collections\"", "\"items\"", "Are Emergent Abilities"} {
		if !strings.Contains(string(content), want) {
			t.Errorf("output file misses %q:\n%s", want, content)
		}
	}
	if !strings.Contains(stdout.String(), "wrote "+out+" (3 items)") {
		t.Errorf("unexpected summary output: %s", stdout.String())
	}
}

func TestRunRequiresGroup(t *testing.T) {
	env := func(string) string { return "" }
	var stdout, stderr bytes.Buffer
	if code := run([]string{}, env, &stdout, &stderr); code == 0 {
		t.Error("run without -group should fail")
	}
	if !strings.Contains(stderr.String(), "-group") {
		t.Errorf("error should mention -group, got: %s", stderr.String())
	}
}

func TestRenderJSONEmpty(t *testing.T) {
	snap := &snapshot{groupID: 1, count: 0}
	data, err := renderJSON(snap, time.Now().UTC())
	if err != nil {
		t.Fatalf("renderJSON: %v", err)
	}
	var export exportFile
	if err := json.Unmarshal(data, &export); err != nil {
		t.Fatalf("export is not valid JSON: %v\n%s", err, data)
	}
	if export.Items == nil || len(export.Items) != 0 {
		t.Errorf("empty export should carry an empty items array, got %s", data)
	}
	if export.Collections == nil || len(export.Collections) != 0 {
		t.Errorf("empty export should carry an empty collections array, got %s", data)
	}
	if strings.Contains(string(data), "\"collection\"") {
		t.Errorf("empty collection should be omitted from the metadata, got %s", data)
	}
}
