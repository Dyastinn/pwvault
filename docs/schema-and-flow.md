# pwvault: What Is Stored, and How Each Command Works

`pwvault` copies a saved password to your clipboard from a short code.
Type `pwvault gmail1`, enter your master password, paste.

It runs on Linux (including WSL) and Windows. On Windows, `~` below means `%USERPROFILE%` (for example `C:\Users\you`).

---

## 1. What is stored

There is no database. Everything lives in one encrypted file:

```
~/.pwvault/vault.age
```

`cat` on that file shows noise. pwvault opens it in memory, uses it, and never writes a readable copy to disk.

```
  vault.age            master password            Vault              Entries
  (encrypted,    ---------------------->    (in memory only)  ---->  (0 or more)
   on disk)           age + scrypt
```

### One entry

This is what you see:

```
GMAIL1
  Username:  jane
  Password:  ************ (never printed, only copied)
  Notes:     Main email
  Tags:      personal, email
  Created:   2026-12-01
  Updated:   2026-12-01
```

Each entry has eight fields:

| Field       | Filled by | Rules                                                                 |
| ----------- | --------- | --------------------------------------------------------------------- |
| `ID`        | pwvault   | Unique id (UUID v7: time, then random). Never shown, never typed.     |
| `Code`      | you       | Your speed-dial key, like `GMAIL1`. Required, unique, kept as typed.  |
| `Username`  | you       | Optional.                                                             |
| `Password`  | you       | Required. Copied to the clipboard, never printed.                     |
| `Notes`     | you       | Optional free text.                                                   |
| `Tags`      | you       | Optional labels for filtering. See "Tag rules" below.                 |
| `CreatedAt` | pwvault   | Set once, when the entry is added.                                    |
| `UpdatedAt` | pwvault   | Refreshed on every edit. `ls` shows it as "85d ago".                  |

### As saved (before encryption)

```json
{
  "Entries": [
    {
      "ID": "0193a1b2-8a3d-7b57-9e0a-2d4f7c1a9b11",
      "Code": "GMAIL1",
      "Username": "jane",
      "Password": "correct horse battery staple",
      "Notes": "Main email",
      "Tags": ["personal", "email"],
      "CreatedAt": "2026-12-01T10:12:00Z",
      "UpdatedAt": "2026-12-01T10:12:00Z"
    }
  ]
}
```

The saved key names match the Go field names exactly. Renaming a field later would stop old vaults and backups from loading.

### Other files

| File                     | Holds                                                        | Encrypted |
| ------------------------ | ------------------------------------------------------------ | --------- |
| `~/.pwvault/vault.age`   | All entries                                                  | yes       |
| `~/.pwvault/config.json` | Settings (optional, see below)                               | no        |
| `~/.pwvault/backups/`    | The last copies of `vault.age`, one per save (10 by default) | yes       |

The vault file is readable only by you (`0600`), and so is the folder (`0700`).

### Settings: `config.json`

Optional. Leave out any key to keep its default.

| Key             | Default | What it sets                                                 |
| --------------- | ------- | ------------------------------------------------------------ |
| `clear_seconds` | 30      | How long the password stays on the clipboard.                |
| `login_seconds` | 180     | How long `-l` waits for Enter before it clears the username. |
| `max_backups`   | 10      | How many backups of the vault are kept.                      |

```json
{"clear_seconds": 10, "login_seconds": 60, "max_backups": 5}
```

A value of 0 or less, a broken file, or an unknown key is an error, shown before the master password is asked.

### The program itself

Installed apart from the data, by `go install` or `pwvault install`:

- Windows: `%LOCALAPPDATA%\Programs\pwvault\pwvault.exe`, added to your user PATH.
- Linux: `~/.local/bin/pwvault`.

`pwvault uninstall` asks both questions first, so stopping halfway changes nothing:

1. `uninstall pwvault from <folder>? [y/N]:`. Anything but `y` stops with `uninstall cancelled`.
2. Only if a vault exists: `also delete your vault and all its backups in ~/.pwvault? [y/N]:`. No typed phrase here: you already said yes twice.

Then it takes the folder off the PATH and deletes the program. With `y` to the vault it prints `deleted your vault and its backups from ...`; otherwise `your vault was not touched: ...`.

---

## 2. Rules

### Code rules

- `GMAIL1` and `gmail1` are the same code, so you cannot add both.
- Stored as you typed it.
- There is no separate name field. Make the code descriptive, or use notes.

### Tag rules

- Typed as one quoted string: `"Personal Email"` is saved as `personal`, `email`.
- Lowercased, duplicates removed, no spaces inside a tag (use `remote-desktop`).
- A tag may hold only letters, digits, `-` and `_`. Anything else (commas, `#`, `/`) is rejected with an error naming the tag.
- Filtering is AND: one tag shows every entry with it, more tags narrow the list.
- `-t ""` clears all tags.

