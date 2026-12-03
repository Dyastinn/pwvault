# pwvault: Build Steps

Each baby step takes a few minutes. Every step does three things:

- **Do:** the one thing to build.
- **Why:** what it is for, in plain words.
- **Check:** something you can run or see to know it worked.

Rule: nothing is added before the step that needs it. The first version stores
plain readable text, so you can see what is happening. Encryption comes after
you understand what is being encrypted.

Tick a box when the step is done and checked. Do one step, review, then the next.

---

## Step 0: Setup

- [x] 0.1 Check whether Go is installed in Fedora (WSL): go1.26.10
- [x] 0.2 Install Go if it is not (not needed, already installed)
- [x] 0.3 Run `go mod init` and add a `main.go` that prints "hello"
- [x] 0.4 Run it with `go run .`

## Step 1: Keep entries in a plain file

Goal: save and load entries as readable JSON. No encryption, no commands yet.

- [x] 1.1 Define the `Entry` type
  - Do: a struct with the eight fields (code, username, password, ...).
  - Why: one saved account needs a shape. Everything else is built on it.
  - Check: it compiles.
- [x] 1.2 Print one `Entry` from `main.go`
  - Do: make one `Entry` with fake data and print it with `fmt.Printf("%+v\n", e)`.
  - Why: see a struct as a real value before storing it anywhere.
  - Check: `go run .` shows the field names and values.
- [x] 1.3 Turn an `Entry` into JSON text
  - Do: use `json.MarshalIndent` and print the result.
  - Why: JSON is how a struct becomes text that can be stored in a file.
  - Check: `go run .` shows `{ "Code": "GMAIL1", ... }`.
- [x] 1.4 Turn JSON text back into an `Entry`
  - Do: use `json.Unmarshal` on that text and print the result.
  - Why: loading is the reverse of saving. Same data out as went in.
  - Check: the printed entry matches the original.
  - Extra: also ask the same questions of the plain `string` (`strings.Contains`) to see what a string can and cannot do.
- [x] 1.5 Write the JSON to a file
  - Do: `os.WriteFile` to a test path, mode `0600`.
  - Why: this is "saving". The file mode keeps other users out.
  - Check: `cat` the file and read your fake entry in plain text.
- [x] 1.6 Read the file back
  - Do: `os.ReadFile`, then unmarshal.
  - Why: this is "loading".
  - Check: the program prints the entry it read from the file.
- [x] 1.7 Handle many entries
  - Do: save and load a `[]Entry` (a list) instead of one entry.
  - Why: the vault holds many accounts, not one.
  - Check: save three entries, load them, print three.
- [x] 1.8 Move the code into `internal/vault` as `Save` and `Load`
  - Do: `Save(path, entries) error` and `Load(path) ([]Entry, error)`.
  - Why: `main` should only talk to the user. File work belongs in the core package.
  - Check: `main.go` calls `vault.Save` and `vault.Load` and still works.
- [x] 1.9 Test the round trip
  - Do: a test that saves to `t.TempDir()`, loads, and compares.
  - Why: a test checks it for you every time, so later changes cannot break it silently.
  - Check: `go test ./...` passes.
- [x] 1.10 Add `ErrNoVault`
  - Do: `Load` returns `ErrNoVault` (wrapped, with the file path in the message) when the file does not exist. Test it.
  - Why: "no file yet" is different from "file is broken". The CLI needs to tell them apart.
  - Check: the test passes. `errors.Is(err, ErrNoVault)` is true.

## Step 2: Encrypt the file

Goal: the same Save and Load, but the file on disk is unreadable.

- [x] 2.1 Encrypt and decrypt a string in a throwaway program
  - Do: use `age` with a scrypt recipient. Encrypt "hello" with a password, decrypt it back.
  - Why: learn the encryption library on its own, with nothing else in the way.
  - Check: the printed result is "hello" again.
- [x] 2.2 Encrypt the JSON inside `Save`, decrypt inside `Load`
  - Do: `Save` and `Load` take a password. Encrypt after marshal, decrypt before unmarshal. Switch `Save` from `json.MarshalIndent` to plain `json.Marshal`: nobody reads the file now, so the pretty version is not needed.
  - Why: the readable JSON from Step 1 now never touches the disk.
  - Check: `cat` the file and see noise. `Load` with the password still works.
- [x] 2.3 Add `ErrWrongPassword`
  - Do: map age's decrypt failure to it. Test with a wrong password.
  - Why: "wrong password" needs its own message, separate from "file damaged".
  - Check: the test passes.
- [x] 2.4 Make saving atomic
  - Do: write to a temp file in the same folder, then `os.Rename`. Directory `0700`.
  - Why: a crash in the middle of a save must never destroy the old vault.
  - Check: the tests still pass. No `.tmp` file is left behind.
- [x] 2.5 Add the hidden password prompt
  - Do: read a password with `term.ReadPassword`.
  - Why: typing it on screen or passing it as an argument would leak it.
  - Check: you type and nothing shows.
- [x] 2.6 Add `pwvault init`
  - Do: ask for a new master password twice, create the vault, refuse if one exists.
  - Why: the first real command. It joins everything so far.
  - Check: run `init`, then `cat ~/.pwvault/vault.age`: unreadable.
