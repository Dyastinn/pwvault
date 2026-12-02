package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Dyastinn/pwvault/internal/vault"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run does the work and returns an error instead of exiting, so deferred
// cleanup always runs. Only main decides the exit code.
func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: pwvault init | reset")
	}

	switch args[0] {
	case "init":
		return cmdInit()
	case "reset":
		return cmdReset()
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

// vaultPath returns where the vault file lives: ~/.pwvault/vault.age.
func vaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home folder: %w", err)
	}
	return filepath.Join(home, ".pwvault", "vault.age"), nil
}

// cmdInit creates a new, empty vault. It refuses if one already exists.
func cmdInit() error {
	path, err := vaultPath()
	if err != nil {
		return err
	}

	_, err = os.Stat(path)
	if err == nil {
		return fmt.Errorf("a vault already exists at %s", path)
	}
	// exclude file not found error.
	if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("check vault: %w", err)
	}

	password, err := promptPassword("New master password: ")
	if err != nil {
		return err
	}
	if password == "" {
		return errors.New("password cannot be empty")
	}
	again, err := promptPassword("Repeat master password: ")
	if err != nil {
		return err
	}
	if password != again {
		return errors.New("passwords do not match")
	}

	if err := vault.Save(path, password, []vault.Entry{}); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "vault created at", path)
	return nil
}

// resetPhrase is what the user must type, exactly, to confirm a reset.
const resetPhrase = "I CONFIRM TO DELETE THE VAULT"

// cmdReset deletes the vault and all its backups after the user types resetPhrase.
func cmdReset() error {
	path, err := vaultPath()
	if err != nil {
		return err
	}
	backups := filepath.Join(filepath.Dir(path), "backups")

	_, err = os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(os.Stderr, "no vault found, nothing to reset")
		return nil
	}
	if err != nil {
		return fmt.Errorf("check vault: %w", err)
	}

	fmt.Fprintln(os.Stderr, "This permanently deletes the vault and ALL its backups:")
	fmt.Fprintln(os.Stderr, "  vault:   ", path)
	fmt.Fprintln(os.Stderr, "  backups: ", backups)
	answer, err := promptLine(bufio.NewReader(os.Stdin), "Type "+resetPhrase+" to confirm: ")
	if err != nil {
		return err
	}
	if answer != resetPhrase {
		return errors.New("reset cancelled")
	}

	if err := os.Remove(path); err != nil {
		return fmt.Errorf("delete vault: %w", err)
	}

	if err := os.RemoveAll(backups); err != nil {
		return fmt.Errorf("delete backups: %w", err)
	}
	fmt.Fprintln(os.Stderr, "vault reset; run pwvault init to create a new one")
	return nil
}
