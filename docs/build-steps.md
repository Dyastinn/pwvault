# pwvault: Build Steps

Each baby step takes a few minutes. Every step does three things:

- **Do:** the one thing to build.
- **Why:** what it is for, in plain words.
- **Check:** something you can run or see to know it worked.

Rule: command first, then function, then link. The command exists and runs
(printing something simple) before the function it needs, so there is always
working code to try.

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

Goal: save and load entries as readable JSON. No encryption yet.

Here the "command" is `go run .` itself: `main.go` tries each idea first, then
the code moves into `internal/vault` as functions, and `main.go` calls them.

- [x] 1.1 Define the `Entry` type and print one from `main.go`
  - Do: a struct with the eight fields. Make one with fake data and print it with `fmt.Printf("%+v\n", e)`.
  - Why: one saved account needs a shape. See it as a real value before storing it.
  - Check: `go run .` shows the field names and values.
- [x] 1.2 Turn an `Entry` into JSON text and back
  - Do: `json.MarshalIndent`, print it, then `json.Unmarshal` it back and print again.
  - Why: JSON is how a struct becomes text that can be stored. Loading is the reverse.
  - Check: `go run .` shows `{ "Code": "GMAIL1", ... }`, then the same entry again.
- [x] 1.3 Write the JSON to a file and read it back
  - Do: `os.WriteFile` with mode `0600`, then `os.ReadFile` and unmarshal.
  - Why: this is "saving" and "loading". The file mode keeps other users out.
  - Check: `cat` the file and read your fake entry. The program prints what it read.
- [x] 1.4 Handle many entries
  - Do: save and load a `[]Entry` instead of one entry.
  - Check: save three entries, load them, print three.
- [x] 1.5 Move the code into `internal/vault` as `Save` and `Load`
  - Do: `Save(path, entries) error` and `Load(path) ([]Entry, error)`. `main.go` calls them.
  - Why: `main` should only talk to the user. File work belongs in the core package.
  - Check: `go run .` still works, and a round-trip test in `t.TempDir()` passes.
- [x] 1.6 `main.go` loads a missing file
  - Do: point `Load` at a path that does not exist and print the error.
  - Check: you see the raw "no such file" error.
- [x] 1.7 Add `ErrNoVault` and link it
  - Do: `Load` wraps `ErrNoVault` (with the path) for a missing file. Test it.
  - Why: "no file yet" is different from "file is broken". The CLI needs to tell them apart.
  - Check: the test passes. `errors.Is(err, ErrNoVault)` is true.

## Step 2: Encrypt the file

Goal: `pwvault init` creates a file on disk that is unreadable.

- [x] 2.1 Encrypt and decrypt a string in a throwaway program
  - Do: use `age` with a scrypt recipient. Encrypt "hello" with a password, decrypt it back.
  - Why: learn the encryption library on its own, with nothing else in the way.
  - Check: the printed result is "hello" again.
- [x] 2.2 `pwvault init` command
  - Do: `main` reads the first word and runs `init`. It refuses if a vault exists, otherwise prints where it would create one.
  - Why: the first real command, before it does anything risky.
  - Check: `go run . init` prints the path.
- [x] 2.3 The hidden password prompt in `init`
  - Do: `term.ReadPassword`. Ask twice and check they match.
  - Why: typing it on screen or passing it as an argument would leak it.
  - Check: you type and nothing shows. Two different passwords are refused.
- [x] 2.4 Encrypt inside `Save`, decrypt inside `Load`
  - Do: both take a password. Encrypt after `json.Marshal`, decrypt before unmarshal. Plain `Marshal`, not `MarshalIndent`: nobody reads the file now.
  - Why: the readable JSON from Step 1 never touches the disk.
  - Check: a test saves and loads with the password.
- [x] 2.5 Link `init` to `Save`
  - Check: run `init`, then `cat ~/.pwvault/vault.age`: unreadable.
- [x] 2.6 Make saving atomic
  - Do: write to a temp file in the same folder, then `os.Rename`. Directory `0700`.
  - Why: a crash in the middle of a save must never destroy the old vault.
  - Check: the tests pass. After `init`, no `.tmp` file is left in `~/.pwvault`.
