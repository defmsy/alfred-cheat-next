package changelog

import "testing"

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		subject string
		want    parsed
	}{
		{"type and description", "feat: add parser", parsed{commitType: "feat", description: "add parser"}},
		{"with scope", "fix(parser): handle CRLF", parsed{commitType: "fix", scope: "parser", description: "handle CRLF"}},
		{"breaking", "feat!: drop the cf keyword", parsed{commitType: "feat", breaking: true, description: "drop the cf keyword"}},
		{"breaking with scope", "refactor(config)!: rename variable", parsed{commitType: "refactor", scope: "config", breaking: true, description: "rename variable"}},
		{"description with a colon", "docs: note: it works", parsed{commitType: "docs", description: "note: it works"}},
		{"not conventional", "Merge branch main", parsed{description: "Merge branch main"}},
		{"no space after the colon", "feat:add", parsed{description: "feat:add"}},
		{"empty description", "feat: ", parsed{description: "feat: "}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parse(tt.subject); got != tt.want {
				t.Errorf("parse(%q) = %+v, want %+v", tt.subject, got, tt.want)
			}
		})
	}
}

func TestRender(t *testing.T) {
	tests := []struct {
		name    string
		commits []Commit
		want    string
	}{
		{"no commits", nil, "No changes since the previous release.\n"},
		{
			"groups in a fixed order, entries in commit order",
			[]Commit{
				{"a1", "docs: explain install"},
				{"b2", "feat: add search"},
				{"c3", "fix: stop crash"},
				{"d4", "feat: add paste"},
				{"e5", "chore: tidy"},
				{"f6", "ci: add release workflow"},
			},
			"### Features\n\n- add search (b2)\n- add paste (d4)\n\n" +
				"### Fixes\n\n- stop crash (c3)\n\n" +
				"### Documentation\n\n- explain install (a1)\n\n" +
				"### CI and release\n\n- add release workflow (f6)\n\n" +
				"### Maintenance\n\n- tidy (e5)\n",
		},
		{
			"scope is shown in bold",
			[]Commit{{"a1", "fix(parser): handle CRLF"}},
			"### Fixes\n\n- **parser:** handle CRLF (a1)\n",
		},
		{
			"breaking changes come first and stay under their type",
			[]Commit{{"a1", "feat: add search"}, {"b2", "feat!: drop the cf keyword"}},
			"### Breaking changes\n\n- drop the cf keyword (b2)\n\n" +
				"### Features\n\n- add search (a1)\n- drop the cf keyword (b2)\n",
		},
		{
			"unknown types and plain subjects keep their wording",
			[]Commit{{"a1", "style: reformat"}, {"b2", "Update the thing"}},
			"### Other changes\n\n- style: reformat (a1)\n- Update the thing (b2)\n",
		},
		{
			"no hash",
			[]Commit{{"", "feat: add search"}},
			"### Features\n\n- add search\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Render(tt.commits); got != tt.want {
				t.Errorf("Render()\n got  %q\n want %q", got, tt.want)
			}
		})
	}
}
