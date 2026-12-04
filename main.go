package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/Dyastinn/pwvault/internal/vault"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run returns errors instead of exiting; only main picks the exit code.
func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: pwvault init | add | ls | rm <code> | reset | <code>")
	}

	switch args[0] {
	case "init":
		return cmdInit()
	case "add":
		return cmdAdd()
	case "ls":
		return cmdLs(args[1:])
	case "rm":
		return cmdRm(args[1:])
	case "reset":
		return cmdReset()
	default:
		return cmdGet(args[0])
	}
}

// findOne returns the single entry that code points to. Several matches are
// listed and treated as an error, so the user types the full code.
func findOne(v *vault.Vault, code string) (vault.Entry, error) {
	matches := v.Find(code)
	if len(matches) == 0 {
		return vault.Entry{}, fmt.Errorf("no entry matches %q", code)
	}
	if len(matches) > 1 {
		fmt.Fprintf(os.Stderr, "several entries match %q:\n", code)
		for _, e := range matches {
			fmt.Fprintln(os.Stderr, " ", e.Code)
		}
		return vault.Entry{}, errors.New("type the full code")
	}
	return matches[0], nil
}

// cmdRm asks before deleting an entry. For now it deletes nothing.
func cmdRm(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: pwvault rm <code>")
	}
	s, err := openVault()
	if err != nil {
		return err
	}
	e, err := findOne(&s.vault, args[0])
	if err != nil {
		return err
	}

	yes, err := promptYesNo(bufio.NewReader(os.Stdin), fmt.Sprintf("delete %s? [y/N]: ", e.Code))
	if err != nil {
		return err
	}
	if !yes {
		fmt.Fprintln(os.Stderr, "cancelled")
		return nil
	}
	fmt.Fprintf(os.Stderr, "would delete %s\n", e.Code)
	return nil
}

// clearAfter is how long the password stays on the clipboard.
const clearAfter = 30 * time.Second

// cmdGet handles "pwvault <code>": it copies the password, waits, then clears the clipboard.
func cmdGet(code string) error {
	s, err := openVault()
	if err != nil {
		return err
	}
	e, err := findOne(&s.vault, code)
	if err != nil {
		return err
	}

	clip, err := newClipboard()
	if err != nil {
		return err
	}

	// Without this, Ctrl+C or a closed terminal kills the program during the wait
	// and the password stays on the clipboard. With it, those signals cancel ctx
	// instead, so the wait ends early and the clipboard is still cleared.
	// It is set up before Copy so there is no gap. kill -9 still cannot be caught.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()

	if err := clip.Copy(e.Password); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "copied password of %s (user: %s), clearing in %s\n", e.Code, e.Username, clearAfter)
	if err := waitAndClear(ctx, clip, clearAfter); err != nil {
		return err
	}
	if ctx.Err() != nil {
		fmt.Fprintln(os.Stderr, "interrupted, clipboard cleared")
		return nil
	}
	fmt.Fprintln(os.Stderr, "clipboard cleared")
	return nil
}

// vaultPath returns where the vault file lives: ~/.pwvault/vault.age.
func vaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home folder: %w", err)
	}
	return filepath.Join(home, ".pwvault", "vault.age"), nil
}

// fileExists reports whether path exists. Any error other than "not found" is returned.
func fileExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check %s: %w", path, err)
	}
	return true, nil
}

// session is an unlocked vault: what a command needs to read it and save it back.
type session struct {
	path   string
	master string
	vault  vault.Vault
}

// openVault asks for the master password and loads the vault.
// It checks the file exists first, so a missing vault fails before any prompt.
func openVault() (*session, error) {
	path, err := vaultPath()
	if err != nil {
		return nil, err
	}
	found, err := fileExists(path)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("%w: run `pwvault init` first", vault.ErrNoVault)
	}
	master, err := promptPassword("Master password: ")
	if err != nil {
		return nil, err
	}
	v, err := vault.Load(path, master)
	if err != nil {
		return nil, err
	}
	return &session{path: path, master: master, vault: v}, nil
}

// save writes the vault back, encrypted with the same master password.
func (s *session) save() error {
	return vault.Save(s.path, s.master, s.vault)
}

