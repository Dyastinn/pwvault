package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name string
		file string // "" means no file
		want config
	}{
		{"no file", "", config{ClearSeconds: 30, LoginSeconds: 180, MaxBackups: 10}},
		{"empty object keeps the defaults", `{}`, config{ClearSeconds: 30, LoginSeconds: 180, MaxBackups: 10}},
		{"one value, the rest default", `{"clear_seconds": 5}`, config{ClearSeconds: 5, LoginSeconds: 180, MaxBackups: 10}},
		{"all values", `{"clear_seconds": 5, "login_seconds": 60, "max_backups": 3}`, config{ClearSeconds: 5, LoginSeconds: 60, MaxBackups: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if tt.file != "" {
				if err := os.WriteFile(path, []byte(tt.file), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			got, err := loadConfig(path)
			if err != nil {
				t.Fatalf("loadConfig() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("loadConfig() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLoadConfigErrors(t *testing.T) {
	tests := []struct {
		name string
		file string
	}{
		{"not JSON", `clear_seconds = 5`},
		{"zero clear_seconds", `{"clear_seconds": 0}`},
		{"negative clear_seconds", `{"clear_seconds": -5}`},
		{"zero login_seconds", `{"login_seconds": 0}`},
		{"zero max_backups", `{"max_backups": 0}`},
		{"text instead of a number", `{"clear_seconds": "5"}`},
		{"unknown key", `{"clear_second": 5}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(tt.file), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := loadConfig(path); err == nil {
				t.Errorf("loadConfig(%s) error = nil, want an error", tt.file)
			}
		})
	}
}
