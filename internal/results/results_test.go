package results

import (
	"reflect"
	"testing"

	"github.com/defmsy/alfred-cheat-next/internal/alfred"
	"github.com/defmsy/alfred-cheat-next/internal/library"
	"github.com/defmsy/alfred-cheat-next/internal/query"
	"github.com/defmsy/alfred-cheat-next/internal/sheet"
)

// inFile gives every entry the same source file.
func inFile(file string, entries ...sheet.Entry) []library.Entry {
	var result []library.Entry
	for _, entry := range entries {
		result = append(result, library.Entry{Entry: entry, File: file})
	}
	return result
}

// openMod is the Cmd modifier every item carries to open file.
func openMod(file string) map[string]alfred.Mod {
	return map[string]alfred.Mod{alfred.ModCmd: {Arg: file, Subtitle: "Open in editor"}}
}

func testSheets() []library.Sheet {
	return []library.Sheet{
		{Name: "empty", Files: []string{"/s/empty"}},
		{Name: "nmap", Files: []string{"/s/nmap"}, Entries: inFile("/s/nmap", sheet.Entry{Comment: "scan", Command: "nmap -sV host"})},
		{Name: "tar", Files: []string{"/s/tar", "/s/more/tar"}, Entries: append(
			inFile("/s/tar", sheet.Entry{Comment: "extract", Command: "tar xzf a.tgz"}),
			inFile("/s/more/tar", sheet.Entry{Comment: "", Command: "tar tf a.tgz"})...,
		)},
		{Name: "Tarball", Files: []string{"/s/Tarball"}, Entries: inFile("/s/Tarball", sheet.Entry{Comment: "c", Command: "x"}, sheet.Entry{Comment: "d", Command: "y"})},
	}
}

func titles(r alfred.Response) []string {
	var got []string
	for _, item := range r.Items {
		got = append(got, item.Title)
	}
	return got
}

func TestListSheets(t *testing.T) {
	got := Build(query.Query{Kind: query.ListSheets}, testSheets())

	want := []alfred.Item{
		{Title: "empty", Subtitle: "0 entries", Autocomplete: "empty", Mods: openMod("/s/empty")},
		{Title: "nmap", Subtitle: "1 entry", Autocomplete: "nmap", Mods: openMod("/s/nmap")},
		// A sheet made of several files opens the first one.
		{Title: "tar", Subtitle: "2 entries", Autocomplete: "tar", Mods: openMod("/s/tar")},
		{Title: "Tarball", Subtitle: "2 entries", Autocomplete: "Tarball", Mods: openMod("/s/Tarball")},
	}
	if !reflect.DeepEqual(got.Items, want) {
		t.Errorf("got  %+v\nwant %+v", got.Items, want)
	}
}

func TestListSheetsWhenThereAreNone(t *testing.T) {
	got := Build(query.Query{Kind: query.ListSheets}, nil)

	if want := []string{"No cheat sheets found"}; !reflect.DeepEqual(titles(got), want) {
		t.Errorf("titles = %q, want %q", titles(got), want)
	}
	if got.Items[0].Arg != "" {
		t.Error("a notice must not be actionable")
	}
}

func TestFindSheetByExactName(t *testing.T) {
	got := Build(query.Query{Kind: query.FindSheet, Sheet: "tar"}, testSheets())

	want := []alfred.Item{
		{
			Title: "tar xzf a.tgz", Subtitle: "extract", Arg: "tar xzf a.tgz",
			Text: &alfred.Text{Copy: "tar xzf a.tgz", LargeType: "tar xzf a.tgz\n\nextract"},
			Mods: openMod("/s/tar"),
		},
		{
			// Each entry opens the file it came from, not the first file of the sheet.
			Title: "tar tf a.tgz", Arg: "tar tf a.tgz",
			Text: &alfred.Text{Copy: "tar tf a.tgz", LargeType: "tar tf a.tgz"},
			Mods: openMod("/s/more/tar"),
		},
	}
	if !reflect.DeepEqual(got.Items, want) {
		t.Errorf("got  %+v\nwant %+v", got.Items, want)
	}
}

func TestFindSheetByExactNameWithoutEntries(t *testing.T) {
	got := Build(query.Query{Kind: query.FindSheet, Sheet: "empty"}, testSheets())

	if want := []string{"Empty cheat sheet"}; !reflect.DeepEqual(titles(got), want) {
		t.Errorf("titles = %q, want %q", titles(got), want)
	}
	if got.Items[0].Arg != "" {
		t.Error("a notice must not be actionable")
	}
}

func TestFindSheetByName(t *testing.T) {
	sheets := append(testSheets(), library.Sheet{Name: "\u00c9clair", Files: []string{"/s/eclair"}})
	tests := []struct {
		name string
		word string
		want []string
	}{
		{"prefix", "nm", []string{"nmap"}},
		{"ignores case, shorter name first", "TAR", []string{"tar", "Tarball"}},
		{"scattered letters match a name", "nmp", []string{"nmap"}},
		{"ignores accents", "ecl", []string{"\u00c9clair"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Build(query.Query{Kind: query.FindSheet, Sheet: tt.word}, sheets)

			if !reflect.DeepEqual(titles(got), tt.want) {
				t.Errorf("titles = %q, want %q", titles(got), tt.want)
			}
		})
	}
}

func TestFindUnknownSheet(t *testing.T) {
	got := Build(query.Query{Kind: query.FindSheet, Sheet: "zzz"}, testSheets())

	if want := []string{"Cheat sheet not found."}; !reflect.DeepEqual(titles(got), want) {
		t.Errorf("titles = %q, want %q", titles(got), want)
	}
}

