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

- [x] 5.1 Clear on Ctrl+C
  - Do: catch Ctrl+C (and a closed terminal) during the wait, stop waiting, and clear the clipboard before exiting. Revisit when the clear becomes detached in step 7.
  - Why: without it, pressing Ctrl+C leaves the password on the clipboard indefinitely.
  - Check: run `pwvault <code>`, press Ctrl+C, and the clipboard is empty.
- [x] 5.2 `rm` command: asks `[y/N]`, deletes nothing yet
  - Do: `pwvault rm <code>` finds the entry the same way `pwvault <code>` does (several matches: list them and stop). Then it asks `delete GMAIL1? [y/N]`. Only `y` or `yes` goes ahead; anything else, including just Enter, cancels. For now it prints `would delete GMAIL1` and changes nothing.
  - Why: delete is the first command that destroys data, so build the safety question before the delete itself.
  - Check: `rm gmail1` asks. `n` or Enter prints `cancelled`. `y` prints `would delete GMAIL1`. The vault file is unchanged either way.
- [x] 5.3 `Vault.Remove` and `ErrNotFound`, with a test
  - Do: `Remove(code)` deletes the entry whose code matches exactly, ignoring case, and returns `ErrNotFound` if there is none. `ErrNotFound` already exists (added with `FindOne`). Table-driven test: found, found with different case, not found, and the other entries are left alone.
  - Why: exact match only, so a partial code can never remove the wrong entry. `rm` uses `Find` to turn a partial code into the full one first.
  - Check: the test table passes.
- [x] 5.4 Link `rm` to `Remove`
  - Do: on `y`, call `Remove`, save the vault, and print `deleted GMAIL1`.
  - Check: `rm gmail1`, then `ls` no longer lists it. `cat ~/.pwvault/vault.age` is still noise. `rm nothere` prints `no entry matches "nothere"`.
- [x] 5.5 Copy the old file to `backups/` before each save
  - Do: in `Save`, before the new file replaces the old one, copy the current `vault.age` into `backups/` as `vault-<time>.age` (file `0600`, folder `0700`). Do nothing on the very first save, when there is no old file.
  - Why: a bad save or a mistaken `rm` would otherwise destroy the only copy.
  - Check: run `pwvault add` twice and see a file appear in `backups/`.
- [x] 5.6 Keep only the last 10
  - Do: after copying, list `backups/`, sort by name (the time is in the name, so oldest sorts first), and delete all but the newest 10.
  - Why: without a limit, `backups/` grows with every save.
  - Check: a test with 12 saves leaves 10, each opening with its own password. Then run `add` a few times and count the files.

## Step 6: Edit flow

Goal: change or fix an entry, change the master password, and use the username-first login flow.

- [x] 6.1 `edit` command: arg splitting, prints the code and flags it got
  - Do: `pwvault edit <code> [-p] [-n "notes"] [-t "tags"]`, with the flags before or after the code. Go's `flag` package stops reading flags at the first word that is not a flag, so first write a small helper that splits the code from the flags, and test it with the flags before and after the code. `-l` reuses it in step 6.7. Use `fs.Visit` to learn which flags were actually given, so `-t ""` means clear the tags and leaving `-t` out means leave them alone. Print what it got and change nothing.
  - Why: the flag rules are the tricky part, so get them right before anything is saved.
  - Check: `edit gmail1 -t "a b" -p` prints the code, `tags: a b` and `password: yes`. `edit gmail1 -t ""` prints `tags: (cleared)`. `edit gmail1` with no flags prints that it has none.
- [x] 6.2 `Vault.Update` (bumps `UpdatedAt`), with a test
  - Do: `Update(code, fn func(*Entry)) error` finds the entry by exact code (ignoring case), runs `fn` on it, and sets `UpdatedAt`. It returns `ErrNotFound` if there is no such code, and `ErrDuplicateCode` if `fn` changed the code to one that already exists. Table-driven test.
  - Why: like `Add` and `Remove`, the rules for changing an entry belong in `vault`, not in `main`.
  - Check: the test table passes: a field changes, `UpdatedAt` moves forward, other entries are untouched, and the error cases return the right errors.
- [x] 6.3 Link `edit -n`, then `-t`, then `-p`
  - Do: one flag at a time. `-n` sets the notes. `-t` runs the text through `ParseTags`. `-p` asks for the new password with the hidden prompt, and it is never an argument. Save, then print `updated GMAIL1: notes, tags, password`, listing only what changed.
  - Check: after each flag, `ls` shows the change. The password change shows up when you run `pwvault gmail1` and paste.
- [x] 6.4 Interactive edit with no flags
  - Do: `pwvault edit gmail1` asks for each field in turn and shows the current value. Enter keeps it. The password prompt is hidden, and Enter keeps the current password.
  - Why: for when you want to change several things and don't want to remember the flags.
  - Check: press Enter on every question and nothing changes. Change one field and only that one changes.