// cmdInit creates a new, empty vault. It refuses if one already exists.
func cmdInit() error {
	path, err := vaultPath()
	if err != nil {
		return err
	}
	found, err := fileExists(path)
	if err != nil {
		return err
	}
	if found {
		return fmt.Errorf("a vault already exists at %s", path)
	}

	password, err := promptNewPassword()
	if err != nil {
		return err
	}
	if err := vault.Save(path, password, vault.Vault{}); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "vault created at", path)
	return nil
}

// cmdAdd asks for a new entry's fields and saves it to the vault.
func cmdAdd() error {
	s, err := openVault()
	if err != nil {
		return err
	}

	in := bufio.NewReader(os.Stdin)
	e, err := promptEntry(in)
	if err != nil {
		return err
	}

	// A duplicate code asks for the code again and keeps every other answer.
	for {
		err := s.vault.Add(e)
		if err == nil {
			break
		}
		if !errors.Is(err, vault.ErrDuplicateCode) {
			return err
		}
		fmt.Fprintf(os.Stderr, "code %s already exists, pick another\n", e.Code)
		if e.Code, err = promptCode(in); err != nil {
			return err
		}
	}

	if err := s.save(); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "added %s [%s]\n", e.Code, strings.Join(e.Tags, ", "))
	return nil
}

// lsFilter is what the flags after "ls" ask for.
type lsFilter struct {
	code string   // -c: the code must contain this text, ignoring case
	tags []string // -t: the entry must have all of these tags
}

// parseLsArgs reads -c "text" and -t "tags". A flag left out asks for nothing.
func parseLsArgs(args []string) (lsFilter, error) {
	fs := flag.NewFlagSet("ls", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // main prints the error
	code := fs.String("c", "", "part of the code to look for")
	tags := fs.String("t", "", "tags the entry must have")
	if err := fs.Parse(args); err != nil {
		return lsFilter{}, err
	}
	if fs.NArg() > 0 {
		return lsFilter{}, fmt.Errorf("unexpected argument %q (put the text after -c or -t in quotes)", fs.Arg(0))
	}

	parsed, err := vault.ParseTags(*tags)
	if err != nil {
		return lsFilter{}, err
	}
	return lsFilter{code: strings.TrimSpace(*code), tags: parsed}, nil
}

// cmdLs prints every entry that matches the filter as a table. It never prints passwords.
func cmdLs(args []string) error {
	filter, err := parseLsArgs(args)
	if err != nil {
		return err
	}
	s, err := openVault()
	if err != nil {
		return err
	}

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', tabwriter.Debug) // Debug draws "|" between columns
	fmt.Fprintln(tw, "CODE\tUSERNAME\tNOTES\tTAGS\tUPDATED")
	now := time.Now()
	for _, e := range applyFilter(s.vault, filter) {
		days := max(0, int(now.Sub(e.UpdatedAt).Hours()/24)) // a future time counts as 0
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%dd ago\n",
			e.Code, e.Username, e.Notes, strings.Join(e.Tags, ", "), days)
	}
	return tw.Flush()
}

// applyFilter keeps the entries that match both -c and -t. A part left empty keeps everything.
func applyFilter(v vault.Vault, f lsFilter) []vault.Entry {
	byCode := vault.Vault{Entries: v.FilterCode(f.code)}
	return byCode.FilterTags(f.tags)
}

// resetPhrase is what the user must type, exactly, to confirm a reset.
const resetPhrase = "I CONFIRM TO DELETE THE VAULT"

// cmdReset deletes the vault and all its backups after the user types resetPhrase.
func cmdReset() error {
	path, err := vaultPath()
	if err != nil {
		return err
	}
	found, err := fileExists(path)
	if err != nil {
		return err
	}
	if !found {
		fmt.Fprintln(os.Stderr, "no vault found, nothing to reset")
		return nil
	}

	fmt.Fprintln(os.Stderr, "This permanently deletes the vault and ALL its backups:")
	fmt.Fprintln(os.Stderr, "  vault:   ", path)
	fmt.Fprintln(os.Stderr, "  backups: ", vault.BackupDir(path))
	answer, err := promptLine(bufio.NewReader(os.Stdin), fmt.Sprintf("Type %q to confirm: ", resetPhrase))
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
