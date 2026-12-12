package library

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// maxSheetBytes is the largest file that is still considered a cheat sheet.
// It keeps a stray video or disk image in the directory from being read.
const maxSheetBytes = 1 << 20

// backupSuffixes mark editor backup and swap files.
var backupSuffixes = []string{"~", ".swp", ".bak"}

func baseName(path string) string {
	return filepath.Base(path)
}

func isHidden(name string) bool {
	return strings.HasPrefix(name, ".")
}

func isBackup(name string) bool {
	for _, suffix := range backupSuffixes {
		if strings.HasSuffix(name, suffix) {
			return true
		}
	}
	return false
}

// findSheetFiles lists the candidate files under root in walk order:
// depth first, entries sorted by name in each directory.
func findSheetFiles(root string) ([]string, error) {
	w := walker{walkedDirs: make(map[string]bool)}
	if err := w.walkDir(root); err != nil {
		return nil, fmt.Errorf("walk sheet directory: %w", err)
	}
	return w.files, nil
}

// walker collects regular files, following symbolic links.
type walker struct {
	// walkedDirs holds the real path of every directory already walked. It
	// stops symbolic link loops and keeps one directory reachable by two links
	// from being read twice.
	walkedDirs map[string]bool
	files      []string
}

func (w *walker) walkDir(dir string) error {
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}
	if w.walkedDirs[realDir] {
		return nil
	}
	w.walkedDirs[realDir] = true

	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if isHidden(entry.Name()) {
			continue
		}
		if err := w.visit(filepath.Join(dir, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

// visit walks a directory or records a candidate file. A symbolic link is
// treated as what it points to; a link that points to nothing is ignored.
func (w *walker) visit(path string) error {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	switch {
	case info.IsDir():
		return w.walkDir(path)
	case info.Mode().IsRegular() && !isBackup(info.Name()):
		w.files = append(w.files, path)
	}
	return nil
}

// readSheetFile reads a candidate file. It reports false, without an error, for
// a file that is too large or is not UTF-8 text: such a file is not a sheet.
func readSheetFile(path string) (sheetFile, bool, error) {
	f, err := os.Open(path) //nolint:gosec // G304: the path comes from walking the directory the user configured.
	if err != nil {
		return sheetFile{}, false, err
	}
	defer func() { _ = f.Close() }() // The file is only read, so a close error loses nothing.

	content, err := io.ReadAll(io.LimitReader(f, maxSheetBytes+1))
	if err != nil {
		return sheetFile{}, false, fmt.Errorf("read %s: %w", path, err)
	}
	if len(content) > maxSheetBytes || !isText(content) {
		return sheetFile{}, false, nil
	}
	return sheetFile{path: path, text: string(content)}, true, nil
}

// isText reports whether content is valid UTF-8 without NUL bytes.
func isText(content []byte) bool {
	return utf8.Valid(content) && bytes.IndexByte(content, 0) < 0
}
