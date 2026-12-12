// Package query interprets the text a user types after the cheat keyword.
//
// The grammar is in docs/legacy/query-grammar.md. The text is split once, at
// the first space, into a first word and the rest:
//
//	(empty)               list the sheets
//	tar                   one sheet, or the sheets that start like this
//	tar xz                search "xz" in the sheet "tar"
//	-s xz, --search xz    search "xz" in every sheet
package query

import "strings"

// Kind says what the user asked for.
type Kind int

const (
	// ListSheets is an empty query.
	ListSheets Kind = iota
	// FindSheet is one word: a sheet name or the start of one.
	FindSheet
	// SearchSheet is a sheet name followed by a keyword.
	SearchSheet
	// SearchAll is -s or --search, with or without a keyword yet.
	SearchAll
)

// Query is a parsed query. Only the fields that belong to its Kind are set.
type Query struct {
	Kind Kind
	// Sheet is the first word, for FindSheet and SearchSheet.
	Sheet string
	// Keyword is the rest of the text, for SearchSheet and SearchAll.
	Keyword string
}

// Parse interprets text. It never fails: any text is a valid query.
func Parse(text string) Query {
	text = strings.TrimSpace(text)
	if text == "" {
		return Query{Kind: ListSheets}
	}
	first, rest, _ := strings.Cut(text, " ")
	rest = strings.TrimSpace(rest)

	switch {
	case isSearchFlag(first):
		return Query{Kind: SearchAll, Keyword: rest}
	case rest == "":
		return Query{Kind: FindSheet, Sheet: first}
	default:
		return Query{Kind: SearchSheet, Sheet: first, Keyword: rest}
	}
}

func isSearchFlag(word string) bool {
	return word == "-s" || word == "--search"
}
