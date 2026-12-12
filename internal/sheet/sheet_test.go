package sheet

import (
	"os"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []Entry
	}{
		{"empty text", "", nil},
		{"only blank lines", "\n\n   \n\t\n", nil},
		{
			"one entry",
			"# say hello\necho hello",
			[]Entry{{"say hello", "echo hello"}},
		},
		{
			"surrounding white space is trimmed",
			"\n\n  #  say hello  \n  echo hello  \n\n",
			[]Entry{{"say hello", "echo hello"}},
		},
		{
			"command without a comment marker",
			"say hello\necho hello",
			[]Entry{{"say hello", "echo hello"}},
		},
		{
			"bare marker gives an empty comment",
			"#\necho hello",
			[]Entry{{"", "echo hello"}},
		},
		{
			"several markers at the start of a line",
			"## say hello\necho hello",
			[]Entry{{"say hello", "echo hello"}},
		},
		{
			"a marker inside the comment is kept",
			"# use C# here\ndotnet new console",
			[]Entry{{"use C# here", "dotnet new console"}},
		},
		{
			"a marker inside the command is kept",
			"# say hello\necho hello # greeting",
			[]Entry{{"say hello", "echo hello # greeting"}},
		},
		{
			"comment lines are joined with a period",
			"# first\n# second\necho x",
			[]Entry{{"first. second", "echo x"}},
		},
		{
			"no second period after a sentence end",
			"# first.\n# second!\n# third?\n# fourth\necho x",
			[]Entry{{"first. second! third? fourth", "echo x"}},
		},
		{
			"empty comment lines are dropped",
			"#\n# first\n#\n# second\necho x",
			[]Entry{{"first. second", "echo x"}},
		},
		{
			"only the last line is the command",
			"# one\necho a\necho b",
			[]Entry{{"one. echo a", "echo b"}},
		},
		{
			"entries keep file order",
			"# a\necho 1\n\n# b\necho 2\n\n# c\necho 3",
			[]Entry{{"a", "echo 1"}, {"b", "echo 2"}, {"c", "echo 3"}},
		},
		{
			"many blank lines separate like one",
			"# a\necho 1\n\n\n\n# b\necho 2",
			[]Entry{{"a", "echo 1"}, {"b", "echo 2"}},
		},
		{
			"a line of spaces or tabs separates entries",
			"# a\necho 1\n  \t \n# b\necho 2",
			[]Entry{{"a", "echo 1"}, {"b", "echo 2"}},
		},
		{
			"single-line blocks are skipped",
			"lonely line\n\n# a\necho 1\n\nanother lonely line",
			[]Entry{{"a", "echo 1"}},
		},
		{
			"Windows line endings",
			"# a\r\necho 1\r\n\r\n# b\r\necho 2\r\n",
			[]Entry{{"a", "echo 1"}, {"b", "echo 2"}},
		},
		{
			"old Mac line endings",
			"# a\recho 1\r\r# b\recho 2",
			[]Entry{{"a", "echo 1"}, {"b", "echo 2"}},
		},
		{
			"UTF-8 byte order mark is ignored",
			"\uFEFF# a\necho 1",
			[]Entry{{"a", "echo 1"}},
		},
		{
			"non-ASCII text",
			"# écrire «bonjour» 日本語\necho 'été'",
			[]Entry{{"écrire «bonjour» 日本語", "echo 'été'"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Parse(tt.text); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Parse(%q)\n got  %#v\n want %#v", tt.text, got, tt.want)
			}
		})
	}
}

// The sample sheet from the legacy README, including its trailing space on the
// first line and its two lines that must be ignored.
func TestParseLegacyDemoSheet(t *testing.T) {
	text, err := os.ReadFile("testdata/demosheet")
	if err != nil {
		t.Fatal(err)
	}
	want := []Entry{
		{"This is a one line comment.", "command one goes here."},
		{
			`This is a second comment for the second command. Yes we can have multiple line comment. But remember only the last line will be considered "command".`,
			"command two goes here",
		},
		{"", "command three: in rare cases you don't have any comment, keep an empty # above."},
	}
	if got := Parse(string(text)); !reflect.DeepEqual(got, want) {
		t.Errorf("got  %#v\nwant %#v", got, want)
	}
}

// FuzzParse checks what must hold for any input: no panic, and every entry is
// well formed.
func FuzzParse(f *testing.F) {
	f.Add("")
	f.Add("# a\necho 1\n\n# b\necho 2")
	f.Add("#\r\necho\r\n\r\n\x00\n")
	f.Add("   \n\t\n#\n#\n")
	f.Fuzz(func(t *testing.T, text string) {
		for _, e := range Parse(text) {
			if e.Command == "" {
				t.Errorf("empty command in %q", text)
			}
			if e.Command != strings.TrimSpace(e.Command) {
				t.Errorf("command %q is not trimmed", e.Command)
			}
			if strings.ContainsAny(e.Command, "\r\n") || strings.ContainsAny(e.Comment, "\r\n") {
				t.Errorf("entry %#v spans several lines", e)
			}
			if utf8.ValidString(text) && (!utf8.ValidString(e.Comment) || !utf8.ValidString(e.Command)) {
				t.Errorf("valid input gave invalid UTF-8: %#v", e)
			}
		}
	})
}
