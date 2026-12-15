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
	"slices"
	"strconv"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/Dyastinn/pwvault/internal/clipboard"
	"github.com/Dyastinn/pwvault/internal/detach"
	"github.com/Dyastinn/pwvault/internal/install"
	"github.com/Dyastinn/pwvault/internal/vault"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// usage is the help text, printed to stdout so `pwvault help | less` works.
const usage = `usage: pwvault <command>

  pwvault <code> [-l]             password will be copied to the clipboard for 30 seconds
                                  (change it with clear_seconds in ~/.pwvault/config.json; see README)
                                  -l (--login): copy the username first, Enter copies the password
  pwvault init                    create a new vault
  pwvault add                     add an entry
  pwvault ls [-c text] [-t tags]  list entries  (passwords not included)
  pwvault rm <code>               delete an entry
  pwvault edit <code> [-p password] [-n notes] [-t tags]
                                  change the password, notes or tags
  pwvault passwd                  change the master password
  pwvault reset                   delete all the data including backups
  pwvault install                 copy pwvault to its folder and put it on the PATH
  pwvault uninstall               take pwvault off the PATH; the vault stays
  pwvault help                    shows help (also -h, --help)
`

// run returns errors instead of exiting; only main picks the exit code.
func run(args []string) error {
	if len(args) == 0 {
		return errors.New("missing command: run `pwvault help`")
	}

	switch args[0] {
	case "help", "-h", "--help":
		fmt.Print(usage)
		return nil
	case "init":
		return cmdInit()
	case "add":
		return cmdAdd()
	case "ls":
		return cmdLs(args[1:])
	case "rm":
		return cmdRm(args[1:])
	case "edit":
		return cmdEdit(args[1:])
	case "passwd":
		return cmdPasswd(args[1:])
	case "reset":
		return cmdReset()
	case "install":
		return cmdInstall(args[1:])
	case "uninstall":
		return cmdUninstall(args[1:])
	case "__clear": // hidden: the background clearer, not in usage
		return cmdClear(args[1:])
	default:
		return cmdGet(args)
	}
}

// cmdRm asks, then deletes one entry and saves the vault.
func cmdRm(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: pwvault rm <code>")
	}
	s, err := openVault()
	if err != nil {
		return err
	}
	e, err := s.vault.FindOne(args[0])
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
	if err := s.vault.Remove(e.Code); err != nil {
		return err
	}
	if err := vault.Save(s.path, s.master, s.vault, s.cfg.MaxBackups); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "deleted %s\n", e.Code)
	return nil
}

// editRequest is what `pwvault edit` was asked to change; a nil Notes or Tags means the flag was not given.
type editRequest struct {
	Code     string
	Password bool
	Notes    *string
	Tags     *string
}

// parseInterspersed parses args with fs and returns the non-flag words, so flags may come before or after them.
func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var words []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		if fs.NArg() == 0 {
			return words, nil
		}
		words = append(words, fs.Arg(0))
		args = fs.Args()[1:]
	}
}

// parseEdit reads the code and flags of `pwvault edit`, in any order.
func parseEdit(args []string) (editRequest, error) {
	fs := flag.NewFlagSet("edit", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // main prints the error
	password := fs.Bool("p", false, "ask for a new password")
	notes := fs.String("n", "", "new notes")
	tags := fs.String("t", "", "new tags")

	words, err := parseInterspersed(fs, args)
	if err != nil {
		return editRequest{}, err
	}
	if len(words) != 1 {
		return editRequest{}, errors.New(`usage: pwvault edit <code> [-p] [-n "notes"] [-t "tags"]`)
	}

	req := editRequest{Code: words[0], Password: *password}
	// Visit calls the function only for flags that were given.
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "n":
			req.Notes = notes
		case "t":
			req.Tags = tags
		}
	})
	return req, nil
}

