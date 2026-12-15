package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Defaults, used when config.json is missing or leaves a key out.
const (
	defaultClearSeconds = 30  // clear_seconds
	defaultLoginSeconds = 180 // login_seconds
	defaultMaxBackups   = 10  // max_backups
)

// configFile is the settings file's name, in the same folder as the vault.
const configFile = "config.json"

// config holds the settings from ~/.pwvault/config.json; a key the file leaves out keeps its default.
type config struct {
	ClearSeconds int `json:"clear_seconds"` // how long the password stays on the clipboard
	LoginSeconds int `json:"login_seconds"` // how long -l waits for Enter before it clears the username
	MaxBackups   int `json:"max_backups"`   // how many vault backups are kept
}

// defaultConfig is used when config.json is missing.
func defaultConfig() config {
	return config{ClearSeconds: defaultClearSeconds, LoginSeconds: defaultLoginSeconds, MaxBackups: defaultMaxBackups}
}

// configPath is config.json in the same folder as the vault.
func configPath(vaultPath string) string {
	return filepath.Join(filepath.Dir(vaultPath), configFile)
}

// loadConfig reads the config file at path; a missing file gives the defaults.
func loadConfig(path string) (config, error) {
	c := defaultConfig()
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return config{}, fmt.Errorf("read config: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields() // a typo like "clear_second" is an error, not silently ignored
	if err := dec.Decode(&c); err != nil {
		return config{}, fmt.Errorf("%s: %w", path, err)
	}
	for _, s := range []struct {
		key   string
		value int
	}{{"clear_seconds", c.ClearSeconds}, {"login_seconds", c.LoginSeconds}, {"max_backups", c.MaxBackups}} {
		if s.value <= 0 {
			return config{}, fmt.Errorf("%s: %s must be above 0, got %d", path, s.key, s.value)
		}
	}
	return c, nil
}

// clearAfter is how long the password stays on the clipboard.
func (c config) clearAfter() time.Duration {
	return time.Duration(c.ClearSeconds) * time.Second
}

// loginWait is how long -l waits for Enter before it clears the username.
func (c config) loginWait() time.Duration {
	return time.Duration(c.LoginSeconds) * time.Second
}
