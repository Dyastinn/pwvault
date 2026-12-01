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

	// Save the JSON bytes to a file. Mode 0600: only you can read or write it.
	path := filepath.Join(os.TempDir(), "pwvault-test.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		log.Fatal(err)
	}
	fmt.Println("--- file ---")
	fmt.Println("saved to:", path)
}
