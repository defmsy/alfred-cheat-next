package results

import (
	"reflect"
	"strings"
	"testing"

	"github.com/defmsy/alfred-cheat-next/internal/alfred"
	"github.com/defmsy/alfred-cheat-next/internal/library"
	"github.com/defmsy/alfred-cheat-next/internal/query"
	"github.com/defmsy/alfred-cheat-next/internal/sheet"
)

func testSheets() []library.Sheet {
	return []library.Sheet{
		{Name: "empty"},
		{Name: "nmap", Entries: []sheet.Entry{{Comment: "scan", Command: "nmap -sV host"}}},
		{Name: "tar", Entries: []sheet.Entry{
			{Comment: "extract", Command: "tar xzf a.tgz"},
			{Comment: "", Command: "tar tf a.tgz"},
		}},
		{Name: "Tarball", Entries: []sheet.Entry{{Comment: "c", Command: "x"}, {Comment: "d", Command: "y"}}},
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
		{Title: "empty", Subtitle: "0 entries", Autocomplete: "empty"},
		{Title: "nmap", Subtitle: "1 entry", Autocomplete: "nmap"},
		{Title: "tar", Subtitle: "2 entries", Autocomplete: "tar"},
		{Title: "Tarball", Subtitle: "2 entries", Autocomplete: "Tarball"},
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
		},
		{
			Title: "tar tf a.tgz", Arg: "tar tf a.tgz",
			Text: &alfred.Text{Copy: "tar tf a.tgz", LargeType: "tar tf a.tgz"},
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

func TestFindSheetByNameStart(t *testing.T) {
	tests := []struct {
		name string
		word string
		want []string
	}{
		{"prefix", "nm", []string{"nmap"}},
		{"ignores case", "TAR", []string{"tar", "Tarball"}},
		{"non-ASCII prefix", "é", []string{"Éclair"}},
	}
	sheets := append(testSheets(), library.Sheet{Name: "Éclair"})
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

func TestSearchesAreNotImplementedYet(t *testing.T) {
	queries := []query.Query{
		{Kind: query.SearchSheet, Sheet: "tar", Keyword: "xz"},
		{Kind: query.SearchAll, Keyword: "xz"},
	}
	for _, q := range queries {
		got := Build(q, testSheets())

		if len(got.Items) != 1 || !strings.Contains(got.Items[0].Title, "not implemented") || got.Items[0].Arg != "" {
			t.Errorf("Build(%+v) = %+v, want one inert not-implemented notice", q, got.Items)
		}
	}
}
