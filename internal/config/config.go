// Package config reads the user's settings.
//
// Alfred passes each field of the workflow configuration to the script as an
// environment variable. The fields are declared in workflow/info.plist.
package config

import (
	"errors"
	"path/filepath"
	"strings"
)

// SheetsDirVariable is the environment variable that holds the sheet directory.
// It must match the "variable" of the file picker in workflow/info.plist.
const SheetsDirVariable = "sheets_dir"

// ErrSheetsDirNotSet means the user has not chosen a sheet directory yet.
var ErrSheetsDirNotSet = errors.New("sheet directory is not set")

// Config holds the settings of one run.
type Config struct {
	// SheetsDir is the directory that holds the cheat sheets, with a leading
	// "~" already replaced by the home directory.
	SheetsDir string
}

// Load reads the settings through getenv, which is os.Getenv in production.
// homeDir expands a leading "~" in a path that was typed or pasted; Alfred's
// own file picker already returns a full path. An empty homeDir disables it.
func Load(getenv func(string) string, homeDir string) (Config, error) {
	dir := strings.TrimSpace(getenv(SheetsDirVariable))
	if dir == "" {
		return Config{}, ErrSheetsDirNotSet
	}
	return Config{SheetsDir: expandHome(dir, homeDir)}, nil
}

func expandHome(path, homeDir string) string {
	if homeDir == "" {
		return path
	}
	if path == "~" {
		return homeDir
	}
	if rest, found := strings.CutPrefix(path, "~/"); found {
		return filepath.Join(homeDir, rest)
	}
	return path
}