- [x] 2.7 Add `pwvault reset`
  - Do: show what will be deleted (the vault and all backups), ask the user to type `I CONFIRM TO DELETE THE VAULT`, then remove them. Add `promptLine` for the typed answer. Does not ask for the master password. Leaves `config.json` alone.
  - Why: a way to start over, including when the master password is forgotten.
  - Check: a wrong answer cancels and deletes nothing. the full phrase removes the vault, then `init` works again.

## Step 3: Add, list and show

Goal: use the vault from the command line.

- [x] 3.1 Parse tags with a table-driven test
  - Do: `"Work SAP"` becomes `work`, `sap`. Lowercase, no duplicates.
  - Why: tags typed by a person are messy. One clean form makes filtering reliable.
  - Check: the test table passes.
- [x] 3.2 Introduce `Vault` and `Vault.Add`
  - Do: `type Vault struct { Entries []Entry }`. `Add` rejects a duplicate code ignoring case. Add `ErrDuplicateCode`.
  - Why: this is the first rule that applies to the whole list, not one entry. `Vault` is where such rules live. `Save` and `Load` switch to it here.
  - Check: a test adds `GMAIL1` then `gmail1` and gets `ErrDuplicateCode`.
- [ ] 3.3 `Vault.FilterTags`
  - Do: return entries that have all the given tags.
  - Why: powers `ls -t`.
  - Check: a test with three entries returns the right subset.
- [ ] 3.4 `pwvault add`
  - Do: ask for each field, then save.
  - Why: the way entries get in.
  - Check: add one, run `init`'s `cat` again: still noise, but `Load` sees the entry.
- [ ] 3.5 `pwvault ls`, then `ls -t`
  - Do: print an aligned table. Never print passwords.
  - Why: see what you have stored.
  - Check: add three entries, list them, filter by a tag.
- [ ] 3.6 The "85d ago" helper
  - Do: turn a `time.Time` into text like `85d ago`.
  - Why: `ls` shows how old each entry is.
  - Check: a small table-driven test.
- [ ] 3.7 `pwvault show`
  - Do: print every field except the password.
  - Why: look at one entry safely.
  - Check: `pwvault show gmail1` prints the entry with no password.

## Step 4: Get (copy to the clipboard)

Goal: `pwvault gmail1` puts the password on the clipboard.

- [ ] 4.1 `Find` (exact match, then partial), with a table-driven test
  - Why: `gmail` should find `GMAIL1` if it is the only match.
  - Check: the test table passes.
- [ ] 4.2 The `Clipboard` interface and a fake for tests
  - Why: tests must not need Windows. A fake records what was copied instead.
  - Check: a test copies through the fake and reads it back.
- [ ] 4.3 Copy through `clip.exe`
  - Why: the real clipboard, via Windows from WSL.
  - Check: copy a fake string, paste it in Notepad.
- [ ] 4.4 `pwvault <code>` copies the password
  - Check: run it, paste into a text field.
- [ ] 4.5 The numbered picker for several matches
  - Check: `pwvault gmail` with three matches shows a list and asks.
- [ ] 4.6 Clear the clipboard after a wait that blocks the terminal
  - Why: the simplest version of auto-clear, to prove the idea.
  - Check: after the wait, the clipboard is empty.

## Step 5: Detached clear

Goal: the prompt returns right away and the clipboard still clears.

- [ ] 5.1 Read the clipboard through PowerShell
- [ ] 5.2 Clearer logic: clear only if it still matches (tested with the fake)
- [ ] 5.3 The hidden `__clear` command, reading the password from stdin
- [ ] 5.4 Start it detached with `setsid`
- [ ] 5.5 `config.json` with the 30-second default
- [ ] 5.6 `--clear N`
- [ ] 5.7 Clear on Ctrl+C

(Why and Check lines for Steps 5 to 7 are written when we reach them, so they
match what you know by then.)

## Step 6: Edit flow

- [ ] 6.1 Arg splitting, so the code can come before the flags
- [ ] 6.2 `Vault.Remove` (add `ErrNotFound`) and `rm` with the `[y/N]` check
- [ ] 6.3 `edit -n`, then `-t`, then `-p`
- [ ] 6.4 Interactive edit with no flags
- [ ] 6.5 `passwd`
- [ ] 6.6 The `-u` flow (username, Enter, password)

## Step 7: Backups

- [ ] 7.1 Copy the old file to `backups/` before each save
- [ ] 7.2 Keep only the last 10
- [ ] 7.3 Test the backups (12 saves leave 10, each opens with its own password)

---

## Done when (per step)

| Step | Done when |
| ---- | --------- |
| 0 | `go run .` prints "hello" in WSL |
| 1 | Entries save to a readable JSON file and load back, with tests passing |
| 2 | `pwvault init` creates a file that `cat` shows as unreadable |
| 3 | You can add 3 entries and list them filtered by tag |
| 4 | `pwvault gmail1` and a paste into the Gmail login work end to end |
| 5 | The prompt returns instantly and the clipboard empties after the timeout, even if the terminal is closed early |
| 6 | `pwvault edit gmail1 -t "personal email" -p` changes only those fields and prints what changed |
| 7 | A deliberately corrupted `vault.age` can be replaced by the latest backup and opened |
