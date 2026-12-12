// Command cheat is the Alfred Script Filter entry point.
//
// Alfred runs it as `./cheat "$1"` and reads Script Filter JSON from stdout.
// For now it only proves the wiring: it answers every query with one
// non-actionable item.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/defmsy/alfred-cheat-next/internal/alfred"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "cheat:", err)
		os.Exit(1)
	}
}

// run builds the response for the query held in args and writes it to w.
func run(args []string, w io.Writer) error {
	query := strings.TrimSpace(strings.Join(args, " "))

	item := alfred.Item{Title: "alfred-cheat-next is installed"}
	if query == "" {
		item.Subtitle = "No query yet. Sheet search is not implemented."
	} else {
		item.Subtitle = fmt.Sprintf("Query: %q. Sheet search is not implemented.", query)
	}
	return alfred.Encode(w, alfred.Response{Items: []alfred.Item{item}})
}
