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

func writeSheet(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// runCheat runs the command and returns the items it answers with.
func runCheat(t *testing.T, args []string, getenv func(string) string, home string) []resultItem {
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
	return got.Items
}

func onlyItem(t *testing.T, items []resultItem) resultItem {
	t.Helper()
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1: %+v", len(items), items)
	}
	return items[0]
}

func TestRunWithoutSheetDirectory(t *testing.T) {
	item := onlyItem(t, runCheat(t, nil, envWith(""), "/Users/me"))

	if !strings.Contains(item.Title, "Choose your cheat sheet directory") {
		t.Errorf("title = %q", item.Title)
	}
	if !strings.Contains(item.Subtitle, "Configure Workflow") {
		t.Errorf("subtitle %q does not say where to configure", item.Subtitle)
	}
	if item.Arg != "" {
		t.Errorf("a setup problem must not be actionable, got arg %q", item.Arg)
	}
}

func TestRunWithMissingSheetDirectory(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")

	item := onlyItem(t, runCheat(t, nil, envWith(missing), ""))

	if !strings.Contains(item.Title, "Cannot read") {
		t.Errorf("title = %q", item.Title)
	}
	if !strings.Contains(item.Subtitle, missing) {
		t.Errorf("subtitle %q does not name the directory", item.Subtitle)
	}
}

func TestRunAnswersQueries(t *testing.T) {
	dir := t.TempDir()
	writeSheet(t, dir, "tar", "# extract\ntar xzf a.tgz\n\n# list\ntar tf a.tgz\n")
	writeSheet(t, dir, "nmap", "# scan\nnmap -sV host\n")

	tests := []struct {
		name       string
		args       []string
		wantTitles []string
	}{
		{"no query lists the sheets", nil, []string{"nmap", "tar"}},
		{"sheet name lists its entries", []string{"tar"}, []string{"tar xzf a.tgz", "tar tf a.tgz"}},
		{"sheet name start lists matching sheets", []string{"ta"}, []string{"tar"}},
		{"query split over arguments", []string{"-s"}, []string{"Globally searching for ...?"}},
		{"unknown sheet", []string{"zzz"}, []string{"Cheat sheet not found."}},
		{"search in a sheet", []string{"tar", "extract"}, []string{"tar xzf a.tgz"}},
		{"search words in separate arguments", []string{"tar", "list", "a.tgz"}, []string{"tar tf a.tgz"}},
		{"search in every sheet", []string{"-s", "scan"}, []string{"nmap -sV host"}},
		{"search without match", []string{"tar", "zzz"}, []string{"Not found"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := runCheat(t, tt.args, envWith(dir), "")

			var titles []string
			for _, item := range items {
				titles = append(titles, item.Title)
			}
			if strings.Join(titles, "|") != strings.Join(tt.wantTitles, "|") {
				t.Errorf("titles = %q, want %q", titles, tt.wantTitles)
			}
		})
	}
}

func TestRunEntryPastesItsCommand(t *testing.T) {
	dir := t.TempDir()
	writeSheet(t, dir, "tar", "# extract\ntar xzf a.tgz\n")

	item := onlyItem(t, runCheat(t, []string{"tar"}, envWith(dir), ""))

	if item.Arg != "tar xzf a.tgz" || item.Subtitle != "extract" {
		t.Errorf("item = %+v", item)
	}
}

func TestRunExpandsTildeInSheetDirectory(t *testing.T) {
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, "cheats"), 0o750); err != nil {
		t.Fatal(err)
	}
	writeSheet(t, filepath.Join(home, "cheats"), "tar", "# c\necho x\n")

	item := onlyItem(t, runCheat(t, nil, envWith("~/cheats"), home))

	if item.Title != "tar" {
		t.Errorf("title = %q, want the sheet name", item.Title)
	}
}
