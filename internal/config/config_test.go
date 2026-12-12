package config

import (
	"errors"
	"testing"
)

func envWith(value string) func(string) string {
	return func(name string) string {
		if name == SheetsDirVariable {
			return value
		}
		return "unrelated"
	}
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		home    string
		want    string
		wantErr error
	}{
		{"absolute path", "/data/cheats", "/Users/me", "/data/cheats", nil},
		{"surrounding white space is trimmed", "  /data/cheats \n", "/Users/me", "/data/cheats", nil},
		{"tilde and path", "~/.cheat", "/Users/me", "/Users/me/.cheat", nil},
		{"tilde alone", "~", "/Users/me", "/Users/me", nil},
		{"tilde is kept without a home directory", "~/.cheat", "", "~/.cheat", nil},
		{"tilde of another user is kept", "~bob/cheats", "/Users/me", "~bob/cheats", nil},
		{"tilde inside the path is kept", "/data/~/cheats", "/Users/me", "/data/~/cheats", nil},
		{"unset", "", "/Users/me", "", ErrSheetsDirNotSet},
		{"only white space", "  \t", "/Users/me", "", ErrSheetsDirNotSet},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Load(envWith(tt.value), tt.home)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if got.SheetsDir != tt.want {
				t.Errorf("SheetsDir = %q, want %q", got.SheetsDir, tt.want)
			}
		})
	}
}
