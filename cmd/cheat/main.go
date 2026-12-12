// Command cheat is the Alfred Script Filter entry point.
//
// Alfred runs it as `./cheat "$1"` and reads Script Filter JSON from stdout.
// It reads the sheet directory from the workflow configuration and, for now,
// only reports how many sheets it found. Searching is not implemented yet.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/defmsy/alfred-cheat-next/internal/alfred"
	"github.com/defmsy/alfred-cheat-next/internal/config"
	"github.com/defmsy/alfred-cheat-next/internal/library"
)

func main() {
	homeDir, _ := os.UserHomeDir() // Without a home directory only "~" expansion is lost.
	if err := run(os.Args[1:], os.Getenv, homeDir, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "cheat:", err)
		os.Exit(1)
	}
}

// run answers the query held in args and writes the response to w. Problems
// with the user's setup become result items, not errors: only a failure to
// write the response is returned.
func run(args []string, getenv func(string) string, homeDir string, w io.Writer) error {
	query := strings.TrimSpace(strings.Join(args, " "))
	return alfred.Encode(w, respond(query, getenv, homeDir))
}

func respond(query string, getenv func(string) string, homeDir string) alfred.Response {
	cfg, err := config.Load(getenv, homeDir)
	if err != nil {
		return single(setupItem(err))
	}
	sheets, err := library.Discover(cfg.SheetsDir)
	if err != nil {
		return single(setupItem(err))
	}
	return single(statusItem(query, cfg.SheetsDir, len(sheets)))
}

func single(item alfred.Item) alfred.Response {
	return alfred.Response{Items: []alfred.Item{item}}
}

// setupItem tells the user what is wrong with the sheet directory setting.
func setupItem(err error) alfred.Item {
	if errors.Is(err, config.ErrSheetsDirNotSet) {
		return alfred.Item{
			Title:    "Choose your cheat sheet directory",
			Subtitle: "Open this workflow in Alfred Preferences and click Configure Workflow\u2026",
		}
	}
	return alfred.Item{
		Title:    "Cannot read the cheat sheet directory",
		Subtitle: err.Error(),
	}
}

// statusItem is the placeholder shown until searching exists.
func statusItem(query, dir string, sheetCount int) alfred.Item {
	noun := "cheat sheets"
	if sheetCount == 1 {
		noun = "cheat sheet"
	}
	subtitle := dir + ". Search is not implemented."
	if query != "" {
		subtitle = fmt.Sprintf("Query: %q. %s", query, subtitle)
	}
	return alfred.Item{
		Title:    fmt.Sprintf("%d %s found", sheetCount, noun),
		Subtitle: subtitle,
	}
}
