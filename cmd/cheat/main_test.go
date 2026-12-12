package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/defmsy/alfred-cheat-next/internal/config"
)

type resultItem struct {
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Arg      string `json:"arg"`
}

func envWith(dir string) func(string) string {
	return func(name string) string {
		if name == config.SheetsDirVariable {
			return dir
		}
		return ""
	}
}

func writeSheet(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("# c\necho x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// runCheat runs the command and returns the single item it must answer with.
func runCheat(t *testing.T, args []string, getenv func(string) string, home string) resultItem {
	t.Helper()
	var buf bytes.Buffer
	if err := run(args, getenv, home, &buf); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Items []resultItem `json:"items"`
	}
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, buf.String())
	}
	if len(got.Items) != 1 {
		t.Fatalf("got %d items, want 1: %s", len(got.Items), buf.String())
	}
	if got.Items[0].Arg != "" {
		t.Errorf("item must not be actionable, got arg %q", got.Items[0].Arg)
	}
	return got.Items[0]
}

func TestRunWithoutSheetDirectory(t *testing.T) {
	item := runCheat(t, nil, envWith(""), "/Users/me")

	if !strings.Contains(item.Title, "Choose your cheat sheet directory") {
		t.Errorf("title = %q", item.Title)
	}
	if !strings.Contains(item.Subtitle, "Configure Workflow") {
		t.Errorf("subtitle %q does not say where to configure", item.Subtitle)
	}
}

func TestRunWithMissingSheetDirectory(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")

	item := runCheat(t, nil, envWith(missing), "")

	if !strings.Contains(item.Title, "Cannot read") {
		t.Errorf("title = %q", item.Title)
	}
	if !strings.Contains(item.Subtitle, missing) {
		t.Errorf("subtitle %q does not name the directory", item.Subtitle)
	}
}

func TestRunCountsSheets(t *testing.T) {
	tests := []struct {
		name      string
		sheets    []string
		wantTitle string
	}{
		{"none", nil, "0 cheat sheets found"},
		{"one", []string{"tar"}, "1 cheat sheet found"},
		{"two", []string{"tar", "nmap"}, "2 cheat sheets found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, name := range tt.sheets {
				writeSheet(t, dir, name)
			}

			item := runCheat(t, nil, envWith(dir), "")

			if item.Title != tt.wantTitle {
				t.Errorf("title = %q, want %q", item.Title, tt.wantTitle)
			}
			if !strings.Contains(item.Subtitle, dir) {
				t.Errorf("subtitle %q does not name the directory", item.Subtitle)
			}
		})
	}
}

func TestRunShowsTheQuery(t *testing.T) {
	dir := t.TempDir()

	joined := runCheat(t, []string{"tar", "xz"}, envWith(dir), "")
	blank := runCheat(t, []string{"   "}, envWith(dir), "")

	if !strings.Contains(joined.Subtitle, `Query: "tar xz"`) {
		t.Errorf("subtitle = %q", joined.Subtitle)
	}
	if strings.Contains(blank.Subtitle, "Query:") {
		t.Errorf("a blank query must not be shown, subtitle = %q", blank.Subtitle)
	}
}

func TestRunExpandsTildeInSheetDirectory(t *testing.T) {
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, "cheats"), 0o750); err != nil {
		t.Fatal(err)
	}
	writeSheet(t, filepath.Join(home, "cheats"), "tar")

	item := runCheat(t, nil, envWith("~/cheats"), home)

	if item.Title != "1 cheat sheet found" {
		t.Errorf("title = %q", item.Title)
	}
}
