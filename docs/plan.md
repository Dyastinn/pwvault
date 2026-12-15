# pwvault — Plan

Dec 1, 2026 · @Justine Paul Mayo

## Overview

`pwvault` is a personal Go CLI that copies a stored password to the clipboard from a short code: `pwvault sap11`, then paste. It holds work and personal accounts (SAP, remote access) in one encrypted file.

**Goals**

- One command plus the master password puts the password on the clipboard.
- Short, user-chosen codes act as speed-dial keys.
- Nothing readable on disk; the clipboard clears itself.

**Non-goals (for now)**

- Password generator, `pwvault restore`, `+tag`/`-tag` edits.
- Windows-native binary, sync, browser integration, a session agent that caches the key.

This is also a Go learning project: the vault format and crypto come from `age`, everything else is hand-built.

## Platform and storage

Go CLI for Linux (including WSL) and Windows; the vault is one `age`-encrypted JSON file, decrypted in memory only.

| Item | Decision |
| --- | --- |
| Runtime | Linux (Fedora, also WSL) and native Windows, invoked as `pwvault` (Tab-completes from `pwv`) |
| Encryption | `filippo.io/age`, passphrase mode (scrypt key derivation built in) |
| Unlock | Master password on every call, hidden input via `golang.org/x/term` |
| Clipboard | Windows: `user32.dll`; WSL: a `powershell.exe` script; Linux: `wl-copy` / `xclip` / `xsel`. Windows copies stay out of clipboard history and cloud sync |
| Install | `go install`, or download and run `pwvault install`: copies to `%LOCALAPPDATA%\Programs\pwvault` and adds it to the user PATH on Windows, `~/.local/bin` on Linux. Nothing else (no double-click, packages or installer) |
| CLI parsing | Stdlib `flag`, with the code argument pulled out first so flags can come after it |

**Files**

```
~/.pwvault/
  vault.age          encrypted entries
  config.json        {"clear_seconds": 30, "login_seconds": 180, "max_backups": 10}
  backups/
    vault-2026-12-01T10-12-00.age   last 10 kept (max_backups)
```

Note: Go's stdlib `flag` stops at the first non-flag argument, so `pwvault edit sap11 -p` needs the code removed before parsing (about 10 lines).

## Idiomatic Go

The code follows standard Go style: `gofmt`, five packages (CLI in `main`, core in `internal/vault`, clipboard in `internal/clipboard`, background start in `internal/detach`, install in `internal/install`), explicit errors, stdlib first.

### Project layout

```
pwvault/
  go.mod                     module github.com/<you>/pwvault
  main.go                    dispatch, every command, flag parsing (parseInterspersed), messages
  prompt.go                  hidden password prompt, y/N confirm
  config.go                  load config.json with defaults
  main_test.go
  internal/vault/
    vault.go                 Vault, Entry, Find, Add, Update, Remove
    store.go                 Load / Save (age encrypt, atomic write, backups)
    vault_test.go
  internal/clipboard/
    clipboard.go             Clipboard interface, WaitAndClear, ClearIfUnchanged
    clipboard_linux.go       New: wl-copy, xclip, xsel, or PowerShell inside WSL
    clipboard_windows.go     New: native user32.dll calls
    clipboard_other.go       New: macOS and others, not supported
  internal/detach/
    detach.go                Start: run a program in the background, input on its stdin
    detach_linux.go          in its own session (setsid)
    detach_windows.go        with no console (DETACHED_PROCESS)
    detach_other.go          macOS and others: never used
  internal/install/
    install.go               Copy the program into its folder; add or remove a folder in PATH text
    install_windows.go       %LOCALAPPDATA%\Programs\pwvault, user PATH in the registry
    install_linux.go         ~/.local/bin, PATH left alone
    install_other.go         macOS and others: not supported
```

