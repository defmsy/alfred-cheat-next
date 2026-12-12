package query

import "testing"

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		text string
		want Query
	}{
		{"empty", "", Query{Kind: ListSheets}},
		{"only white space", "  \t ", Query{Kind: ListSheets}},
		{"one word", "tar", Query{Kind: FindSheet, Sheet: "tar"}},
		{"one word with surrounding spaces", "  tar  ", Query{Kind: FindSheet, Sheet: "tar"}},
		{"sheet and keyword", "tar xz", Query{Kind: SearchSheet, Sheet: "tar", Keyword: "xz"}},
		{"extra spaces around the keyword", "tar    xz  ", Query{Kind: SearchSheet, Sheet: "tar", Keyword: "xz"}},
		{"keyword with several words", "tar extract gz file", Query{Kind: SearchSheet, Sheet: "tar", Keyword: "extract gz file"}},
		{"short flag alone", "-s", Query{Kind: SearchAll}},
		{"long flag alone", "--search", Query{Kind: SearchAll}},
		{"short flag with keyword", "-s xz", Query{Kind: SearchAll, Keyword: "xz"}},
		{"long flag with keyword words", "--search extract gz", Query{Kind: SearchAll, Keyword: "extract gz"}},
		{"flag followed by spaces only", "-s   ", Query{Kind: SearchAll}},
		{"flag as keyword is just a word", "tar -s", Query{Kind: SearchSheet, Sheet: "tar", Keyword: "-s"}},
		{"similar word is a sheet name", "-search", Query{Kind: FindSheet, Sheet: "-search"}},
		{"non-ASCII", "café crème", Query{Kind: SearchSheet, Sheet: "café", Keyword: "crème"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Parse(tt.text); got != tt.want {
				t.Errorf("Parse(%q) = %+v, want %+v", tt.text, got, tt.want)
			}
		})
	}
}