- [x] 2.7 `pwvault reset`
  - Do: show what will be deleted (the vault and all backups), ask the user to type `I CONFIRM TO DELETE THE VAULT`, then remove them with `vault.Delete` (`vault.BackupDir` names the folder). Add `promptLine` for the typed answer. Does not ask for the master password. Leaves `config.json` alone.
  - Why: a way to start over, including when the master password is forgotten.
  - Check: a wrong answer cancels and deletes nothing. The full phrase removes the vault, then `init` works again.

## Step 3: Add and list

Goal: use the vault from the command line.

(3.1 to 3.5 were built function first. The code is done; the list shows the
order to learn them in.)

- [x] 3.1 `pwvault add` command
  - Do: ask for the master password and load the vault. Ask for each field, print the code and tags back. Save nothing yet.
  - Why: the way entries get in. Start with the prompts, before any rules.
  - Check: `pwvault add` asks every question and echoes the answers (never the password).
- [x] 3.2 `ErrWrongPassword`
  - Do: map age's decrypt failure to it. Test with a wrong password.
  - Why: `add` is the first command that opens the vault. "Wrong password" needs its own message, separate from "file damaged".
  - Check: the test passes, and `add` with a wrong master password says `wrong password`.
- [x] 3.3 Parse tags with a table-driven test
  - Do: `"Work SAP"` becomes `work`, `sap`. Lowercase, no duplicates, only letters, digits, `-` and `_`.
  - Why: tags typed by a person are messy. One clean form makes filtering reliable.
  - Check: the test table passes, and `add` echoes clean tags.
- [x] 3.4 Introduce `Vault` and `Vault.Add`
  - Do: `type Vault struct { Entries []Entry }`. `Add` sets `ID`, `CreatedAt`, `UpdatedAt` and rejects a duplicate code ignoring case (`ErrDuplicateCode`). `Save` and `Load` switch to `Vault`.
  - Why: the first rule that applies to the whole list, not one entry. `Vault` is where such rules live.
  - Check: a test adds `GMAIL1` then `gmail1` and gets `ErrDuplicateCode`.
- [x] 3.5 Link `add` to `Vault.Add` and `Save`
  - Do: a duplicate code is asked again. Print `added GMAIL1 [personal, email]`.
  - Check: add one, `cat ~/.pwvault/vault.age`: still noise. Add the same code in lowercase: asked again.
- [x] 3.6 `pwvault ls` command
  - Do: load the vault and print each code, one per line. Never print passwords.
  - Why: see what you have stored, with the simplest output first.
  - Check: add three entries, `ls` prints three codes.
- [x] 3.7 `ls` as an aligned table
  - Do: code, username, notes, tags and updated time in columns with `text/tabwriter`.
  - Check: the columns line up.
- [x] 3.8 `ls -c` and `ls -t` flags
  - Do: parse `-c "text"` (part of a code) and `-t "tags"` (with `ParseTags`) and print what it got. No filtering yet. Usernames and notes are not searched.
  - Check: `ls -t "Personal Email"` prints `tags: personal email`, and `ls -c gmail` prints `code contains: gmail`.
- [x] 3.9 `Vault.FilterTags` (built early)
  - Do: return entries that have all the given tags.
  - Check: a test with three entries returns the right subset.
- [x] 3.10 Link `ls -c` and `ls -t` to the filters
  - Do: `-t` uses `FilterTags`; `-c` keeps entries whose code contains the text (ignoring case), with a table-driven test. Both together must both match.
  - Check: `ls -t email` shows only the email entries, `ls -c gmail` only the GMAIL codes.
- [x] 3.11 The "85d ago" helper
  - Do: turn a `time.Time` into text like `85d ago`, with a table-driven test.
  - Why: the raw time in `ls` is hard to read.
- [x] 3.12 Link it into `ls`
  - Check: `ls` shows `0d ago` for new entries.

## Step 4: Get (copy to the clipboard)

Goal: `pwvault gmail1` puts the password on the clipboard.

- [x] 4.1 `pwvault <code>` command
  - Do: any unknown first word is a code. Print `looking for gmail`.
  - Check: `pwvault gmail` prints it.
