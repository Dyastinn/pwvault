package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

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
		return errors.New("usage: pwvault init | add | reset")
	}

	switch args[0] {
	case "init":
		return cmdInit()
	case "add":
		return cmdAdd()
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

	if err := vault.Save(path, password, vault.Vault{}); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "vault created at", path)
	return nil
}

// cmdAdd asks for a new entry's fields and saves it to the vault.
func cmdAdd() error {
	path, err := vaultPath()
	if err != nil {
		return err
	}
	master, err := promptPassword("Master password: ")
	if err != nil {
		return err
	}
	v, err := vault.Load(path, master)
	if err != nil {
		return err
	}

	in := bufio.NewReader(os.Stdin)
	var e vault.Entry
	if e.Code, err = promptCode(in); err != nil {
		return err
	}
	if e.Username, err = promptLine(in, "Username: "); err != nil {
		return err
	}
	if e.Password, err = promptPassword("Password: "); err != nil {
		return err
	}
	if e.Password == "" {
		return errors.New("password cannot be empty")
	}
	if e.Notes, err = promptLine(in, "Notes: "); err != nil {
		return err
	}
	if e.Tags, err = promptTags(in); err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "vault has %d entries\n", len(v.Entries))
	fmt.Fprintln(os.Stderr, "Code:    ", e.Code)
	fmt.Fprintln(os.Stderr, "Username:", e.Username)
	fmt.Fprintln(os.Stderr, "Notes:   ", e.Notes)
	fmt.Fprintf(os.Stderr, "Tags:     [%s]\n", strings.Join(e.Tags, ", "))
	fmt.Fprintln(os.Stderr, "not saved yet")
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
	fmt.Fprintln(os.Stderr, "  backups: ", vault.BackupDir(path))
	answer, err := promptLine(bufio.NewReader(os.Stdin), "Type "+resetPhrase+" to confirm: ")
	if err != nil {
		return err
	}
	if answer != resetPhrase {
		return errors.New("reset cancelled")
	}

	if err := vault.Delete(path); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "vault reset; run pwvault init to create a new one")
	return nil
}
