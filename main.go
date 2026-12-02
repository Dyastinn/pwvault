package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Dyastinn/pwvault/internal/vault"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run does the work and returns an error instead of exiting, so deferred
// cleanup always runs. Only main decides the exit code.
func run() error {
	now := time.Now()
	entries := []vault.Entry{
		{
			ID: "fake-id-1", Code: "GMAIL1", Username: "jane",
			Password: "not-a-real-password", Notes: "Main email",
			Tags: []string{"personal", "email"}, CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "fake-id-2", Code: "GMAIL2", Username: "jane",
			Password: "not-a-real-password", Notes: "Spare email",
			Tags: []string{"personal", "email"}, CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "fake-id-3", Code: "FB1", Username: "jane.doe",
			Password: "not-a-real-password", Notes: "Facebook",
			Tags: []string{"personal", "social"}, CreatedAt: now, UpdatedAt: now,
		},
	}

	// Fake password for this demo only. The real prompt comes in step 2.5.
	password := "demo-only-password"

	path := filepath.Join(os.TempDir(), "pwvault-test.json")
	if err := vault.Save(path, password, entries); err != nil {
		return err
	}
	// defer os.Remove(path) // remove the test file when run returns
	fmt.Println("saved", len(entries), "entries to:", path)

	loaded, err := vault.Load(path, password)
	if err != nil {
		return err
	}

	fmt.Println("--- loaded", len(loaded), "entries ---")
	for i, e := range loaded {
		fmt.Printf("%d) %-7s %-9s %v\n", i+1, e.Code, e.Username, e.Tags)
	}
	return nil
}
