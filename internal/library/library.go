// Package library finds the cheat sheets in a directory and parses them.
//
// The rules (which files count, how same-name files combine) are in
// docs/design/sheet-discovery.md.
package library

import (
	"sort"

	"github.com/defmsy/alfred-cheat-next/internal/sheet"
)

// Entry is a sheet entry together with the file it was read from.
type Entry struct {
	sheet.Entry
	File string
}

// Sheet is one named cheat sheet. Its name is the file name, so every file
// with that name, in any sub-directory, contributes to the same sheet.
type Sheet struct {
	Name string
	// Files are the paths of the files that make up the sheet, in walk order.
	Files []string
	// Entries are the entries of all Files, in the order of Files.
	Entries []Entry
}

// Discover returns the sheets under root, sorted by name. Sheets without any
// entry are included. It fails if root cannot be read or if a file that looks
// like a sheet cannot be read.
func Discover(root string) ([]Sheet, error) {
	paths, err := findSheetFiles(root)
	if err != nil {
		return nil, err
	}
	var files []sheetFile
	for _, path := range paths {
		file, ok, err := readSheetFile(path)
		if err != nil {
			return nil, err
		}
		if ok {
			files = append(files, file)
		}
	}
	return groupByName(files), nil
}

// sheetFile is the content of one file that was accepted as a sheet.
type sheetFile struct {
	path string
	text string
}

// groupByName merges the files that share a base name into one sheet each.
// The files must be in walk order.
func groupByName(files []sheetFile) []Sheet {
	byName := make(map[string]*Sheet)
	for _, file := range files {
		name := baseName(file.path)
		s, found := byName[name]
		if !found {
			s = &Sheet{Name: name}
			byName[name] = s
		}
		s.Files = append(s.Files, file.path)
		for _, entry := range sheet.Parse(file.text) {
			s.Entries = append(s.Entries, Entry{Entry: entry, File: file.path})
		}
	}

	sheets := make([]Sheet, 0, len(byName))
	for _, s := range byName {
		sheets = append(sheets, *s)
	}
	sort.Slice(sheets, func(i, j int) bool { return sheets[i].Name < sheets[j].Name })
	return sheets
}
