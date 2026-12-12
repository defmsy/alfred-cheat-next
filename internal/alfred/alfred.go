// Package alfred models the JSON that an Alfred Script Filter reads.
//
// Format reference: https://www.alfredapp.com/help/workflows/inputs/script-filter/json/
package alfred

import (
	"encoding/json"
	"io"
)

// Item is one result row. An item without Arg cannot be actioned.
type Item struct {
	Title        string `json:"title"`
	Subtitle     string `json:"subtitle,omitempty"`
	Arg          string `json:"arg,omitempty"`
	Autocomplete string `json:"autocomplete,omitempty"`
}

// Response is the top-level Script Filter object.
type Response struct {
	Items []Item `json:"items"`
}

// Encode writes r as JSON. A nil Items slice is written as [] because Alfred
// expects the key to be present.
func Encode(w io.Writer, r Response) error {
	if r.Items == nil {
		r.Items = []Item{}
	}
	return json.NewEncoder(w).Encode(r)
}
