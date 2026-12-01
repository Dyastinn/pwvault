# pwvault: Build Steps

Each baby step takes a few minutes and ends with one thing you can check.
Tick a box when the step is done and checked.

Working rule: do one baby step, review the result, then move to the next.

---

## Step 0: Setup

- [x] 0.1 Check whether Go is installed in Fedora (WSL): go1.26.10
- [x] 0.2 Install Go if it is not (not needed, already installed)
- [x] 0.3 Run `go mod init` and add a `main.go` that prints "hello"
- [ ] 0.4 Run it with `go run .`

## Step 1: Vault core

- [ ] 1.1 Define the `Entry` and `Vault` types (no logic yet)
- [ ] 1.2 Add the four sentinel errors
- [ ] 1.3 Write `Save`, which encrypts to a file
- [ ] 1.4 Write `Load`, which decrypts from a file
- [ ] 1.5 Test the round trip (save, load, compare)
- [ ] 1.6 Test that a wrong password returns `ErrWrongPassword`
- [ ] 1.7 Make saving atomic (temp file, then rename)
- [ ] 1.8 Add the hidden password prompt
- [ ] 1.9 Wire up `pwvault init`
- [ ] 1.10 Run `init` and `cat` the file: it should be unreadable

## Step 2: Basic commands

- [ ] 2.1 Tag parsing, with a table-driven test
- [ ] 2.2 `Vault.Add`, with the case-insensitive duplicate check
- [ ] 2.3 `FilterTags`
- [ ] 2.4 `pwvault add`
- [ ] 2.5 `pwvault ls`, then `ls -t`
- [ ] 2.6 The "85d ago" helper
- [ ] 2.7 `pwvault show`

## Step 3: Get

- [ ] 3.1 `Find` (exact, then partial), with a table-driven test
- [ ] 3.2 The `Clipboard` interface and a fake for tests
- [ ] 3.3 Copy through `clip.exe`
- [ ] 3.4 `pwvault <code>` copies the password
- [ ] 3.5 The numbered picker for several matches
- [ ] 3.6 Clear the clipboard after a wait that blocks the terminal

## Step 4: Detached clear

- [ ] 4.1 Read the clipboard through PowerShell
- [ ] 4.2 Clearer logic: clear only if it still matches (tested with the fake)
- [ ] 4.3 The hidden `__clear` command, reading the password from stdin
- [ ] 4.4 Start it detached with `setsid`
- [ ] 4.5 `config.json` with the 30-second default
- [ ] 4.6 `--clear N`
- [ ] 4.7 Clear on Ctrl+C

## Step 5: Edit flow

- [ ] 5.1 Arg splitting, so the code can come before the flags
- [ ] 5.2 `rm` with the `[y/N]` check
- [ ] 5.3 `edit -n`, then `-t`, then `-p`
- [ ] 5.4 Interactive edit with no flags
- [ ] 5.5 `passwd`
- [ ] 5.6 The `-u` flow (username, Enter, password)

## Step 6: Backups

- [ ] 6.1 Copy the old file to `backups/` before each save
- [ ] 6.2 Keep only the last 10
- [ ] 6.3 Test the backups (12 saves leave 10, each opens with its own password)

---

## Done when (per step)

| Step | Done when |
| ---- | --------- |
| 0 | `go run .` prints "hello" in WSL |
| 1 | `pwvault init` creates a file that `cat` shows as unreadable |
| 2 | You can add 3 entries and list them filtered by tag |
| 3 | `pwvault gmail1` and a paste into the Gmail login work end to end |
| 4 | The prompt returns instantly and the clipboard empties after the timeout, even if the terminal is closed early |
| 5 | `pwvault edit gmail1 -t "personal email" -p` changes only those fields and prints what changed |
| 6 | A deliberately corrupted `vault.age` can be replaced by the latest backup and opened |
