// Package results turns a query and the discovered sheets into the items
// Alfred shows. It does no I/O.
package results

import (
	"fmt"

	"github.com/defmsy/alfred-cheat-next/internal/alfred"
	"github.com/defmsy/alfred-cheat-next/internal/library"
	"github.com/defmsy/alfred-cheat-next/internal/match"
	"github.com/defmsy/alfred-cheat-next/internal/query"
)

// Build answers q from sheets, which must be sorted by name.
func Build(q query.Query, sheets []library.Sheet) alfred.Response {
	switch q.Kind {
	case query.FindSheet:
		return findSheet(q.Sheet, sheets)
	case query.SearchSheet:
		return searchSheet(q.Sheet, q.Keyword, sheets)
	case query.SearchAll:
		return searchAll(q.Keyword, sheets)
	default:
		return listSheets(sheets)
	}
}

func listSheets(sheets []library.Sheet) alfred.Response {
	if len(sheets) == 0 {
		return notice("No cheat sheets found", "Add plain-text files to your cheat sheet folder.")
	}
	return sheetItems(sheets)
}

// findSheet shows the entries of the sheet called name. If there is no such
// sheet it shows the sheets whose names match name.
func findSheet(name string, sheets []library.Sheet) alfred.Response {
	if found, ok := sheetNamed(name, sheets); ok {
		return entryItems(found)
	}
	matching := match.Rank(match.NewQuery(name), sheets, sheetName, true)
	if len(matching) == 0 {
		return notice("Cheat sheet not found.", "")
	}
	return sheetItems(matching)
}

// searchSheet shows the entries of the sheet called name that match keyword.
func searchSheet(name, keyword string, sheets []library.Sheet) alfred.Response {
	found, ok := sheetNamed(name, sheets)
	if !ok {
		return notice("Cheat sheet not found.", "")
	}
	entries := make([]sheetEntry, 0, len(found.Entries))
	for _, entry := range found.Entries {
		entries = append(entries, sheetEntry{sheet: found.Name, Entry: entry})
	}
	return searchResults(keyword, entries, false)
}

// searchAll shows the entries of every sheet that match keyword, each with
// the name of its sheet.
func searchAll(keyword string, sheets []library.Sheet) alfred.Response {
	if keyword == "" {
		return notice("Globally searching for ...?", "In global mode")
	}
	var entries []sheetEntry
	for _, s := range sheets {
		for _, entry := range s.Entries {
			entries = append(entries, sheetEntry{sheet: s.Name, Entry: entry})
		}
	}
	return searchResults(keyword, entries, true)
}

// sheetEntry is an entry together with the name of the sheet it comes from.
type sheetEntry struct {
	sheet string
	library.Entry
}

func searchResults(keyword string, entries []sheetEntry, showSheet bool) alfred.Response {
	ranked := match.Rank(match.NewQuery(keyword), entries, entryText, false)
	if len(ranked) == 0 {
		return notice("Not found", "No match found for search "+keyword)
	}
	items := make([]alfred.Item, 0, len(ranked))
	for _, entry := range ranked {
		item := entryItem(entry.Entry)
		if showSheet {
			item.Subtitle = withSheetName(entry.sheet, entry.Comment)
		}
		items = append(items, item)
	}
	return alfred.Response{Items: items}
}

// entryText is the text a keyword is matched against.
func entryText(entry sheetEntry) string {
	return entry.Comment + " " + entry.Command
}

// withSheetName prefixes a comment with its sheet: "tar: extract".
func withSheetName(sheetName, comment string) string {
	if comment == "" {
		return sheetName
	}
	return sheetName + ": " + comment
}

func sheetName(s library.Sheet) string {
	return s.Name
}

func sheetNamed(name string, sheets []library.Sheet) (library.Sheet, bool) {
	for _, s := range sheets {
		if s.Name == name {
			return s, true
		}
	}
	return library.Sheet{}, false
}

func sheetItems(sheets []library.Sheet) alfred.Response {
	items := make([]alfred.Item, 0, len(sheets))
	for _, s := range sheets {
		items = append(items, alfred.Item{
			Title:        s.Name,
			Subtitle:     entryCount(len(s.Entries)),
			Autocomplete: s.Name,
			Mods:         openInEditor(s.Files[0]),
		})
	}
	return alfred.Response{Items: items}
}

func entryCount(n int) string {
	if n == 1 {
		return "1 entry"
	}
	return fmt.Sprintf("%d entries", n)
}

func entryItems(s library.Sheet) alfred.Response {
	if len(s.Entries) == 0 {
		return notice("Empty cheat sheet", s.Name)
	}
	items := make([]alfred.Item, 0, len(s.Entries))
	for _, entry := range s.Entries {
		items = append(items, entryItem(entry))
	}
	return alfred.Response{Items: items}
}

// entryItem is an actionable item: Enter pastes the command, Cmd+Enter opens
// its sheet file.
func entryItem(entry library.Entry) alfred.Item {
	return alfred.Item{
		Title:    entry.Command,
		Subtitle: entry.Comment,
		Arg:      entry.Command,
		Text: &alfred.Text{
			Copy:      entry.Command,
			LargeType: largeType(entry.Command, entry.Comment),
		},
		Mods: openInEditor(entry.File),
	}
}

// openInEditor makes Cmd+Enter pass the path of file to the workflow's Open
// File action, which opens it in the application macOS associates with it.
func openInEditor(file string) map[string]alfred.Mod {
	return map[string]alfred.Mod{
		alfred.ModCmd: {Arg: file, Subtitle: "Open in editor"},
	}
}

// largeType shows the command and, below it, its comment when there is one.
func largeType(command, comment string) string {
	if comment == "" {
		return command
	}
	return command + "\n\n" + comment
}

// notice is one item that cannot be actioned: it has no Arg.
func notice(title, subtitle string) alfred.Response {
	return alfred.Response{Items: []alfred.Item{{Title: title, Subtitle: subtitle}}}
}