- Five packages: `main` for the CLI, `internal/vault` for the core, `internal/clipboard` for the per-system clipboard code, `internal/detach` for starting the background clearer, `internal/install` for `pwvault install`. Files are cheap; packages are API boundaries, so only add one when the boundary pays for itself.
- `vault` is separate because it must be correct and testable without a terminal: it never prints, prompts or exits.
- Split `config` into its own package only if it grows; moving it out later is quick.
- No `utils` or `common` package; a helper lives in the file that uses it.

### Style and tooling

| Rule | Practice |
| --- | --- |
| Formatting | `gofmt` / `goimports` on save; no exceptions |
| Linting | `go vet ./...` clean before each commit |
| Naming | MixedCaps; initialisms stay capitalised (`ID`, `UUID`, `JSON`); getters without `Get` |
| Doc comments | Every exported identifier has a comment starting with its name |
| Control flow | Guard clauses and early returns; keep the happy path unindented |
| Globals | None mutable; pass dependencies as parameters or struct fields |
| Dependencies | `filippo.io/age`, `golang.org/x/term`, `github.com/google/uuid`, `golang.org/x/sys` (Windows registry); everything else stdlib |
| Go version | Current stable release, pinned in `go.mod` |

### Errors

- Return errors, never `panic` for expected failures.
- Wrap with context: `fmt.Errorf("load vault: %w", err)`.
- Sentinel errors in `vault` for cases the CLI handles specially, checked with `errors.Is`:

```go
var (
    ErrNotFound      = errors.New("entry not found")
    ErrDuplicateCode = errors.New("code already exists")
    ErrWrongPassword = errors.New("wrong master password")
    ErrNoVault       = errors.New("no vault found")
)
```

- Only `main` decides exit codes and prints to stderr; library packages never call `os.Exit` or print.
- Error strings are lowercase with no trailing punctuation.

### Interfaces and testing

- Define interfaces where they are consumed, and keep them small. `Clipboard` lives in `internal/clipboard` because `WaitAndClear` uses it:

```go
// Clipboard copies and reads text on the system clipboard.
type Clipboard interface {
    Copy(text string) error
    Read() (string, error)
}
```

- Tests swap in a fake clipboard and a temp directory (`t.TempDir()`), so nothing touches the real clipboard or `~/.pwvault`.
- Table-driven tests for lookup order, tag parsing and code uniqueness.
- Round-trip test: save, load, compare entries.
- `go test ./...` must pass without WSL-specific tools.

### Secrets in memory

Go strings are immutable and the garbage collector may copy them, so a password cannot be reliably wiped from memory. Keep the master password as `[]byte` where the API allows and zero it after use, but treat this as best effort, not a guarantee.

## Data model

Each entry has eight fields; Go naming throughout, no JSON tags, so stored keys match field names.

```go
type Entry struct {
    ID        string    // uuid, internal, never typed
    Code      string    // what you type: "SAP11", "RDP-HQ"
    Username  string
    Password  string
    Notes     string
    Tags      []string
    CreatedAt time.Time
    UpdatedAt time.Time
}
```

The file wraps the entries with a format version, so a later change to `Entry` can be migrated on load:

```go
// Vault is the decrypted contents of vault.age.
type Vault struct {
    Version int     // starts at 1
    Entries []Entry
}
```

Core operations on `*Vault`, each returning an error instead of printing:

| Method | Returns | Errors |
| --- | --- | --- |
| `Find(query string)` | `[]Entry` (exact code match alone, else partial matches) | none; empty slice = no match |
| `Add(e Entry)` | `error` | `ErrDuplicateCode` |
| `Update(code string, fn func(*Entry))` | `error` | `ErrNotFound`, `ErrDuplicateCode` if code changed |
| `Remove(code string)` | `error` | `ErrNotFound` |
| `FilterTags(tags []string)` | `[]Entry` matching all tags | none |

`Add` sets `ID`, `CreatedAt`, `UpdatedAt`; `Update` bumps `UpdatedAt`. Callers never set those fields.

**Code rules**

- Unique, compared case-insensitively; stored as entered.
- User-chosen and permanent: no renumbering.
- No separate name field; make the code descriptive or use notes.