// cmdEdit changes one entry from the flags, or asks for each field when there are none.
func cmdEdit(args []string) error {
	req, err := parseEdit(args)
	if err != nil {
		return err
	}
	// Check tags before the master password prompt.
	var tags []string
	if req.Tags != nil {
		if tags, err = vault.ParseTags(*req.Tags); err != nil {
			return err
		}
	}

	s, err := openVault()
	if err != nil {
		return err
	}
	before, err := s.vault.FindOne(req.Code) // partial codes work, as in get and rm
	if err != nil {
		return err
	}

	after := before
	if req.Password || req.Notes != nil || req.Tags != nil { // flags given, else ask for each field
		var password string
		if req.Password {
			if password, err = promptEntryPassword(fmt.Sprintf("New password for %s: ", before.Code)); err != nil {
				return err
			}
			if password == "" {
				return errors.New("password cannot be empty")
			}
		}
		req.apply(&after, tags, password)
	} else if after, err = promptEdit(bufio.NewReader(os.Stdin), before); err != nil {
		return err
	}

	changed := changedFields(before, after)
	if len(changed) == 0 {
		fmt.Fprintln(os.Stderr, "nothing changed")
		return nil
	}
	if err := s.vault.Update(before.Code, func(e *vault.Entry) { *e = after }); err != nil {
		return err
	}
	if err := vault.Save(s.path, s.master, s.vault, s.cfg.MaxBackups); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "updated %s: %s\n", after.Code, strings.Join(changed, ", "))
	return nil
}

// apply sets the requested fields on e.
func (r editRequest) apply(e *vault.Entry, tags []string, password string) {
	if r.Notes != nil {
		e.Notes = *r.Notes
	}
	if r.Tags != nil {
		e.Tags = tags
	}
	if r.Password {
		e.Password = password
	}
}

// changedFields returns the names of the fields that differ between before and after.
func changedFields(before, after vault.Entry) []string {
	var changed []string
	if before.Code != after.Code {
		changed = append(changed, "code")
	}
	if before.Username != after.Username {
		changed = append(changed, "username")
	}
	if before.Password != after.Password {
		changed = append(changed, "password")
	}
	if before.Notes != after.Notes {
		changed = append(changed, "notes")
	}
	if !slices.Equal(before.Tags, after.Tags) {
		changed = append(changed, "tags")
	}
	return changed
}

// cmdGet handles "pwvault <code> [-l]": it copies the password and leaves the clear to a background clearer.
func cmdGet(args []string) error {
	fs := flag.NewFlagSet("get", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // main prints the error
	login := fs.Bool("l", false, "copy the username first")
	fs.BoolVar(login, "login", false, "same as -l")
	words, err := parseInterspersed(fs, args) // fails on a bad flag before the password prompt
	if err != nil {
		return fmt.Errorf("%w: run `pwvault help`", err)
	}
	if len(words) != 1 {
		return errors.New("usage: pwvault <code> [-l]")
	}

	s, err := openVault()
	if err != nil {
		return err
	}
	e, err := s.vault.FindOne(words[0])
	if err != nil {
		return err
	}
	if *login && e.Username == "" {
		return fmt.Errorf("%s has no username", e.Code)
	}

	clip, err := clipboard.New()
	if err != nil {
		return err
	}
	clearAfter, loginWait := s.cfg.clearAfter(), s.cfg.loginWait()

	// Ctrl+C or a closed terminal cancels ctx, so a wait here (Enter for -l, or the fallback clear) ends early and still clears.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()

	if *login {
		if err := clip.Copy(e.Username); err != nil {
			return err
		}
		fmt.Fprintln(os.Stderr, "username copied, press Enter for the password")
		waitCtx, cancel := context.WithTimeout(ctx, loginWait)
		err := waitForEnter(waitCtx, os.Stdin)
		cancel()
		if err != nil {
			cleared, clearErr := clipboard.ClearIfUnchanged(clip, e.Username)
			if clearErr != nil {
				return clearErr
			}
			result := "clipboard cleared"
			if !cleared {
				result = "clipboard had changed, left it alone"
			}
			switch {
			case ctx.Err() != nil:
				fmt.Fprintf(os.Stderr, "interrupted, %s\n", result)
				return nil
			case errors.Is(err, context.DeadlineExceeded):
				return fmt.Errorf("no Enter within %s, %s", loginWait, result)
			}
			return fmt.Errorf("%w, %s", err, result)
		}
	}

	if err := clip.Copy(e.Password); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "copied password of %s (user: %s), clearing in %s\n", e.Code, e.Username, clearAfter)
	exe, err := os.Executable()
	if err == nil {
		err = detach.Start(e.Password, exe, "__clear", strconv.Itoa(int(clearAfter.Seconds())))
	}
	if err == nil {
		return nil
	}
	fmt.Fprintf(os.Stderr, "could not clear in the background (%v), waiting here instead\n", err)
	cleared, err := clipboard.WaitAndClear(ctx, clip, clearAfter, e.Password)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		fmt.Fprint(os.Stderr, "interrupted, ")
	}
	if cleared {
		fmt.Fprintln(os.Stderr, "clipboard still held the password, cleared")
	} else {
		fmt.Fprintln(os.Stderr, "clipboard had changed, left it alone")
	}
	return nil
}

