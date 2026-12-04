# pwvault: What Is Stored, and How Each Command Works

`pwvault` copies a saved password to your clipboard from a short code.
Type `pwvault gmail1`, enter your master password, paste.

Based on `pwvault — Plan.md`.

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

### The Vault

| Field     | What it is                                                              |
| --------- | ----------------------------------------------------------------------- |
| `Version` | Format number, starts at 1. Lets old vaults be upgraded if this changes. |
| `Entries` | The list of saved accounts.                                             |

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

| Field       | Filled by | Rules                                                                                   |
| ----------- | --------- | --------------------------------------------------------------------------------------- |
| `ID`        | pwvault   | Unique id (UUID v7: time, then random). Never shown, never typed.                       |
| `Code`      | you       | Your speed-dial key, like `GMAIL1`. Required, unique, kept exactly as typed.             |
| `Username`  | you       | Optional.                                                                               |
| `Password`  | you       | Required. Copied to the clipboard, never printed.                                       |
| `Notes`     | you       | Optional free text.                                                                     |
| `Tags`      | you       | Optional labels for filtering. See "Tag rules" below.                                   |
| `CreatedAt` | pwvault   | Set once, when the entry is added.                                                      |
| `UpdatedAt` | pwvault   | Refreshed on every edit. `ls` shows it as "85d ago".                                    |

### As saved (before encryption)

```json
{
  "Version": 1,
  "Entries": [
    {
      "ID": "6f1c2b0e-8a3d-4b57-9e0a-2d4f7c1a9b11",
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

| File                          | Holds                                          | Encrypted |
| ----------------------------- | ---------------------------------------------- | --------- |
| `~/.pwvault/vault.age`        | All entries                                    | yes       |
| `~/.pwvault/config.json`      | Settings, e.g. `{"clear_seconds": 30}`         | no (no secrets) |
| `~/.pwvault/backups/`         | Last 10 copies of `vault.age`, one per save    | yes       |

---

## 2. Rules

### Code rules

- `GMAIL1` and `gmail1` are the same code, so you cannot add both.
- Stored as you typed it.
- Permanent. There is no renumbering.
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
   - Several matches: show a numbered list and ask which one.
   - No match: `no entry matches "gmal"`, nothing is copied.

```
$ pwvault gmail
Master password: ********
  1) GMAIL1  jane    [personal, email]
  2) GMAIL2  jane    [personal, email]
  3) GMAIL3  jane_w  [personal, email]
Pick: 2
```

---

## 3. Unlock (every command starts here)

pwvault asks for the master password every time and keeps nothing between runs.

```
START
  |
  v
Does vault.age exist?
  |-- no  --> "no vault found, run: pwvault init"       (stop)
  v yes
Ask for master password (typing hidden)
  |
  v
Decrypt in memory
  |-- wrong password --> "wrong master password"        (stop, nothing copied)
  |-- damaged file   --> "vault unreadable"             (stop, file untouched)
  v ok
Run the command
  |
  v
Did the command change the vault?
  |-- no  --> done
  v yes
Save: back up old file -> write temp file -> swap it in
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
Find the entry (exact, then partial, then the picker)
  |-- no match --> "no entry matches ..."   (stop, nothing copied)
  v
Copy the password with clip.exe
  |-- clip.exe missing --> error            (the password is never printed instead)
  v
Show:  GMAIL1
         Username: jane
         Password: copied (clears in 30s)
  |
  v
Prompt returns right away.
A background process (survives closing the terminal) waits 30 seconds.
  |
  v
Is the clipboard still your password?
  |-- yes --> clear it
  |-- no  --> leave it alone (you copied something else)
```

**Change the timer:**
- Always: set `clear_seconds` in `config.json`.
- One command: `pwvault gmail1 --clear 10`.
- Ctrl+C after copying also clears the clipboard before exiting.

### Username first: `pwvault gmail1 -l` or `--login`

For login forms where you paste the username, then the password.

```
1. Username is copied              --> paste it into the login form
2. Come back, press Enter          --> pwvault waits (gives up after a few
                                       minutes; only the username was copied)
