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

	// Save the JSON bytes to a file.
	//
	// os.WriteFile(path, data, 0o600) takes three things: where to write,
	// what to write, and who is allowed to use the file.
	//
	// The last one is the permission, written in octal (the 0o prefix).
	// It has three digits: owner, group, everyone else.
	// Each digit is the sum of: 4 = read, 2 = write, 1 = run (execute).
	//
	// Common modes (owner, group, everyone else):
	//
	//   Mode   Letters     Who can do what
	//   0o600  rw-------   owner reads and writes, nobody else (the vault file)
	//   0o400  r--------   owner reads only
	//   0o200  -w-------   owner writes only (rare)
	//   0o640  rw-r-----   owner reads and writes, group reads
	//   0o660  rw-rw----   owner and group read and write
	//   0o644  rw-r--r--   owner reads and writes, everyone else reads (normal files)
	//   0o444  r--r--r--   everyone reads, nobody writes (read-only file)
	//   0o666  rw-rw-rw-   everyone reads and writes (never use for secrets)
	//   0o700  rwx------   owner reads, writes and runs (the vault directory)
	//   0o750  rwxr-x---   owner all, group reads and runs
	//   0o755  rwxr-xr-x   owner all, everyone else reads and runs (programs, normal folders)
	//   0o777  rwxrwxrwx   everyone can do everything (never use)
	//
	// So 0o600 reads as: owner 6 (4+2 = read+write), group 0, others 0.
	//
	// Docs: https://pkg.go.dev/os#WriteFile
	//       https://pkg.go.dev/os#FileMode
	//       https://go.dev/ref/spec#Integer_literals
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
