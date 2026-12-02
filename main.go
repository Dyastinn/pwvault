package main

import (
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
	// holds many accounts, so the file stores a list, not one entry.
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

	// main only talks to the user. The file work lives in the vault package.
	path := filepath.Join(os.TempDir(), "pwvault-test.json")
	if err := vault.Save(path, entries); err != nil {
		log.Fatal(err)
	}
	// defer runs this line when main finishes, so the test file is always
	// cleaned up, even if a later step fails.
	defer os.Remove(path)
	fmt.Println("saved", len(entries), "entries to:", path)

	loaded, err := vault.Load(path)
	if err != nil {
		log.Fatal(err)
	}

	// range walks the list: i is the position, e is a copy of that entry.
	fmt.Println("--- loaded", len(loaded), "entries ---")
	for i, e := range loaded {
		fmt.Printf("%d) %-7s %-9s %v\n", i+1, e.Code, e.Username, e.Tags)
	}
}