// cmdClear is the background clearer: it reads the password from stdin, waits, then clears the clipboard if it still holds it.
func cmdClear(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: pwvault __clear <seconds>")
	}
	seconds, err := strconv.Atoi(args[0])
	if err != nil || seconds <= 0 {
		return fmt.Errorf("__clear: %q is not a whole number of seconds above 0", args[0])
	}
	password, err := io.ReadAll(os.Stdin)
	if err != nil {
		return fmt.Errorf("__clear: read password: %w", err)
	}
	if len(password) == 0 {
		return errors.New("__clear: no password on stdin")
	}
	clip, err := clipboard.New()
	if err != nil {
		return err
	}
	_, err = clipboard.WaitAndClear(context.Background(), clip, time.Duration(seconds)*time.Second, string(password))
	return err
}

// waitForEnter returns nil once r gives a line, or ctx.Err() if ctx ends first.
func waitForEnter(ctx context.Context, r io.Reader) error {
	done := make(chan error, 1) // room for one, so the goroutine can always finish
	go func() {
		_, err := bufio.NewReader(r).ReadString('\n')
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("read Enter: %w", err)
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// session is an unlocked vault: what a command needs to read it and save it back.
type session struct {
	path   string
	master string
	vault  vault.Vault
	cfg    config
}

// openVault loads config.json, checks the vault exists, then asks for the master password and loads it.
func openVault() (*session, error) {
	path, err := vault.DefaultPath()
	if err != nil {
		return nil, err
	}
	cfg, err := loadConfig(configPath(path)) // before the prompt, so a bad file fails fast
	if err != nil {
		return nil, err
	}
	found, err := vault.Exists(path)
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
	return &session{path: path, master: master, vault: v, cfg: cfg}, nil
}

// cmdInit creates a new, empty vault unless one already exists.
func cmdInit() error {
	path, err := vault.DefaultPath()
	if err != nil {
		return err
	}
	cfg, err := loadConfig(configPath(path))
	if err != nil {
		return err
	}
	found, err := vault.Exists(path)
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
	if err := vault.Save(path, password, vault.Vault{}, cfg.MaxBackups); err != nil {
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

	if err := vault.Save(s.path, s.master, s.vault, s.cfg.MaxBackups); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "added %s [%s]\n", e.Code, strings.Join(e.Tags, ", "))
	return nil
}

// cmdLs prints the entries matching -c and -t as a table, never with passwords.
func cmdLs(args []string) error {
	fs := flag.NewFlagSet("ls", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // main prints the error
	code := fs.String("c", "", "the code must contain this text, ignoring case")
	tagsText := fs.String("t", "", "the entry must have all of these tags")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q (put the text after -c or -t in quotes)", fs.Arg(0))
	}
	tags, err := vault.ParseTags(*tagsText)
	if err != nil {
		return err
	}

	s, err := openVault()
	if err != nil {
		return err
	}
	byCode := vault.Vault{Entries: s.vault.FilterCode(strings.TrimSpace(*code))}

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', tabwriter.Debug) // Debug draws "|" between columns
	fmt.Fprintln(tw, "CODE\tUSERNAME\tNOTES\tTAGS\tUPDATED")
	now := time.Now()
	for _, e := range byCode.FilterTags(tags) {
		days := max(0, int(now.Sub(e.UpdatedAt).Hours()/24)) // a future time counts as 0
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%dd ago\n",
			e.Code, e.Username, e.Notes, strings.Join(e.Tags, ", "), days)
	}
	return tw.Flush()
}

// cmdPasswd saves the vault encrypted with a new master password.
func cmdPasswd(args []string) error {
	if len(args) != 0 {
		return errors.New("usage: pwvault passwd")
	}
	s, err := openVault()
	if err != nil {
		return err
	}
	password, err := promptNewPassword()
	if err != nil {
		return err
	}
	if password == s.master {
		return errors.New("new password is the same as the current one")
	}
	if err := vault.Save(s.path, password, s.vault, s.cfg.MaxBackups); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "master password changed")
	fmt.Fprintln(os.Stderr, "backups made before now still open with the old password:", vault.BackupDir(s.path))
	return nil
}

