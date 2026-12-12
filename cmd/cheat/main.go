// Command cheat is the Alfred Script Filter entry point.
//
// Alfred runs it as `./cheat "$1"` and reads Script Filter JSON from stdout.
// It reads the sheet directory from the workflow configuration, finds the
// sheets there and answers the query.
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
	"github.com/defmsy/alfred-cheat-next/internal/query"
	"github.com/defmsy/alfred-cheat-next/internal/results"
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
	text := strings.Join(args, " ")
	return alfred.Encode(w, respond(text, getenv, homeDir))
}

func respond(text string, getenv func(string) string, homeDir string) alfred.Response {
	cfg, err := config.Load(getenv, homeDir)
	if err != nil {
		return setupProblem(err)
	}
	sheets, err := library.Discover(cfg.SheetsDir)
	if err != nil {
		return setupProblem(err)
	}
	return results.Build(query.Parse(text), sheets)
}

// setupProblem tells the user what is wrong with the sheet directory setting.
func setupProblem(err error) alfred.Response {
	item := alfred.Item{
		Title:    "Cannot read the cheat sheet directory",
		Subtitle: err.Error(),
	}
	if errors.Is(err, config.ErrSheetsDirNotSet) {
		item = alfred.Item{
			Title:    "Choose your cheat sheet directory",
			Subtitle: "Open this workflow in Alfred Preferences and click Configure Workflow\u2026",
		}
	}
	return alfred.Response{Items: []alfred.Item{item}}
}