- [x] 6.5 `passwd` command: asks old and new password, prints `would change`
  - Do: `pwvault passwd` asks for the old master password, then the new one twice. It prints `would change` and saves nothing.
  - Why: this command re-encrypts the whole vault, so the prompts come first, before anything risky.
  - Check: a wrong old password gives `wrong password`. Two different new passwords are refused. An empty new password is refused.
- [x] 6.6 Link `passwd`: save the vault with the new password
  - Do: load with the old password, save with the new one. Old backups stay encrypted with the old password, so the message says so.
  - Check: the old password is now refused, the new one works, and `cat ~/.pwvault/vault.age` is still noise.
- [x] 6.7 The `-l` / `--login` flow (username, Enter, password)
  - Do: `pwvault <code> -l` copies the username and prints `username copied, press Enter for the password`. When you press Enter it copies the password and starts the clear (the blocking one for now; step 7 makes it detached). If Enter never comes, give up after a few minutes and clear the clipboard.
  - Why: login pages that ask for the username first need two pastes.
  - Check: run it, paste the username, press Enter, paste the password. The clipboard clears after the wait.

## Step 7: Detached clear

Goal: the prompt returns right away and the clipboard still clears.

- [x] 7.1 Read the clipboard back; the blocking clear prints whether it still holds the password
  - Do: add `Read() (string, error)` to `Clipboard`. The real one runs the read side of the tool in use: `wl-paste -n`, `xclip -selection clipboard -o`, `xsel --clipboard --output`, or `powershell.exe -NoProfile -Command Get-Clipboard` on WSL. Trim the trailing newline that PowerShell adds. The fake returns what it holds. After the wait, print `still holds the password` or `changed`, then clear as before. Never print the password itself.
  - Why: before clearing, you need to know if the clipboard still holds the password. If you copied something else since, wiping it would be a surprise.
  - Check: copy, wait, and it prints `still holds the password`. Copy something else during the wait and it prints `changed`.
- [x] 7.2 Keep passwords out of Windows clipboard history
  - Do: on Windows and WSL, copy with a fixed PowerShell script instead of `clip.exe`. It marks the text with `CanIncludeInClipboardHistory = 0`, `CanUploadToCloudClipboard = 0` and `ExcludeClipboardContentFromMonitorProcessing`. The password still goes in on stdin. Clearing really empties the clipboard instead of copying empty text.
  - Why: Win+V clipboard history kept every password copied with `clip.exe`, even after the clear.
  - Check: copy a fake password. Ctrl+V pastes it, but Win+V does not list it. After the clear, no blank entry appears in Win+V either.
- [x] 7.3 Native Windows clipboard (no PowerShell)
  - Do: move the clipboard code into its own package, `internal/clipboard`. In `clipboard_windows.go` (Go builds it only for Windows), copy with the clipboard functions in `user32.dll` (`OpenClipboard`, `EmptyClipboard`, `SetClipboardData`), called through Go's `syscall` package. Set the same three history markers as 7.2. Read back with `GetClipboardData`. On Windows `clipboard.New` returns this one; WSL and Linux keep the programs from 7.2.
  - Why: starting PowerShell takes about 3 seconds. The Windows `.exe` can call the clipboard directly, which is almost instant.
  - Check: on Windows, `pwvault gmail1` copies in well under a second. Ctrl+V pastes it, Win+V does not list it, and the clear empties it. `go test ./...` still passes in WSL.
- [x] 7.4 Clearer logic: clear only if it still matches (tested with the fake)
  - Do: `clipboard.ClearIfUnchanged(c, password)` reads the clipboard and clears it only if it equals the password, or if the read fails. Table-driven test with the fake: still the password (cleared), something else (left alone), empty (left alone), read fails (cleared).
  - Why: this is the rule that matters most, and it is easy to get wrong, so it gets its own function and tests.
  - Check: the test table passes.
- [x] 7.5 Link the clearer into the blocking clear
  - Do: `WaitAndClear` ends with `ClearIfUnchanged` instead of clearing blindly.
  - Check: copy a password, copy other text during the wait, and the other text is still there afterwards. Without that, the password is gone.
- [x] 7.6 The hidden `__clear` command: reads the password from stdin, prints `would clear`
  - Do: `pwvault __clear <seconds>` reads the password from stdin (not an argument), waits, then prints `would clear`. It is not in the usage message.
  - Why: this is the program that will keep running after the terminal returns. Build it on its own first. The password comes in over stdin so it never shows in `ps`.
  - Check: `printf 'fake' | pwvault __clear 2` prints `would clear` after 2 seconds.
