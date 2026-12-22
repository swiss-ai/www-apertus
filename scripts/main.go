// Command apertus-fetch exports JSON snapshots for Hugo's data/ folder.
//
// The site's export tools are bundled as subcommands of one program that
// lives in the root Go module together with the Hugo site, so a single
// go.mod (at the repository root) covers the theme and the scripts:
//
//	go run ./scripts baserow -table 123 -view 45   # showcase snapshots
//	go run ./scripts zotero -group 6385576         # research library
//
// Each subcommand documents its own flags and environment variables via -h;
// scripts/README.md has the full manual.
package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(dispatch(os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}

// dispatch routes to one of the export tools. The exit-code convention is
// shared: 0 on success, 2 for usage errors (the message has already been
// printed) and 1 for runtime failures reported by the subcommands.
func dispatch(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, topUsage)
		return 2
	}
	switch args[0] {
	case "baserow":
		return runBaserow(args[1:], getenv, stdout, stderr)
	case "zotero":
		return runZotero(args[1:], getenv, stdout, stderr)
	case "-h", "-help", "--help", "help":
		fmt.Fprint(stdout, topUsage)
		return 0
	default:
		fmt.Fprintf(stderr, "scripts: unknown command %q\n\n", args[0])
		fmt.Fprint(stderr, topUsage)
		return 2
	}
}

const topUsage = `apertus-fetch — export API snapshots as JSON for Hugo's data/ folder.

Usage:
  go run ./scripts <command> [flags]

Commands:
  baserow   export the rows of a Baserow table view (showcase table)
  zotero    export the items of a Zotero group library (research table)

Run 'go run ./scripts <command> -h' for a command's flags and environment
variables, or see scripts/README.md for the full manual.
`

// maxResponseBytes caps how much of one API response is read into memory
// (both APIs answer with JSON documents far smaller than this).
const maxResponseBytes = 64 << 20

// truncate shortens long URLs and response bodies in error messages.
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