// resetPhrase is what the user must type, exactly, to confirm a reset.
const resetPhrase = "I CONFIRM TO DELETE THE VAULT"

// cmdReset deletes the vault and all its backups after the user types resetPhrase.
func cmdReset() error {
	path, err := vault.DefaultPath()
	if err != nil {
		return err
	}
	found, err := vault.Exists(path)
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

// cmdInstall copies this program into the install folder and puts that folder on the PATH.
func cmdInstall(args []string) error {
	if len(args) != 0 {
		return errors.New("usage: pwvault install")
	}
	dir, err := install.Dir()
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	target, err := install.Copy(exe, dir)
	if err != nil {
		return fmt.Errorf("install to %s: %w", dir, err)
	}
	added, err := install.AddToPath(dir)
	if err != nil {
		return fmt.Errorf("add %s to the PATH: %w", dir, err)
	}

	fmt.Fprintf(os.Stderr, "\n  installed      %s\n", target)
	var next []string
	switch {
	case added:
		fmt.Fprintf(os.Stderr, "  added to PATH  %s\n", dir)
		next = append(next, "open a new terminal")
	case !install.OnPath(dir):
		fmt.Fprintf(os.Stderr, "  not on PATH    %s (add it to run pwvault from anywhere)\n", dir)
	}
	next = append(next, "pwvault init    create your vault", "pwvault help    see all commands")

	fmt.Fprintln(os.Stderr, "\n  next:")
	for i, step := range next {
		fmt.Fprintf(os.Stderr, "    %d. %s\n", i+1, step)
	}
	fmt.Fprintln(os.Stderr)
	return nil
}

// cmdUninstall takes the install folder off the PATH and deletes the program; the vault is never touched.
func cmdUninstall(args []string) error {
	if len(args) != 0 {
		return errors.New("usage: pwvault uninstall")
	}
	dir, err := install.Dir()
	if err != nil {
		return err
	}
	removed, err := install.RemoveFromPath(dir)
	if err != nil {
		return fmt.Errorf("remove %s from the PATH: %w", dir, err)
	}
	if removed {
		fmt.Fprintln(os.Stderr, "removed", dir, "from your PATH")
	}
	leftover, err := install.Remove(dir)
	if err != nil {
		return fmt.Errorf("delete pwvault from %s: %w", dir, err)
	}
	if leftover != "" {
		fmt.Fprintf(os.Stderr, "pwvault is still running, so it was renamed to %s: delete it once this window is closed\n", leftover)
	} else {
		fmt.Fprintln(os.Stderr, "deleted pwvault from", dir)
	}
	vaultPath, err := vault.DefaultPath()
	if err == nil {
		fmt.Fprintln(os.Stderr, "your vault was not touched:", filepath.Dir(vaultPath), "(`pwvault reset` deletes it)")
	}
	return nil
}