**Tag rules**

- Entered as one quoted string, split on spaces: `"Work SAP"` becomes `["work", "sap"]`.
- Lowercased and deduplicated; a tag cannot contain a space (use `remote-desktop`).
- Only letters, digits, `-` and `_` are allowed; anything else is rejected with an error naming the tag.
- `-t ""` clears all tags.
- Search is AND: one tag shows every entry with it; more tags narrow.

Renaming a struct field later breaks old vaults and backups; add a `json` tag with the old name if that happens.

## Commands and user journey

Ten commands; `pwvault <code>` is the daily one. Every command that opens the vault asks for the master password.

| Command | Does |
| --- | --- |
| `pwvault init` | Create the vault; refuses if one exists |
| `pwvault reset` | Delete the vault and all backups after typing `I CONFIRM TO DELETE THE VAULT`; no password needed |
| `pwvault <x>` | Copy password; shows username |
| `pwvault <x> -l` | Copy username, wait for Enter, copy password |
| `pwvault add` | Add an entry (interactive) |
| `pwvault ls [-t "tags"]` | List entries, optional AND tag filter |
| `pwvault edit <x> [-p] [-n ".."] [-t ".."]` | Edit fields; no flags = full interactive |
| `pwvault rm <x>` | Delete after `[y/N]` confirm |
| `pwvault passwd` | Change master password |
| `pwvault install` | Copy the program to its folder and add it to the PATH |
| `pwvault uninstall` | Remove it from the PATH and its folder; the vault stays |

**Lookup order for `<x>`:** exact code, then partial match on code, then, if several match, a list of them and the user types the full code.

### Init

```
$ pwvault init
New master password: ********
Confirm master password: ********
Vault created at ~/.pwvault/vault.age
```

### Add

```
$ pwvault add
Master password: ********
Code: SAP11
Username: jgmayo
Password: ********
Notes: PRD client 300
Tags: Work SAP
Added SAP11 [work, sap]
```

Duplicate code (case-insensitive) is rejected and asked again.

### Get

```
$ pwvault sap11
Master password: ********
SAP11
  Username: jgmayo
  Password: copied (clears in 30s)
$
```

Several matches:

```
$ pwvault sap
Master password: ********
several entries match "sap":
  SAP11
  SAP12
  SAPQAS
type the full code
```

No match: `no entry matches "sapp"`, nothing copied.

### List

```
$ pwvault ls -t "work sap"
Master password: ********
CODE     USERNAME   NOTES          TAGS        UPDATED
SAP11    jgmayo     Work SAP dev   work, sap   85d ago
```

Passwords are never printed.

### Edit

```
$ pwvault edit sap11 -t "work sap" -n "PRD client 300" -p
Master password: ********
New password: ********
Updated SAP11: password, notes, tags
```

- Flags combine in any order; one save, one `UpdatedAt` bump.
- `-p` is a switch and always prompts; the password is never a command-line argument (it would land in shell history).
- `-t` and `-n` take one quoted string; `-t` replaces all tags.
- No combined short flags (`-pt`).

### Remove and change master password

```
$ pwvault rm sap12
Delete SAP12 (jgmayo)? [y/N]: y
Deleted SAP12

$ pwvault passwd
Current master password: ********
New master password: ********
Confirm: ********
```

## Clipboard behavior

The password is cleared after 30s by default, by a detached background process, so the terminal returns immediately.

**Plain get (`pwvault sap11`)**

1. Copy the password (PowerShell on Windows/WSL).
2. Spawn a detached clearer (`setsid` via `SysProcAttr`) so closing the terminal does not kill it.
3. Exit; the prompt returns.
4. The clearer sleeps for the timeout, reads the clipboard, and clears it only if it still holds the password.

**Username then password (`pwvault sap11 -u`)**

```
$ pwvault sap11 -u
Master password: ********
SAP11
  Username: jgmayo → copied
  Paste it, then press Enter here for the password...
  Password → copied (clears in 30s)
```

