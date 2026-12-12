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
	Text         *Text  `json:"text,omitempty"`
	// Mods changes the item while a modifier key is held, keyed by the key name.
	Mods map[string]Mod `json:"mods,omitempty"`
}

// ModCmd is the key of the Cmd modifier in Item.Mods.
const ModCmd = "cmd"

// Mod is how an item looks and what it passes on while a modifier is held.
type Mod struct {
	Arg      string `json:"arg,omitempty"`
	Subtitle string `json:"subtitle,omitempty"`
}

// Text sets what Alfred copies (Cmd+C) and shows in Large Type (Cmd+L) for an
// item. Alfred uses Arg when a field is empty.
type Text struct {
	Copy      string `json:"copy,omitempty"`
	LargeType string `json:"largetype,omitempty"`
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
