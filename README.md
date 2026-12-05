# pwvault

A small command-line password vault written in Go. It copies a saved password to the clipboard from a short code: `pwvault gmail1`, then paste.

**This is a personal project. I built it to learn Go, and I use it for my own passwords.**

No security expert has reviewed the code for flaws, and I am the only person who maintains it. You are welcome to use it, but only at your own risk. If you need a password manager you can depend on, use a well-reviewed one.

## Contents

- [How it works](#how-it-works)
- [Build](#build)
- [Getting started](#getting-started)
- [Usage](#usage)
- [Docs](#docs)
- [Status](#status)

## How it works

- Entries are stored in one file, `~/.pwvault/vault.age`, encrypted with [age](https://github.com/FiloSottile/age) using a master password.
- The master password is asked on every command. Nothing is kept between runs.
- The copied password is cleared from the clipboard after 30 seconds, or right away if you press Ctrl+C.
- Every save keeps a copy of the previous vault in `~/.pwvault/backups/`, up to the last 10.
- The clipboard program is picked for your machine: `clip.exe` (WSL), `wl-copy` (Wayland), or `xclip` / `xsel` (X11). It has only been tested on Fedora with Wayland.

## Build

You need Go and one of the clipboard programs above.

```
make build        # format, vet, and compile to bin/pwvault
make check        # format, vet, and run the tests
```

Copy `bin/pwvault` somewhere on your `PATH`, or run it from the repo with `go run . <command>`.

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

Every command asks for the master password in the terminal. Passwords are never printed.

| Command | What it does |
| --- | --- |
| `pwvault init` | Create the vault. Asks for a new master password twice. |
| `pwvault add` | Add an entry: code, username, password, notes, tags. |
| `pwvault ls` | List entries as a table (code, username, notes, tags, last updated). |
| `pwvault ls -c gmail` | Only entries whose code contains `gmail`, ignoring case. |
| `pwvault ls -t "personal email"` | Only entries that have all of those tags. |
| `pwvault gmail1` | Copy the password of `GMAIL1`, then clear the clipboard after 30 seconds. |
| `pwvault rm gmail1` | Delete an entry after a `[y/N]` question. |
| `pwvault reset` | Delete the vault and all backups. You must type a confirmation phrase. |

About the code you type:

- An exact code (ignoring case) wins: `gmail1` finds `GMAIL1`.
- Otherwise a partial match is used if it is the only one: `gmail` finds `GMAIL1` if nothing else contains `gmail`.
- If several entries match, they are listed and nothing is copied. Type the full code.

Put quoted text after `-c` and `-t`, for example `pwvault ls -t "work sap"`.

More examples are in [docs/commands.md](docs/commands.md).

## Docs

- [Plan](<pwvault — Plan.md>)
- [Schema and flow](docs/schema-and-flow.md)
- [Build steps](docs/build-steps.md)
- [Commands](docs/commands.md)

## Status

Usable for the basics: `init`, `add`, `ls`, copying a password, `rm`, and backups all work.

Not built yet:

- `edit` and `passwd` (change an entry or the master password)
- the username-then-password login flow
- a config file and `--clear N` to change the 30 seconds
- clearing in the background, so the terminal is not blocked while it waits

See the build steps for progress.
