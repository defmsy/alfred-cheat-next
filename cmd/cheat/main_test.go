package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		wantSubtitle string
	}{
		{"no arguments", nil, "No query yet"},
		{"blank argument", []string{"   "}, "No query yet"},
		{"one query", []string{"tar xz"}, `Query: "tar xz"`},
		{"split arguments are joined", []string{"tar", "xz"}, `Query: "tar xz"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := run(tt.args, &buf); err != nil {
				t.Fatal(err)
			}
			var got struct {
				Items []struct {
					Title    string `json:"title"`
					Subtitle string `json:"subtitle"`
					Arg      string `json:"arg"`
				} `json:"items"`
			}
			if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
				t.Fatalf("output is not JSON: %v\n%s", err, buf.String())
			}
			if len(got.Items) != 1 {
				t.Fatalf("got %d items, want 1", len(got.Items))
			}
			it := got.Items[0]
			if it.Arg != "" {
				t.Errorf("item must not be actionable, got arg %q", it.Arg)
			}
			if !strings.Contains(it.Subtitle, tt.wantSubtitle) {
				t.Errorf("subtitle %q does not contain %q", it.Subtitle, tt.wantSubtitle)
			}
		})
	}
}