func TestGlobalSearchWithoutKeywordShowsAHint(t *testing.T) {
	got := Build(query.Query{Kind: query.SearchAll}, testSheets())

	if want := []string{"Globally searching for ...?"}; !reflect.DeepEqual(titles(got), want) {
		t.Errorf("titles = %q, want %q", titles(got), want)
	}
}

func TestSearchInOneSheet(t *testing.T) {
	got := Build(query.Query{Kind: query.SearchSheet, Sheet: "tar", Keyword: "extract"}, testSheets())

	want := []alfred.Item{{
		Title: "tar xzf a.tgz", Subtitle: "extract", Arg: "tar xzf a.tgz",
		Text: &alfred.Text{Copy: "tar xzf a.tgz", LargeType: "tar xzf a.tgz\n\nextract"},
		Mods: openMod("/s/tar"),
	}}
	if !reflect.DeepEqual(got.Items, want) {
		t.Errorf("got  %+v\nwant %+v", got.Items, want)
	}
}

func TestSearchInOneSheetMatchesTheCommandToo(t *testing.T) {
	got := Build(query.Query{Kind: query.SearchSheet, Sheet: "tar", Keyword: "tgz"}, testSheets())

	// Both match "tgz" as a whole word; the shorter text ranks first.
	if want := []string{"tar tf a.tgz", "tar xzf a.tgz"}; !reflect.DeepEqual(titles(got), want) {
		t.Errorf("titles = %q, want %q", titles(got), want)
	}
}

func TestSearchInOneSheetWithoutMatch(t *testing.T) {
	got := Build(query.Query{Kind: query.SearchSheet, Sheet: "tar", Keyword: "zzz"}, testSheets())

	want := []alfred.Item{{Title: "Not found", Subtitle: "No match found for search zzz"}}
	if !reflect.DeepEqual(got.Items, want) {
		t.Errorf("got %+v, want %+v", got.Items, want)
	}
}

func TestSearchInUnknownSheet(t *testing.T) {
	got := Build(query.Query{Kind: query.SearchSheet, Sheet: "ta", Keyword: "x"}, testSheets())

	if want := []string{"Cheat sheet not found."}; !reflect.DeepEqual(titles(got), want) {
		t.Errorf("titles = %q, want %q", titles(got), want)
	}
}

func TestSearchInOneSheetNeedsEveryWord(t *testing.T) {
	got := Build(query.Query{Kind: query.SearchSheet, Sheet: "tar", Keyword: "extract tf"}, testSheets())

	if want := []string{"Not found"}; !reflect.DeepEqual(titles(got), want) {
		t.Errorf("titles = %q, want %q", titles(got), want)
	}
}

func TestSearchAllNamesTheSheetOfEachResult(t *testing.T) {
	sheets := []library.Sheet{
		{Name: "a", Files: []string{"/s/a"}, Entries: inFile("/s/a", sheet.Entry{Comment: "scan hosts", Command: "nmap host"})},
		{Name: "b", Files: []string{"/s/b"}, Entries: inFile("/s/b", sheet.Entry{Comment: "", Command: "scan-tool"})},
	}

	got := Build(query.Query{Kind: query.SearchAll, Keyword: "scan"}, sheets)

	subtitles := []string{got.Items[0].Subtitle, got.Items[1].Subtitle}
	if want := []string{"a: scan hosts", "b"}; !reflect.DeepEqual(subtitles, want) {
		t.Errorf("subtitles = %q, want %q", subtitles, want)
	}
	if got.Items[0].Arg != "nmap host" {
		t.Errorf("arg = %q, want the command", got.Items[0].Arg)
	}
	if !reflect.DeepEqual(got.Items[0].Mods, openMod("/s/a")) {
		t.Errorf("mods = %+v, want to open the file of the entry's own sheet", got.Items[0].Mods)
	}
}

func TestSearchAllRanksAcrossSheets(t *testing.T) {
	sheets := []library.Sheet{
		{Name: "a", Files: []string{"/s/a"}, Entries: inFile("/s/a", sheet.Entry{Comment: "has scan inside: xscanx", Command: "one"})},
		{Name: "b", Files: []string{"/s/b"}, Entries: inFile("/s/b", sheet.Entry{Comment: "scan", Command: "two"})},
	}

	got := Build(query.Query{Kind: query.SearchAll, Keyword: "scan"}, sheets)

	if want := []string{"two", "one"}; !reflect.DeepEqual(titles(got), want) {
		t.Errorf("titles = %q, want %q (best match first)", titles(got), want)
	}
}

func TestSearchAllWithoutMatch(t *testing.T) {
	got := Build(query.Query{Kind: query.SearchAll, Keyword: "zzz"}, testSheets())

	if want := []string{"Not found"}; !reflect.DeepEqual(titles(got), want) {
		t.Errorf("titles = %q, want %q", titles(got), want)
	}
}

func TestSearchAllIgnoresAccents(t *testing.T) {
	sheets := []library.Sheet{{Name: "fr", Files: []string{"/s/fr"}, Entries: inFile("/s/fr", sheet.Entry{Comment: "\u00e9crire un fichier", Command: "tee f"})}}

	got := Build(query.Query{Kind: query.SearchAll, Keyword: "ecrire"}, sheets)

	if want := []string{"tee f"}; !reflect.DeepEqual(titles(got), want) {
		t.Errorf("titles = %q, want %q", titles(got), want)
	}
}
