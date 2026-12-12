package match

import (
	"reflect"
	"testing"
	"unicode/utf8"
)

func TestScoreRules(t *testing.T) {
	const text = "tar xzf a.tgz extract archive"
	tests := []struct {
		name      string
		query     string
		scattered bool
		want      int
		wantOK    bool
	}{
		{"prefix of the text", "tar", false, scorePrefix, true},
		{"two words add their scores", "tar xzf", false, scorePrefix + scoreWholeWord, true},
		{"whole word", "archive", false, scoreWholeWord, true},
		{"word prefix", "extr", false, scoreWordPrefix, true},
		{"initials", "txa", false, scoreInitials, true},
		{"substring", "zf", false, scoreSubstring, true},
		{"scattered needs permission", "tze", false, 0, false},
		{"scattered when allowed", "tar", true, scorePrefix, true},
		{"scattered only as last resort", "tze", true, scoreScattered, true},
		{"no match", "zzz", true, 0, false},
		{"case is ignored", "ARCHIVE", false, scoreWholeWord, true},
		{"empty query matches everything", "", false, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := NewQuery(tt.query).Score(text, tt.scattered)
			if ok != tt.wantOK || got != tt.want {
				t.Errorf("Score(%q) = (%d, %v), want (%d, %v)", tt.query, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestScoreNeedsEveryWord(t *testing.T) {
	const text = "extract an archive"

	if _, ok := NewQuery("extract archive").Score(text, false); !ok {
		t.Error("both words are in the text, want a match")
	}
	if _, ok := NewQuery("extract missing").Score(text, false); ok {
		t.Error("a missing word must reject the text")
	}
}

func TestScoreWordsAddUp(t *testing.T) {
	got, ok := NewQuery("extract archive").Score("extract an archive", false)

	if want := scorePrefix + scoreWholeWord; !ok || got != want {
		t.Errorf("score = %d, want %d", got, want)
	}
}

func TestScoreIgnoresAccentsAndCase(t *testing.T) {
	tests := []struct {
		query string
		text  string
	}{
		{"ecrire", "\u00e9crire un fichier"},
		{"\u00e9crire", "ecrire un fichier"},
		{"ECOLE", "\u00c9cole"},
		{"cafe", "caf\u00e9"},
		{"ecole", "e\u0301cole"}, // decomposed form: e + combining acute
	}
	for _, tt := range tests {
		t.Run(tt.query+" in "+tt.text, func(t *testing.T) {
			if _, ok := NewQuery(tt.query).Score(tt.text, false); !ok {
				t.Errorf("%q should match %q", tt.query, tt.text)
			}
		})
	}
}

func TestScoreNonASCII(t *testing.T) {
	if _, ok := NewQuery("\u65e5\u672c").Score("\u65e5\u672c\u8a9e", false); !ok {
		t.Error("non-Latin text should match itself")
	}
}

func TestRankOrder(t *testing.T) {
	items := []string{
		"has tar inside: ztarz", // substring
		"a tar b",               // whole word
		"tarball",               // prefix, longer
		"tar",                   // prefix, shorter
		"nothing",               // no match
		"star tar",              // whole word, longer
		"tar2",                  // prefix
	}

	got := Rank(NewQuery("tar"), items, func(s string) string { return s }, false)

	want := []string{"tar", "tar2", "tarball", "a tar b", "star tar", "has tar inside: ztarz"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("order\n got  %q\n want %q", got, want)
	}
}

func TestRankKeepsOriginalOrderForEqualMatches(t *testing.T) {
	items := []string{"ab one", "ab two", "ab ten"}

	got := Rank(NewQuery("ab"), items, func(s string) string { return s }, false)

	if !reflect.DeepEqual(got, items) {
		t.Errorf("got %q, want the original order %q", got, items)
	}
}

func TestRankScatteredOnlyWhenAllowed(t *testing.T) {
	items := []string{"tar", "nmap"}
	text := func(s string) string { return s }

	without := Rank(NewQuery("tr"), items, text, false)
	with := Rank(NewQuery("tr"), items, text, true)

	if len(without) != 0 {
		t.Errorf("without scattered got %q, want none", without)
	}
	if !reflect.DeepEqual(with, []string{"tar"}) {
		t.Errorf("with scattered got %q, want [tar]", with)
	}
}

func TestRankEmptyQueryReturnsACopyOfAllItems(t *testing.T) {
	items := []string{"b", "a"}

	got := Rank(NewQuery("   "), items, func(s string) string { return s }, false)
	got[0] = "changed"

	if items[0] != "b" {
		t.Error("the result must not share memory with the input")
	}
	if len(got) != 2 {
		t.Errorf("got %d items, want 2", len(got))
	}
}

func TestRankTypedItems(t *testing.T) {
	type entry struct{ comment, command string }
	entries := []entry{
		{"list files", "ls -la"},
		{"extract archive", "tar xzf a.tgz"},
	}

	got := Rank(NewQuery("extract"), entries, func(e entry) string { return e.comment + " " + e.command }, false)

	if len(got) != 1 || got[0].command != "tar xzf a.tgz" {
		t.Errorf("got %+v", got)
	}
}

// FuzzScore checks, for any query and text, that scoring does not panic and
// that a text always matches itself when taken as the query.
func FuzzScore(f *testing.F) {
	f.Add("tar", "tar xzf a.tgz")
	f.Add("\u00e9", "E\u0301cole")
	f.Add("", "")
	f.Add("a b  c", "\x00\xff")
	f.Fuzz(func(t *testing.T, query, text string) {
		q := NewQuery(query)
		score, ok := q.Score(text, true)
		if ok && score < 0 {
			t.Errorf("negative score %d", score)
		}
		if utf8.ValidString(text) && !NewQuery(text).IsEmpty() {
			if _, ok := NewQuery(text).Score(text, false); !ok {
				t.Errorf("%q does not match itself", text)
			}
		}
		Rank(q, []string{text, query}, func(s string) string { return s }, true)
	})
}
