package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/Dyastinn/pwvault/internal/vault"
)

func main() {
	now := time.Now()

	// A []vault.Entry is a slice: an ordered list that can grow. The vault
	// holds many accounts, so the file now stores a list, not one entry.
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

	// List -> JSON bytes. The JSON is now an array: [ {...}, {...}, {...} ].
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	// Save the JSON bytes to a file. 0o600 means owner can read and write,
	// nobody else can (the same mode the real vault will use).
	path := filepath.Join(os.TempDir(), "pwvault-test.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		log.Fatal(err)
	}
	fmt.Println("saved", len(entries), "entries to:", path)

	// Read the file back into a new list.
	raw, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	var loaded []vault.Entry
	if err := json.Unmarshal(raw, &loaded); err != nil {
		log.Fatal(err)
	}

	// range walks the list: i is the position, e is a copy of that entry.
	fmt.Println("--- loaded", len(loaded), "entries ---")
	for i, e := range loaded {
		fmt.Printf("%d) %-7s %-9s %v\n", i+1, e.Code, e.Username, e.Tags)
	}
}
