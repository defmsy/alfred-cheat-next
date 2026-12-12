// Package results turns a query and the discovered sheets into the items
// Alfred shows. It does no I/O.
//
// Matching sheet names is still a plain prefix test and searching inside
// sheets is not implemented yet.
package results

import (
	"fmt"
	"strings"

	"github.com/defmsy/alfred-cheat-next/internal/alfred"
	"github.com/defmsy/alfred-cheat-next/internal/library"
	"github.com/defmsy/alfred-cheat-next/internal/query"
)

// Build answers q from sheets, which must be sorted by name.
func Build(q query.Query, sheets []library.Sheet) alfred.Response {
	switch q.Kind {
	case query.ListSheets:
		return listSheets(sheets)
	case query.FindSheet:
		return findSheet(q.Sheet, sheets)
	case query.SearchAll:
		if q.Keyword == "" {
			return notice("Globally searching for ...?", "In global mode")
		}
	}
	// Remaining: a keyword to search for, in one sheet or in all of them.
	return notice("Search is not implemented yet", "Only listing sheets and their entries works for now.")
}

func listSheets(sheets []library.Sheet) alfred.Response {
	if len(sheets) == 0 {
		return notice("No cheat sheets found", "Add plain-text files to your cheat sheet folder.")
	}
	return sheetItems(sheets)
}

// findSheet shows the entries of the sheet called name. If there is no such
// sheet it shows the sheets whose names start with name.
func findSheet(name string, sheets []library.Sheet) alfred.Response {
	if sheet, found := sheetNamed(name, sheets); found {
		return entryItems(sheet)
	}
	matching := sheetsStartingWith(name, sheets)
	if len(matching) == 0 {
		return notice("Cheat sheet not found.", "")
	}
	return sheetItems(matching)
}

func sheetNamed(name string, sheets []library.Sheet) (library.Sheet, bool) {
	for _, sheet := range sheets {
		if sheet.Name == name {
			return sheet, true
		}
	}
	return library.Sheet{}, false
}

// sheetsStartingWith keeps the sheets whose name starts with prefix, ignoring case.
func sheetsStartingWith(prefix string, sheets []library.Sheet) []library.Sheet {
	var matching []library.Sheet
	for _, sheet := range sheets {
		if hasPrefixFold(sheet.Name, prefix) {
			matching = append(matching, sheet)
		}
	}
	return matching
}

func hasPrefixFold(s, prefix string) bool {
	return strings.HasPrefix(strings.ToLower(s), strings.ToLower(prefix))
}

func sheetItems(sheets []library.Sheet) alfred.Response {
	items := make([]alfred.Item, 0, len(sheets))
	for _, sheet := range sheets {
		items = append(items, alfred.Item{
			Title:        sheet.Name,
			Subtitle:     entryCount(len(sheet.Entries)),
			Autocomplete: sheet.Name,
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

func entryItems(sheet library.Sheet) alfred.Response {
	if len(sheet.Entries) == 0 {
		return notice("Empty cheat sheet", sheet.Name)
	}
	items := make([]alfred.Item, 0, len(sheet.Entries))
	for _, entry := range sheet.Entries {
		items = append(items, alfred.Item{
			Title:    entry.Command,
			Subtitle: entry.Comment,
			Arg:      entry.Command,
			Text: &alfred.Text{
				Copy:      entry.Command,
				LargeType: largeType(entry.Command, entry.Comment),
			},
		})
	}
	return alfred.Response{Items: items}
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