- [x] 7.7 Link `__clear` to the clearer and start it detached with `setsid`
  - Do: after copying, `pwvault` runs itself with `exec.Command(os.Executable(), "__clear", seconds)`, writes the password to its stdin, sets `SysProcAttr{Setsid: true}` so it survives the terminal closing, and exits. On Windows there is no `setsid`: it uses `CreationFlags: DETACHED_PROCESS` instead. This lives in its own package, `internal/detach`, one file per system like `internal/clipboard`. `__clear` calls `clipboard.ClearIfUnchanged`. The `-l` flow from 6.7 hands off the same way. The Ctrl+C handler from 5.1 stays for the `-l` wait and for the fallback: if the clearer cannot start, `pwvault` waits and clears in the foreground as before.
  - Why: the prompt comes back immediately, and the clipboard still clears.
  - Check: `pwvault <code>` returns the prompt at once. After the wait the clipboard is empty. Close the terminal right after copying and it still empties.
- [x] 7.8 `config.json` with the 30-second default
  - Do: `~/.pwvault/config.json` holds `{"clear_seconds": 30}`, loaded into a struct. A missing file gives the default of 30. A file that is broken, or a value of zero or less, is an error. Tests: default, value from the file, bad value.
  - Why: the wait time is a setting, not something to recompile for. It replaces the `clearAfter` constant.
  - Check: set it to 5, run `pwvault <code>`, and the clipboard clears after 5 seconds.
  - Also: the same file sets `login_seconds` (180, the `-l` wait) and `max_backups` (10, passed to `vault.Save`). A missing key keeps its default.
- [x] 7.9 `--clear N` (dropped)
  - Decided: no `--clear N` and no `--login N`. `clear_seconds` and `login_seconds` in `config.json` are enough.

## Step 8: Install by double-click (Windows)

Goal: a Windows user downloads `pwvault.exe`, double-clicks it, and `pwvault` works in any new terminal. No admin rights, no setup.exe.

- [ ] 8.1 The `internal/install` package: copy the program into its folder
  - Do: `install.Copy(dir)` copies the running program (`os.Executable`) into `dir`, creating the folder, and returns the new path. Write to a temp file, then rename, like the vault save. If a `pwvault.exe` is already there, rename it to `pwvault.exe.old` first: Windows allows renaming a running program but not overwriting it (a background `__clear` may be running). Delete a leftover `.old` when it can. Tests use `t.TempDir()`.
  - Why: the copy is the same on every system and can be tested in WSL.
  - Check: the tests pass, and copying twice over the same folder works.
- [ ] 8.2 PATH text: add and remove a folder
  - Do: pure functions `addToPath(path, dir)` and `removeFromPath(path, dir)` on the `;`-separated text. Case does not matter, a trailing `\` does not matter, nothing is added twice, and other entries stay as they are. Table-driven tests.
  - Why: this is the part that is easy to get wrong and can break a user's PATH, so it gets its own tests before it touches the registry.
  - Check: the test table passes.
- [ ] 8.3 Read and write the user's PATH on Windows
  - Do: in `install_windows.go`, read and write `HKEY_CURRENT_USER\Environment\Path` with `golang.org/x/sys/windows/registry` (keep its type, `REG_EXPAND_SZ`), then send `WM_SETTINGCHANGE` with `"Environment"` so new terminals see the change. `install_linux.go` puts the program in `~/.local/bin` and does not touch PATH; `install_other.go` returns not supported.
  - Why: the user PATH lives in the registry; no admin rights are needed for it.
  - Check: on Windows, after the change, a new PowerShell window finds `pwvault`.
- [ ] 8.4 `pwvault install` and `pwvault uninstall`
  - Do: `install` copies to `%LOCALAPPDATA%\pwvault` (Linux: `~/.local/bin`) and adds it to PATH. `uninstall` removes the PATH entry and the program; it never touches `~/.pwvault` (that is `reset`). A running program cannot delete itself on Windows, so `uninstall` renames it to `.old` and the folder is cleaned up by the next install, or the user deletes it. Both print what they did.
  - Check: on Windows, `install` then a new terminal finds `pwvault`; `uninstall` then a new terminal does not.
- [ ] 8.5 Double-click starts the install
  - Do: on Windows, with no arguments, check whether pwvault has a console of its own (`GetConsoleProcessList` returns 1: started from Explorer, not a terminal). If so, run `install`, print the result, and wait for Enter so the window does not close at once. From a terminal, no arguments still prints `missing command`.
  - Why: this is what a Windows user expects from a downloaded `.exe`.
  - Check: double-click the downloaded `pwvault.exe`: it says it is installed and waits. A new terminal finds `pwvault`. Double-click a newer version and it replaces the old one.
- [ ] 8.6 Docs and release
  - Do: README Install section: "download `pwvault.exe`, double-click it". Decide whether the release also offers the Windows `.exe` on its own, not only inside the zip. Add `golang.org/x/sys` to the dependency list in CLAUDE.md and the plan, and `internal/install` to the packages. Release `v0.2.0`.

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
| 6 | `pwvault edit gmail1 -t "personal email" -p` changes only those fields and prints what changed |
| 7 | The prompt returns instantly and the clipboard empties after the timeout, even if the terminal is closed early |
| 8 | Double-clicking the downloaded `pwvault.exe` installs it, and `pwvault` works in a new terminal |