1. Copy the username, then block on a stdin read.
2. You paste the username into the login, return to the terminal, press Enter.
3. Copy the password, then hand off to the same detached clearer.
4. If Enter never comes, exit after a few minutes; only the username was ever copied.

This flow does not depend on Windows clipboard history, and the timed clear really covers the password.

**Timeout**

- Default from `~/.pwvault/config.json`: `{"clear_seconds": 30}`. The same file sets `login_seconds` (180, the `-l` wait) and `max_backups` (10). A missing key keeps its default.
- No per-call flags (`--clear N`, `--login N`): the config file is enough.

**Windows clipboard history:** copies are marked so Win+V history and cloud sync skip them (step 7.2).

## Safety, failures and backups

Failures exit non-zero and never print or half-write secrets.

| Situation | Behavior |
| --- | --- |
| Wrong master password | `wrong master password`, exit 1, nothing copied |
| No vault | `no vault found, run: pwvault init` |
| Vault unreadable | `vault unreadable`, exit 1, file untouched |
| Clipboard program missing | Error; password is never printed as a fallback |
| Crash during save | Write temp file, then rename; old vault survives |
| Ctrl+C after copying | Signal handler clears the clipboard before exit |

**Backups**

- Before every save, copy `vault.age` to `~/.pwvault/backups/vault-<timestamp>.age`; keep the last 10, or `max_backups` from `config.json`.
- Restore is manual: copy a backup over `vault.age`.
- Each backup opens with the master password that was active when it was made.
- Backups sit on the same disk: they cover a bad save or corruption, not a lost laptop. Copy `vault.age` off the machine now and then (it is encrypted, so USB or OneDrive is fine).

**Master password**

- No recovery by design.
- Every lookup asks for it, which tempts a short one; use a fast-to-type passphrase of 4–5 random words instead, since anyone with the file can guess offline.
- Each unlock waits about a second on scrypt; if that grows annoying, an interactive shell mode is the upgrade path.

## Build order

Seven steps, each usable on its own; start with the encrypted vault. `docs/build-steps.md` splits them further and numbers them from 0.

- [x] **1. Vault core**
- [x] **2. Basic commands**
- [x] **3. Get**
- [x] **4. Safe to use**
- [x] **5. Edit flow**
- [x] **6. Detached clear**
- [ ] **7. Install from the command line**

### 1. Vault core

- `go mod init`, folder layout from Idiomatic Go, `internal/vault` and `prompt.go`.
- `Load(path string, pass []byte) (*Vault, error)` and `Save(path string, pass []byte, v *Vault) error` using `age.NewScryptRecipient` / `age.NewScryptIdentity`.
- Atomic save: write `vault.age.tmp` in the same directory, `Sync`, then `os.Rename`. File mode `0600`, directory `0700`.
- Map age's decrypt failure to `ErrWrongPassword`.
- `pwvault init` with confirm prompt; refuses when the file exists.
- **Tests:** round trip in `t.TempDir()`; wrong password returns `ErrWrongPassword`; init twice fails.
- **Done when:** `pwvault init` creates a file that `cat` shows as unreadable age data.

### 2. Basic commands

- `Add`, `FilterTags`, tag parsing (`strings.Fields`, lowercase, dedupe), case-insensitive code check with `strings.EqualFold`.
- `pwvault add`, `pwvault ls [-t]` with `text/tabwriter` for aligned columns.
- Relative "85d ago" formatting in a small helper.
- **Tests:** table-driven tag parsing (`"Work SAP"`, `"  work  work "`, `""`); duplicate code in different case rejected.
- **Done when:** you can add three entries and list them filtered by tag.

### 3. Get

- `Find` with lookup order: exact code, then partial match on code.
- List the matches and stop on several; `no entry matches` on none.
- `internal/clipboard`: `Copy` puts the text on the clipboard with no trailing newline (later steps replaced the first `clip.exe` version).
- First version clears in the foreground (sleep, then clear) to prove the flow.
- **Tests:** table-driven `Find` (exact beats partial, case-insensitive, no match); fake clipboard records what was copied.
- **Done when:** `pwvault sap11` and a paste into SAP logon work end to end.

