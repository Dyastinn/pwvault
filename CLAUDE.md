# pwvault

Personal Go CLI that copies a stored password to the clipboard from a short code (`pwvault gmail1`). Also a Go learning project.

## Read these first

- `README.md`: what pwvault is, install, usage, settings.
- `docs/schema-and-flow.md`: data schema and how each command works, in plain language. Source of truth for behavior and messages.
- `docs/commands.md`: developer commands, and how releases are built (GoReleaser on a `v*` tag).
- Keep these three in step with the code: a change to a command, message or setting updates them in the same step.

## How to work

- Work in small steps: do one, show the result, wait for the user's "next".
- Explain each new Go idea in a sentence or two (learning project).
- Do not commit. The user commits.
- Documentation goes in markdown files in the repo, never artifacts or pages.
- Keep docs readable as plain text: no Mermaid, short tables, plain English.

## Platforms

- Linux (including WSL) and Windows are supported; macOS is not.
- Clipboard code is in `internal/clipboard`, one file per system (`clipboard_linux.go`, `clipboard_windows.go`, `clipboard_other.go`), each with its own `New`.
- The background clearer is started by `internal/detach`, one file per system the same way (`setsid` on Linux, `DETACHED_PROCESS` on Windows).
- Installing is `go install` or `pwvault install` only (no double-click, packages or installer). `internal/install`, one file per system: Windows copies to `%LOCALAPPDATA%\Programs\pwvault` and edits the user PATH in the registry; Linux copies to `~/.local/bin`.
- Copies on Windows are kept out of Win+V history: native `user32.dll` calls on Windows, PowerShell inside WSL. Never use `clip.exe`.
- `go test ./...` must pass on Linux and Windows without a real clipboard (fake clipboard, `t.TempDir()`).

## Code rules

- Five packages: `main` (CLI), `internal/vault` (core), `internal/clipboard`, `internal/detach` and `internal/install`. No `utils` or `common` package.
- `vault`, `clipboard`, `detach` and `install` never print, prompt or exit. Only `main` prints to stderr and picks exit codes.
- Return errors, wrap with `%w`, lowercase error strings. Sentinel errors: `ErrNotFound`, `ErrDuplicateCode`, `ErrWrongPassword`, `ErrNoVault`.
- No mutable globals. Interfaces are defined where they are consumed.
- Dependencies: `filippo.io/age`, `golang.org/x/term`, `github.com/google/uuid`, `golang.org/x/sys` (Windows registry, for install). Everything else stdlib.
- `gofmt` always. `go vet ./...` clean.
- Every exported identifier has a doc comment starting with its name.
- Keep comments short: one sentence, two only if really needed.
- No `json` tags on `Entry` or `Vault`: stored keys match field names.

## Secrets

- The password is never a command-line argument, never printed (not even if the clipboard fails), never logged.
- Files: vault `0600`, directory `0700`. Atomic save (temp file, then rename).
- Never put a real password or vault file in the repo or in tests. Tests use temp dirs and fake data.
