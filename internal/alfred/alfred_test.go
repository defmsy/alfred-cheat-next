package alfred

import (
	"bytes"
	"testing"
)

func TestEncode(t *testing.T) {
	tests := []struct {
		name string
		in   Response
		want string
	}{
		{"nil items become an empty array", Response{}, `{"items":[]}`},
		{
			"title only",
			Response{Items: []Item{{Title: "hello"}}},
			`{"items":[{"title":"hello"}]}`,
		},
		{
			"all fields",
			Response{Items: []Item{{Title: "t", Subtitle: "s", Arg: "a", Autocomplete: "c"}}},
			`{"items":[{"title":"t","subtitle":"s","arg":"a","autocomplete":"c"}]}`,
		},
		{
			"text fields",
			Response{Items: []Item{{Title: "t", Text: &Text{Copy: "c", LargeType: "l"}}}},
			`{"items":[{"title":"t","text":{"copy":"c","largetype":"l"}}]}`,
		},
		{
			"modifier",
			Response{Items: []Item{{Title: "t", Mods: map[string]Mod{ModCmd: {Arg: "/p", Subtitle: "open"}}}}},
			`{"items":[{"title":"t","mods":{"cmd":{"arg":"/p","subtitle":"open"}}}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := Encode(&buf, tt.in); err != nil {
				t.Fatal(err)
			}
			if got := buf.String(); got != tt.want+"\n" {
				t.Errorf("got %q, want %q", got, tt.want+"\n")
			}
		})
	}
}