- [x] 4.2 `Find` (exact match, then partial)
  - Do: a table-driven test.
  - Why: `gmail` should find `GMAIL1` if it is the only match.
  - Check: the test table passes.
- [x] 4.3 Link `pwvault <code>` to `Find`
  - Do: print the matched code only, never the password.
  - Check: `pwvault gmail` prints `GMAIL1`.
- [x] 4.4 Several matches: list them and stop
  - Do: show every matching code, then exit with `type the full code`. No picker; the user types the code again.
  - Check: `pwvault gmail` with three matches lists them, and `pwvault gmail2` then finds one.
- [x] 4.5 The `Clipboard` interface, a fake for tests, and `clip.exe`
  - Why: tests must not need Windows, so a fake records what was copied.
  - Check: a test copies through the fake and reads it back.
- [x] 4.6 Link: `pwvault <code>` copies the password
  - Check: run it, paste into a text field.
- [x] 4.7 Clear the clipboard after a wait that blocks the terminal
  - Why: the simplest version of auto-clear, to prove the idea.
  - Check: after the wait, the clipboard is empty.

## Step 5: Safe to use (version 1)

Goal: nothing leaks from the clipboard, a wrong entry can be removed, and a bad save cannot destroy the vault.

- [ ] 5.1 Clear on Ctrl+C
  - Do: catch the interrupt signal during the wait and clear the clipboard before exiting. (Revisit when the clear becomes detached in step 6.)
  - Check: run `pwvault <code>`, press Ctrl+C, and the clipboard is empty.
- [ ] 5.2 `rm` command: asks `[y/N]`, deletes nothing yet
- [ ] 5.3 `Vault.Remove` and `ErrNotFound`, with a test
- [ ] 5.4 Link `rm` to `Remove`
- [ ] 5.5 Copy the old file to `backups/` before each save
  - Check: run `pwvault add` twice and see a file appear in `backups/`.
- [ ] 5.6 Keep only the last 10
  - Check: a test with 12 saves leaves 10, each opening with its own password. Then run `add` a few times and count the files.

(Why and Check lines for Steps 5 to 7 are written when we reach them, so they
match what you know by then.)

## Step 6: Detached clear

Goal: the prompt returns right away and the clipboard still clears.

- [ ] 6.1 Read the clipboard back; the blocking clear prints whether it still holds the password
- [ ] 6.2 Clearer logic: clear only if it still matches (tested with the fake)
- [ ] 6.3 Link the clearer into the blocking clear
- [ ] 6.4 The hidden `__clear` command: reads the password from stdin, prints `would clear`
- [ ] 6.5 Link `__clear` to the clearer and start it detached with `setsid`
- [ ] 6.6 `config.json` with the 30-second default
- [ ] 6.7 `--clear N`

## Step 7: Edit flow

- [ ] 7.1 `edit` command: arg splitting, prints the code and flags it got
- [ ] 7.2 `Vault.Update` (bumps `UpdatedAt`), with a test
- [ ] 7.3 Link `edit -n`, then `-t`, then `-p`
- [ ] 7.4 Interactive edit with no flags
- [ ] 7.5 `passwd` command: asks old and new password, prints `would change`
- [ ] 7.6 Link `passwd`: save the vault with the new password
- [ ] 7.7 The `-l` / `--login` flow (username, Enter, password)

---

## Done when (per step)

| Step | Done when |
| ---- | --------- |
| 0 | `go run .` prints "hello" in WSL |
| 1 | Entries save to a readable JSON file and load back, with tests passing |
| 2 | `pwvault init` creates a file that `cat` shows as unreadable |
| 3 | You can add 3 entries and list them filtered by tag |
| 4 | `pwvault gmail1` and a paste into the Gmail login work end to end |
| 5 | Ctrl+C empties the clipboard, `rm` deletes an entry, and a deliberately corrupted `vault.age` can be replaced by the latest backup and opened |
| 6 | The prompt returns instantly and the clipboard empties after the timeout, even if the terminal is closed early |
| 7 | `pwvault edit gmail1 -t "personal email" -p` changes only those fields and prints what changed |
