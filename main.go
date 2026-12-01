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
	e := vault.Entry{
		ID:        "fake-id-1",
		Code:      "GMAIL1",
		Username:  "jane",
		Password:  "not-a-real-password",
		Notes:     "Main email",
		Tags:      []string{"personal", "email"},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Entry -> JSON bytes
	data, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	// JSON bytes -> a new Entry
	var back vault.Entry
	if err := json.Unmarshal(data, &back); err != nil {
		log.Fatal(err)
	}

	// Save the JSON bytes to a file.
	//
	// The last argument is the file permission, written in octal (the 0o prefix).
	// Three digits: owner, group, everyone else. Each digit adds up:
	//   4 = read, 2 = write, 1 = run (execute)
	//
	//   0o600  rw-------  owner reads and writes; nobody else (used for the vault)
	//   0o644  rw-r--r--  owner reads and writes; everyone else reads
	//   0o400  r--------  owner reads only
	//   0o700  rwx------  owner reads, writes and runs (used for the directory)
	//   0o755  rwxr-xr-x  owner all; everyone else reads and runs
	//   0o666  rw-rw-rw-  everyone reads and writes (never use for secrets)
	//
	// Docs:
	//   os.WriteFile  https://pkg.go.dev/os#WriteFile
	//   os.FileMode   https://pkg.go.dev/os#FileMode
	//   0o literals   https://go.dev/ref/spec#Integer_literals
	path := filepath.Join(os.TempDir(), "pwvault-test.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		log.Fatal(err)
	}
	fmt.Println("--- file ---")
	fmt.Println("saved to:", path)

	// Read the file back and turn it into an Entry again.
	raw, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	var loaded vault.Entry
	if err := json.Unmarshal(raw, &loaded); err != nil {
		log.Fatal(err)
	}
	fmt.Println("--- loaded from file ---")
	fmt.Println("Code:", loaded.Code)
	fmt.Println("Username:", loaded.Username)
	fmt.Println("Tags:", loaded.Tags)
}