### 4. Safe to use

- `os/signal` handler: Ctrl+C clears the clipboard before exit.
- `rm` with `[y/N]`, `Vault.Remove`, `ErrNotFound`.
- Backups: in `Save`, before the rename, copy the current `vault.age` to `backups/vault-<RFC3339 with dashes>.age`. Prune to the newest 10 by filename sort.
- **Tests:** `Remove` (found, not found); 12 saves leave 10 backups, each opens with the password used at that save.
- **Done when:** Ctrl+C empties the clipboard, `rm` deletes an entry, and a deliberately corrupted `vault.age` can be replaced by the latest backup and opened.

### 5. Edit flow

- `parseInterspersed` in `main.go`: separate the positional code from flags, then `flag.NewFlagSet` per command.
- `edit` with `-p` (bool), `-n` and `-t` (strings); track which flags were set with `fs.Visit` so an empty `-t ""` clears tags but an absent `-t` does not.
- No flags: interactive edit, Enter keeps the current value.
- `passwd` re-encrypts with the new passphrase.
- `-l` / `--login` flow on get: copy username, `bufio.Reader` waits for Enter, copy password, hand off to the clearer; time out after a few minutes.
- **Tests:** arg splitting (`edit sap11 -p -t "a b"`, flags before code); `fs.Visit` distinguishes empty from absent.
- **Done when:** `pwvault edit sap11 -t "work sap" -p` changes only those fields and prints what changed.

### 6. Detached clear

- `pwvault` re-executes itself with a hidden subcommand (`pwvault __clear`) using `exec.Command` on `os.Executable()`, `SysProcAttr{Setsid: true}`, writes the password to its stdin, then exits. If it cannot start, `pwvault` clears in the foreground instead.
- The clearer gets the password over stdin, never as an argument, so it never shows in `ps`.
- `Read` from the clipboard (clip tool per platform); clear only if it still matches.
- Windows/WSL: copy with a PowerShell script that marks the text as excluded from clipboard history and cloud sync; clear with `Clipboard.Clear()`.
- Native Windows `.exe`: call `user32.dll` directly (`clipboard_windows.go`), no PowerShell; detach the clearer with `DETACHED_PROCESS` instead of `setsid`.
- `config.go`: load `config.json`, fall back to the defaults.
- **Tests:** config defaults and override; clearer logic with fake clipboard (matches: clears, changed: leaves it).
- **Done when:** the prompt returns instantly, the clipboard empties after the timeout, and closing the terminal early still clears it.

### 7. Install from the command line

- Two ways only: `go install github.com/Dyastinn/pwvault@latest`, or download a release and run `pwvault install`. No double-click, packages or installer.
- `internal/install`: copy the running program (`os.Executable`) into its folder. On Windows a running `.exe` can be renamed but not overwritten, so an existing one is renamed to `.old` first.
- Pure functions add or remove a folder in the `;`-separated PATH text: case-insensitive, no duplicates, other entries untouched.
- Windows: the folder is `%LOCALAPPDATA%\Programs\pwvault`; the user PATH is `HKEY_CURRENT_USER\Environment\Path`, read and written with `golang.org/x/sys/windows/registry`, then `WM_SETTINGCHANGE` tells Windows about it. No admin rights. Linux: `~/.local/bin`, PATH left alone.
- `pwvault uninstall` never touches `~/.pwvault`; a running program cannot delete itself, so it renames itself to `.old`.
- **Tests:** copy into a temp dir (twice, and over a running program on Windows), PATH add/remove table.
- **Done when:** `pwvault install` from a download gives a working `pwvault` in a new terminal, and `uninstall` removes it but leaves the vault.

**Deferred**

- Password generator
- `pwvault restore`
- `+tag` / `-tag` edits
- Interactive shell mode (unlock once per session)
