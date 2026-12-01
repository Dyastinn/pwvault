# pwvault

A small command-line password vault written in Go. It copies a saved password to the clipboard from a short code: `pwvault gmail1`, then paste.

**This is a personal project. I built it to learn Go, and I use it for my own passwords.**

No security expert has reviewed the code for flaws, and I am the only person who maintains it. You are welcome to use it, but only at your own risk. If you need a password manager you can depend on, use a well-reviewed one.

## How it works

- Entries are stored in one file, `~/.pwvault/vault.age`, encrypted with [age](https://github.com/FiloSottile/age) using a master password.
- The master password is asked on every command. Nothing is kept between runs.
- The copied password is cleared from the clipboard after 30 seconds.
- Runs in WSL (Fedora) and uses `clip.exe` for the clipboard.

## Docs

- [Plan](<pwvault — Plan.md>)
- [Schema and flow](docs/schema-and-flow.md)
- [Build steps](docs/build-steps.md)

## Status

Planning done, not built yet. See the build steps for progress.