### How a code is looked up

Anywhere a command takes a code, pwvault tries these in order and stops at the first that matches:

1. **Exact code.** `gmail1` finds `GMAIL1`, ignoring case.
2. **Partial match on the code.** `gmail` finds `GMAIL1`, `GMAIL2`, `GMAIL3`.
   - One match: use it.
   - Several matches: list them and stop. Type the full code to pick one.
   - No match: `no entry matches "gmal"`, nothing is copied.

```
$ pwvault gmail
Master password:
several entries match "gmail": GMAIL1, GMAIL2, GMAIL3 (type the full code)
```

---

## 3. Unlock (every command that opens the vault starts here)

pwvault asks for the master password every time and keeps nothing between runs.

```
START
  |
  v
Is config.json valid (or missing)?
  |-- no  --> error naming the problem                     (stop)
  v yes
Does vault.age exist?
  |-- no  --> "no vault found: run `pwvault init` first"   (stop)
  v yes
Ask for the master password (typing hidden)
  |
  v
Decrypt in memory
  |-- wrong password --> "decrypt vault: wrong password"   (stop, nothing copied)
  |-- damaged file   --> "decrypt vault: ..."              (stop, file untouched)
  v ok
Run the command
  |
  v
Did the command change the vault?
  |-- no  --> done
  v yes
Save: back up the old file -> write a temp file -> swap it in
  |
  v
done
```

The swap step means a crash mid-save cannot damage the old vault.

---

## 4. Daily use: `pwvault gmail1`

```
Unlock
  |
  v
Find the entry (exact, then partial, then the list of matches)
  |-- no match --> "no entry matches ..."   (stop, nothing copied)
  v
Copy the password to the clipboard
  |-- no clipboard program --> error        (the password is never printed instead)
  v
Show:  copied password of GMAIL1 (user: jane), clearing in 30s
  |
  v
The prompt returns right away.
A background process (survives closing the terminal) waits 30 seconds.
  |
  v
Is the clipboard still your password?
  |-- yes --> clear it
  |-- no  --> leave it alone (you copied something else)
```

- Change the wait with `clear_seconds` in `config.json`. There is no per-command flag.
- On Windows, copied passwords are kept out of Win+V clipboard history and cloud sync.
- If the background process cannot start, pwvault waits and clears in the terminal instead. Ctrl+C then clears at once.

### Username first: `pwvault gmail1 -l` or `--login`

For login forms where you paste the username, then the password.

```
1. Username is copied              --> paste it into the login form
2. Come back, press Enter          --> pwvault waits up to 3 minutes (login_seconds).
                                       Ctrl+C or no Enter in time: the username is
                                       cleared and the password is never copied.
3. Password is copied              --> same timed clear as above
```

An entry with no username gives `GMAIL1 has no username`.

---

## 5. Other commands

| Command                          | What happens                                                                                          | Changes vault? |
| -------------------------------- | ----------------------------------------------------------------------------------------------------- | -------------- |
| `pwvault init`                   | Asks for a new master password twice and creates the vault. Refuses if one exists.                    | creates it     |
| `pwvault add`                    | Asks for code, username, password, notes, tags. A code that already exists (any case) is asked again. | yes |
| `pwvault import <file.json>`     | Adds every entry in the file, or none (see "Import file" below). Checks the file before asking for the master password. | yes |
| `pwvault ls [-c text] [-t tags]` | Table of code, username, notes, tags, last updated. `-c`: code contains the text. `-t`: has all the tags. Never shows passwords. | no |
| `pwvault edit <code> [flags]`    | Changes the fields you name. With no flags, walks through every field; Enter keeps the current value. | yes            |
| `pwvault rm <code>`              | Asks `delete GMAIL2? [y/N]:`. Only `y` deletes.                                                       | yes            |
| `pwvault passwd`                 | Asks for the current master password, then the new one twice, then re-encrypts the file. Older backups keep the old password. | re-encrypts |
| `pwvault reset`                  | Shows the vault and backups it will delete, asks you to type `I CONFIRM TO DELETE THE VAULT`. No master password needed. | deletes it |
| `pwvault install`                | Copies the program to its folder and puts it on the PATH (see "The program itself").                  | no             |
| `pwvault uninstall`              | Asks to confirm and whether to delete the vault, then takes it off the PATH and deletes the program (see "The program itself"). | only if you say y |
| `pwvault help`                   | Shows the usage (also `-h`, `--help`). No master password needed.                                      | no             |

### Edit flags

