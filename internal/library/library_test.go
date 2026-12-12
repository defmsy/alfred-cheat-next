package library

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/defmsy/alfred-cheat-next/internal/sheet"
)

// entryText builds the one-line-comment sheet text used by most tests.
func entryText(comment, command string) string {
	return "# " + comment + "\n" + command + "\n"
}

func writeFile(t *testing.T, root, rel, content string) string {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func symlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(link), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

func names(sheets []Sheet) []string {
	var got []string
	for _, s := range sheets {
		got = append(got, s.Name)
	}
	return got
}

func discover(t *testing.T, root string) []Sheet {
	t.Helper()
	sheets, err := Discover(root)
	if err != nil {
		t.Fatal(err)
	}
	return sheets
}

func TestDiscoverNamesAndEntries(t *testing.T) {
	root := t.TempDir()
	tarFile := writeFile(t, root, "tar", entryText("extract", "tar xzf a.tgz"))
	writeFile(t, root, "nmap", entryText("scan", "nmap -sV host"))

	sheets := discover(t, root)

	if got, want := names(sheets), []string{"nmap", "tar"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("names = %v, want %v (sorted)", got, want)
	}
	want := []Entry{{Entry: sheet.Entry{Comment: "extract", Command: "tar xzf a.tgz"}, File: tarFile}}
	if got := sheets[1].Entries; !reflect.DeepEqual(got, want) {
		t.Errorf("tar entries = %#v, want %#v", got, want)
	}
}

func TestDiscoverFlattensDirectories(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "net/scan/nmap", entryText("scan", "nmap host"))

	sheets := discover(t, root)

	if got, want := names(sheets), []string{"nmap"}; !reflect.DeepEqual(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
}

func TestDiscoverMergesSameNameInWalkOrder(t *testing.T) {
	root := t.TempDir()
	second := writeFile(t, root, "b/tar", entryText("second", "tar 2"))
	first := writeFile(t, root, "a/tar", entryText("first", "tar 1"))
	third := writeFile(t, root, "tar", entryText("third", "tar 3"))

	sheets := discover(t, root)

	if len(sheets) != 1 {
		t.Fatalf("got %d sheets, want 1: %v", len(sheets), names(sheets))
	}
	if got, want := sheets[0].Files, []string{first, second, third}; !reflect.DeepEqual(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
	if got, want := sheets[0].Entries, []Entry{
		{Entry: sheet.Entry{Comment: "first", Command: "tar 1"}, File: first},
		{Entry: sheet.Entry{Comment: "second", Command: "tar 2"}, File: second},
		{Entry: sheet.Entry{Comment: "third", Command: "tar 3"}, File: third},
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("entries = %#v, want %#v", got, want)
	}
}

func TestDiscoverKeepsSheetsWithoutEntries(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "empty", "")
	writeFile(t, root, "lonely", "just one line")

	sheets := discover(t, root)

	if got, want := names(sheets), []string{"empty", "lonely"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("names = %v, want %v", got, want)
	}
	for _, s := range sheets {
		if len(s.Entries) != 0 {
			t.Errorf("%s has entries %#v, want none", s.Name, s.Entries)
		}
	}
}

func TestDiscoverSkipsFilesThatAreNotSheets(t *testing.T) {
	root := t.TempDir()
	good := entryText("ok", "echo ok")
	writeFile(t, root, "good", good)
	writeFile(t, root, ".hidden", good)
	writeFile(t, root, ".hiddendir/tar", good)
	writeFile(t, root, "tar~", good)
	writeFile(t, root, "tar.swp", good)
	writeFile(t, root, "tar.bak", good)
	writeFile(t, root, "binary", "ELF\x00\x01"+good)
	writeFile(t, root, "latin1", "# caf\xe9\necho x")
	writeFile(t, root, "huge", good+strings.Repeat("x", maxSheetBytes))

	sheets := discover(t, root)

	if got, want := names(sheets), []string{"good"}; !reflect.DeepEqual(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
}

func TestDiscoverAcceptsFileAtTheSizeLimit(t *testing.T) {
	root := t.TempDir()
	content := entryText("ok", "echo ok")
	content += strings.Repeat(" ", maxSheetBytes-len(content))
	writeFile(t, root, "limit", content)

	if got, want := names(discover(t, root)), []string{"limit"}; !reflect.DeepEqual(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
}

func TestDiscoverFollowsSymbolicLinks(t *testing.T) {
	root := t.TempDir()
	elsewhere := t.TempDir()
	writeFile(t, elsewhere, "real/tar", entryText("via dir link", "tar a"))
	writeFile(t, elsewhere, "file-target", entryText("via file link", "ls b"))
	symlink(t, filepath.Join(elsewhere, "real"), filepath.Join(root, "linked-dir"))
	symlink(t, filepath.Join(elsewhere, "file-target"), filepath.Join(root, "ls"))

	sheets := discover(t, root)

	if got, want := names(sheets), []string{"ls", "tar"}; !reflect.DeepEqual(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
}

func TestDiscoverIgnoresDanglingSymbolicLink(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "good", entryText("ok", "echo ok"))
	symlink(t, filepath.Join(root, "missing"), filepath.Join(root, "broken"))

	if got, want := names(discover(t, root)), []string{"good"}; !reflect.DeepEqual(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
}

func TestDiscoverEndsOnSymbolicLinkLoop(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "sub/tar", entryText("ok", "tar"))
	symlink(t, root, filepath.Join(root, "sub", "back-to-root"))

	sheets := discover(t, root)

	if len(sheets) != 1 || len(sheets[0].Entries) != 1 {
		t.Errorf("got %#v, want one sheet with one entry", sheets)
	}
}

func TestDiscoverReadsADirectoryReachedByTwoLinksOnce(t *testing.T) {
	root := t.TempDir()
	shared := t.TempDir()
	writeFile(t, shared, "tar", entryText("once", "tar"))
	symlink(t, shared, filepath.Join(root, "a"))
	symlink(t, shared, filepath.Join(root, "b"))

	sheets := discover(t, root)

	if len(sheets) != 1 || len(sheets[0].Entries) != 1 {
		t.Errorf("got %#v, want one sheet with one entry", sheets)
	}
}

func TestDiscoverFailsOnUnusableRoot(t *testing.T) {
	file := writeFile(t, t.TempDir(), "plain-file", "x")
	tests := map[string]string{
		"missing directory": filepath.Join(t.TempDir(), "missing"),
		"a file":            file,
	}
	for name, root := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Discover(root); err == nil {
				t.Error("want an error, got nil")
			}
		})
	}
}

func TestDiscoverFailsOnUnreadableFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read any file")
	}
	root := t.TempDir()
	path := writeFile(t, root, "secret", entryText("x", "y"))
	if err := os.Chmod(path, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o600) })

	_, err := Discover(root)

	if err == nil || !strings.Contains(err.Error(), "secret") {
		t.Errorf("want an error that names the file, got %v", err)
	}
}

func TestIsText(t *testing.T) {
	tests := []struct {
		name    string
		content []byte
		want    bool
	}{
		{"ASCII", []byte("echo hi"), true},
		{"UTF-8", []byte("café 日本"), true},
		{"empty", nil, true},
		{"NUL byte", []byte("a\x00b"), false},
		{"invalid UTF-8", []byte{0xff, 0xfe}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isText(tt.content); got != tt.want {
				t.Errorf("isText(%q) = %v, want %v", bytes.ToValidUTF8(tt.content, []byte("?")), got, tt.want)
			}
		})
	}
}
