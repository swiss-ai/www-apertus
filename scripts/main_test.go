package main

import (
	"bytes"
	"net/http"
	"strings"
	"testing"
)

// patchTransport swaps http.DefaultTransport (used by the run functions'
// inline clients, which set no Transport of their own) for a fake and
// returns a restore function. Shared by the baserow and zotero tests.
func patchTransport(fake http.RoundTripper) func() {
	original := http.DefaultTransport
	http.DefaultTransport = fake
	return func() { http.DefaultTransport = original }
}

func TestDispatchWithoutCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := dispatch(nil, func(string) string { return "" }, &stdout, &stderr); code != 2 {
		t.Errorf("dispatch with no arguments = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "Commands:") {
		t.Errorf("stderr should show the top-level usage, got: %s", stderr.String())
	}
}

func TestDispatchUnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := dispatch([]string{"nope"}, func(string) string { return "" }, &stdout, &stderr)
	if code != 2 {
		t.Errorf("dispatch of an unknown command = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), `unknown command "nope"`) {
		t.Errorf("stderr should name the unknown command, got: %s", stderr.String())
	}
	if !strings.Contains(stderr.String(), "Commands:") {
		t.Errorf("stderr should show the top-level usage, got: %s", stderr.String())
	}
}

func TestDispatchHelp(t *testing.T) {
	for _, arg := range []string{"help", "-h", "-help", "--help"} {
		var stdout, stderr bytes.Buffer
		if code := dispatch([]string{arg}, func(string) string { return "" }, &stdout, &stderr); code != 0 {
			t.Errorf("dispatch(%q) = %d, want 0", arg, code)
		}
		if !strings.Contains(stdout.String(), "Commands:") {
			t.Errorf("dispatch(%q) should print the top-level usage on stdout, got: %s", arg, stdout.String())
		}
	}
}

// TestDispatchRoutesToSubcommands verifies the wiring into both export tools
// through their usage-error paths (no network, no credentials needed).
func TestDispatchRoutesToSubcommands(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := dispatch([]string{"baserow"}, func(string) string { return "" }, &stdout, &stderr); code != 2 {
		t.Errorf("dispatch(baserow) without flags = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "-table") {
		t.Errorf("dispatch(baserow) should fail with the baserow usage, got: %s", stderr.String())
	}

	stderr.Reset()
	if code := dispatch([]string{"zotero"}, func(string) string { return "" }, &stdout, &stderr); code != 2 {
		t.Errorf("dispatch(zotero) without flags = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "-group") {
		t.Errorf("dispatch(zotero) should fail with the zotero usage, got: %s", stderr.String())
	}
}