| You type    | Effect                                                                                                |
| ----------- | ----------------------------------------------------------------------------------------------------- |
| `-p`        | Asks for a new password twice. It is never a command-line argument, so it stays out of shell history. |
| `-n "text"` | Replaces the notes. `-n ""` clears them.                                                              |
| `-t "a b"`  | Replaces all tags. `-t ""` clears them.                                                               |
| no `-t`     | Tags stay as they are.                                                                                |

Flags and the code can come in any order, and produce one save with one "updated" time.
Short flags cannot be joined: write `-p -t`, not `-pt`.

Example:

```
$ pwvault edit gmail1 -t "personal email" -n "Main email" -p
Master password:
New password for GMAIL1:
Repeat password:
updated GMAIL1: password, notes, tags
```

### Import file

A JSON list. Every entry has exactly these five keys, in any order; a value with nothing in it is `""` (or `[]` for `Tags`):

```json
[
  {"Code": "GMAIL1", "Username": "jane", "Password": "…", "Notes": "Main email", "Tags": ["personal", "email"]},
  {"Code": "FB1", "Username": "", "Password": "…", "Notes": "", "Tags": []}
]
```

| Problem                                              | Message (nothing is imported)                       |
| ---------------------------------------------------- | --------------------------------------------------- |
| Not a JSON list, wrong type, unknown key like `Pasword` | `not a JSON list of entries: ...`                |
| A key missing, or `null`                             | `entry 2: missing Notes, Tags (use "" or [] ...)`   |
| A tag with a space, or a bad character               | `entry 1 (FB1): tag "work sap" has a space ...`     |
| Empty `Code` or `Password`                           | `entry 3: code is required`                         |
| Code already in the vault, or twice in the file      | `entry 2: add "gmail1": duplicate code`             |

When the file itself is wrong (every row but the last two), the message ends with an example of the right format.

On success: `imported 2 entries: GMAIL1, FB1`, then a reminder that the file still holds the passwords in plain text. The import is one save, so one backup.

---

## 6. When things go wrong

| Situation                  | What happens                                                                                          |
| -------------------------- | ----------------------------------------------------------------------------------------------------- |
| Wrong master password      | Says so, exits with an error, copies nothing.                                                         |
| No vault yet               | Tells you to run `pwvault init`.                                                                      |
| Vault file damaged         | Says it cannot decrypt it and leaves the file alone.                                                  |
| Crash during a save        | The old vault is untouched; the new one is swapped in only once fully written.                        |
| Bad save or corruption     | Copy the newest file from `backups/` over `vault.age`. A backup opens with the master password you had when it was made. |
| Lost laptop                | Backups are on the same disk and will not help. Copy `vault.age` elsewhere now and then. It is encrypted, so a USB stick or OneDrive is fine. |
| Forgot the master password | No recovery, by design.                                                                               |

**Tip:** every lookup asks for the master password, which tempts a short one.
Use a passphrase of 4 or 5 random words instead. It is quick to type and hard to guess if someone gets the file.

---

## 7. For the code (reference)

The `vault` package returns these errors; `main` turns them into the messages above.

| Error              | Meaning                                     |
| ------------------ | ------------------------------------------- |
| `ErrNotFound`      | No entry matches the code                   |
| `ErrDuplicateCode` | Code already exists (any case)              |
| `ErrWrongPassword` | Decrypt failed: wrong master password       |
| `ErrNoVault`       | `vault.age` does not exist                  |
| `*AmbiguousError`  | Several entries match; it lists their codes |

| Method             | Returns                                | Errors                            |
| ------------------ | -------------------------------------- | --------------------------------- |
| `Find(query)`      | Exact code alone, else partial matches | none (empty list = no match)      |
| `FindOne(query)`   | The one entry `Find` gives             | `ErrNotFound`, `*AmbiguousError`  |
| `FilterCode(text)` | Entries whose code contains the text   | none                              |
| `FilterTags(tags)` | Entries that have all the tags         | none                              |
| `Add(entry)`       | error                                  | `ErrDuplicateCode`                |
| `AddAll(entries)`  | error; adds every entry or none        | all problems joined (`ErrDuplicateCode` among them) |
| `Update(code, fn)` | error                                  | `ErrNotFound`, `ErrDuplicateCode` |
| `Remove(code)`     | error                                  | `ErrNotFound`                     |

`Add` sets `ID`, `CreatedAt` and `UpdatedAt`. `Update` bumps `UpdatedAt`. Callers never set those fields.

The code is in five packages: `main` (commands and messages), `internal/vault` (entries and the encrypted file), `internal/clipboard` (one file per system), `internal/detach` (starts the background clearer) and `internal/install` (`pwvault install`).
