# pwvault

A small command-line password vault written in Go. It copies a saved password to the clipboard from a short code: `pwvault gmail1`, then paste.

**This is a personal project. I built it to learn Go, and I use it for my own passwords.**

No security expert has reviewed the code for flaws, and I am the only person who maintains it. You are welcome to use it, but only at your own risk. If you need a password manager you can depend on, use a well-reviewed one.

## Contents

- [How it works](#how-it-works)
- [Supported systems](#supported-systems)
- [Install](#install)
- [Build](#build)
- [Getting started](#getting-started)
- [Usage](#usage)
- [Docs](#docs)
- [Settings](#settings)
- [Status](#status)

## How it works

- Entries are stored in one file, `~/.pwvault/vault.age`, encrypted with [age](https://github.com/FiloSottile/age) using a master password.
- The master password is asked on every command. Nothing is kept between runs.
- The copied password is cleared from the clipboard after 30 seconds (see [Settings](#settings)) by a background process, so the terminal is free right away. If you copied something else in the meantime, it is left alone.
- Every save keeps a copy of the previous vault in `~/.pwvault/backups/`, up to the last 10 (see [Settings](#settings)).
- On Windows, copied passwords are kept out of Win+V clipboard history and cloud sync.

## Supported systems

| System | Status |
| --- | --- |
| Linux | Supported. Tested on Fedora with GNOME (Wayland). Needs `wl-copy` (Wayland), or `xclip` or `xsel` (X11). On Fedora: `sudo dnf install wl-clipboard`. |
| Windows | Supported, as the Windows `.exe` (copies directly) or inside WSL (copies through PowerShell, slower). |
| macOS | Not supported. There is no macOS build, and the clipboard code does not use `pbcopy`. |

On Linux, copied passwords are not marked as secret, and this has not been tested with a clipboard history tool. GNOME has no clipboard history unless you add an extension such as Clipboard Indicator or GPaste; KDE's Klipper does keep one, so it could save copied passwords.

On Windows the vault is `%USERPROFILE%\.pwvault\vault.age`. Inside WSL it is the Linux one, `~/.pwvault/vault.age`. They are separate files.

## Install

Two ways: with Go, or by downloading the program and running `pwvault install`.

**With Go** (any system, if you already have Go):

```
go install github.com/Dyastinn/pwvault@latest
```

This builds the newest release into `~/go/bin` (on Windows `%USERPROFILE%\go\bin`). Make sure that folder is on your `PATH`.

**From a download:** get the archive for your system from the [Releases](https://github.com/Dyastinn/pwvault/releases) page (most PCs need `amd64`; `arm64` only on ARM machines), unpack it, and run `install` from that folder:

```powershell
.\pwvault.exe install        # Windows (PowerShell): copies it to %LOCALAPPDATA%\Programs\pwvault and adds that to your PATH
```

```bash
./pwvault install            # Linux: copies it to ~/.local/bin
```

Open a new terminal and run `pwvault init` to create your vault (`pwvault help` shows all commands). No admin rights are needed. To update, run `install` from the newer download.

Windows may warn that the publisher is unknown, because the program is not signed: choose **More info**, then **Run anyway**.

**Linux** also needs a clipboard program: `sudo dnf install wl-clipboard` on Fedora, or `xclip` / `xsel` on X11.

**Uninstall:** `pwvault uninstall` asks `uninstall pwvault from ...? [y/N]`, then, if you have a vault in `~/.pwvault`, whether to delete it and its backups too (`y` deletes it, anything else keeps it). Then it takes pwvault off the PATH and deletes the program. For a `go install` copy, delete it from `~/go/bin` yourself.

## Build

To build it yourself instead, you need Go, and on Linux one of the clipboard programs above.

```
make build        # format, vet, and compile to bin/pwvault
make check        # format, vet, and run the tests
```

Then run `./bin/pwvault install` to put it on your `PATH`, or run it from the repo with `go run . <command>`.

## Getting started

```
pwvault init              # 1. create the vault; choose a master password
pwvault add               # 2. add an entry: code, username, password, notes, tags
pwvault ls                # 3. check it is there
pwvault gmail1            # 4. copy its password, then paste it where you need it
```

Pick a master password you can remember. There is no way to recover it, and without it the vault cannot be opened.

The prompts need a real terminal, so they will not work when the input is piped.

## Usage

Every command that opens the vault asks for the master password in the terminal. Passwords are never printed.

| Command | What it does |
| --- | --- |
| `pwvault init` | Create the vault. Asks for a new master password twice. |
| `pwvault add` | Add an entry: code, username, password, notes, tags. |
| `pwvault import entries.json` | Add every entry in a JSON file, or none if any has a problem (see below). |
| `pwvault ls` | List entries as a table (code, username, notes, tags, last updated). |
| `pwvault ls -c gmail` | Only entries whose code contains `gmail`, ignoring case. |
| `pwvault ls -t "personal email"` | Only entries that have all of those tags. |
| `pwvault gmail1` | Copy the password of `GMAIL1`, then clear the clipboard after 30 seconds. |
| `pwvault gmail1 -l` | Copy the username first. Press Enter to copy the password. |
| `pwvault edit gmail1 -n "home pc"` | Change the notes. `-t` changes the tags, `-p` asks for a new password. |
| `pwvault edit gmail1` | Ask for each field. Enter keeps the current value. |
| `pwvault rm gmail1` | Delete an entry after a `[y/N]` question. |
| `pwvault passwd` | Change the master password. Older backups keep the old one. |
| `pwvault reset` | Delete the vault and all backups. You must type a confirmation phrase. |
| `pwvault install` | Copy pwvault to its folder and put it on the PATH. |
| `pwvault uninstall` | Ask to confirm, and whether to delete the vault too, then take pwvault off the PATH and delete it. |
| `pwvault help` | Show all commands (also `-h`, `--help`). |

About the code you type:

- An exact code (ignoring case) wins: `gmail1` finds `GMAIL1`.
- Otherwise a partial match is used if it is the only one: `gmail` finds `GMAIL1` if nothing else contains `gmail`.
- If several entries match, they are listed and nothing is copied. Type the full code.

Put quoted text after `-c` and `-t`, for example `pwvault ls -t "work sap"`.

### Importing many entries

`pwvault import entries.json` reads a JSON list. Every entry must have all five keys; leave a value empty (`""`, or `[]` for tags) when there is nothing:

```json
[
  {"Code": "GMAIL1", "Username": "jane", "Password": "…", "Notes": "Main email", "Tags": ["personal", "email"]},
  {"Code": "FB1", "Username": "", "Password": "…", "Notes": "", "Tags": []}
]
```

`Code` and `Password` must not be empty, and each tag is one word. If any entry has a problem (a missing or unknown key, a code already in the vault or twice in the file), nothing is imported and every problem is listed. The file holds passwords in plain text, so delete it after importing.

More examples are in [docs/commands.md](docs/commands.md).

## Docs

- [Schema and flow](docs/schema-and-flow.md): what is stored, and how each command works
- [Commands](docs/commands.md): developer commands, trying it from source, and releasing

## Settings

`~/.pwvault/config.json` is optional. Leave out any key to keep its default.

| Key | Default | What it sets |
| --- | --- | --- |
| `clear_seconds` | 30 | How long the password stays on the clipboard. |
| `login_seconds` | 180 | How long `-l` waits for Enter before it clears the username. |
| `max_backups` | 10 | How many backups of the vault are kept. |

```json
{"clear_seconds": 10, "login_seconds": 60, "max_backups": 5}
```

A value of 0 or less, a broken file, or an unknown key is an error, shown before the master password is asked. On Windows the file is `%USERPROFILE%\.pwvault\config.json`.

## Status

Usable: `init`, `add`, `ls`, copying a password, `-l`, `edit`, `rm`, `passwd`, backups, the background clear, `config.json`, and `install` / `uninstall` all work.