3. Password is copied              --> same 30-second timed clear as above
```

---

## 5. Other commands

| Command                              | What happens                                                                                        | Changes vault? |
| ------------------------------------ | --------------------------------------------------------------------------------------------------- | -------------- |
| `pwvault init`                       | Asks for a new master password twice and creates the vault. Refuses if one exists.                  | creates it     |
| `pwvault reset`                      | Shows the vault and backups it will delete, asks you to type `I CONFIRM TO DELETE THE VAULT`. No master password needed.   | deletes it     |
| `pwvault add`                        | Asks for code, username, password, notes, tags. A code that already exists (any case) is asked again. | yes          |
| `pwvault ls [-c "code"] [-t "tags"]` | Table of code, username, notes, tags, last updated. -c: code contains the text. -t: has all the tags. Never shows passwords.     | no             |
| `pwvault show <code>`                | Every field except the password.                                                                    | no             |
| `pwvault edit <code> [flags]`        | Changes the fields you name. With no flags, walks through every field; Enter keeps the current value. | yes          |
| `pwvault rm <code>`                  | Asks `Delete GMAIL2 (jane)? [y/N]`. Only `y` deletes.                                              | yes            |
| `pwvault passwd`                     | Asks for current and new master password, then re-encrypts the file.                                | re-encrypts    |

### Edit flags

| You type      | Effect                                                                                       |
| ------------- | -------------------------------------------------------------------------------------------- |
| `-p`          | Prompts for a new password. It is never a command-line argument, so it stays out of shell history. |
| `-n "text"`   | Replaces the notes.                                                                          |
| `-t "a b"`    | Replaces all tags.                                                                           |
| `-t ""`       | Clears all tags.                                                                             |
| no `-t`       | Tags stay as they are.                                                                       |

Flags combine in any order and produce one save with one "updated" time.
Short flags cannot be joined: write `-p -t`, not `-pt`.

Example:

```
$ pwvault edit gmail1 -t "personal email" -n "Main email" -p
Master password: ********
New password: ********
Updated GMAIL1: password, notes, tags
```

---

## 6. When things go wrong

| Situation                     | What happens                                                                                           |
| ----------------------------- | ------------------------------------------------------------------------------------------------------ |
| Wrong master password         | Says so, exits with an error, copies nothing.                                                          |
| No vault yet                  | Tells you to run `pwvault init`.                                                                       |
| Vault file damaged            | Says `vault unreadable` and leaves the file alone.                                                     |
| Crash during a save           | Old vault is untouched; the new one is swapped in only once fully written.                             |
| Bad save or corruption        | Copy the newest file from `backups/` over `vault.age`. A backup opens with the master password you had when it was made. |
| Lost laptop                   | Backups are on the same disk and will not help. Copy `vault.age` elsewhere now and then. It is encrypted, so a USB stick or OneDrive is fine. |
| Forgot the master password    | No recovery, by design.                                                                                |

**Tip:** every lookup asks for the master password, which tempts a short one.
Use a passphrase of 4 or 5 random words instead. It is quick to type and hard to guess if someone gets the file.

**Known limit:** if Windows clipboard history (Win+V) is on, a copied password stays in that history after the timed clear.

---

## 7. For the code (reference)

These are the sentinel errors and operations the `vault` package provides. The CLI turns them into the messages above.

| Error              | Meaning                              |
| ------------------ | ------------------------------------ |
| `ErrNotFound`      | No entry with that code              |
| `ErrDuplicateCode` | Code already exists (any case)       |
| `ErrWrongPassword` | Decrypt failed                       |
| `ErrNoVault`       | `vault.age` does not exist           |

| Method                | Returns                                          | Errors                                  |
| --------------------- | ------------------------------------------------ | --------------------------------------- |
| `Find(query)`         | Exact code alone, else partial matches           | none (empty list = no match)            |
| `Add(entry)`          | error                                            | `ErrDuplicateCode`                      |
| `Update(code, fn)`    | error                                            | `ErrNotFound`, `ErrDuplicateCode`       |
| `Remove(code)`        | error                                            | `ErrNotFound`                           |
| `FilterTags(tags)`    | Entries that have all the tags                   | none                                    |

`Add` sets `ID`, `CreatedAt` and `UpdatedAt`. `Update` bumps `UpdatedAt`. Callers never set those fields.
