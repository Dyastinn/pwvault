# pwvault

Personal Go CLI that copies a stored password to the clipboard from a short code (`pwvault gmail1`). Also a Go learning project.

## Read these first

- `pwvault — Plan.md`: the full plan and decisions. Source of truth.
- `docs/schema-and-flow.md`: data schema and user flow in plain language.
- `docs/build-steps.md`: baby-step checklist. Tick a box when a step is done and checked.

## How to work

- Do one baby step at a time, show the result, wait for the user's "next".
- Explain each new Go idea in a sentence or two (learning project).
- Do not commit. The user commits.
- Do not create artifacts or pages. Documentation goes in markdown files in the repo.
- Keep docs readable as plain text: no Mermaid, short tables, plain English.

## Environment

- Runtime is WSL (Fedora), not Windows. Build and run Go there, e.g. `wsl.exe -d FedoraLinux -- <command>`.
- Clipboard write: `powershell.exe` with a script that keeps the text out of Win+V history (not `clip.exe`). Clipboard read: `powershell.exe Get-Clipboard`.
- `go test ./...` must pass without WSL-specific tools (fake clipboard, `t.TempDir()`).

## Code rules (from the plan)

- Two packages: `main` (CLI) and `internal/vault` (core). No `utils` or `common` package.
- `vault` never prints, prompts or exits. Only `main` prints to stderr and picks exit codes.
- Return errors, wrap with `%w`, lowercase error strings. Sentinel errors: `ErrNotFound`, `ErrDuplicateCode`, `ErrWrongPassword`, `ErrNoVault`.
- No mutable globals. Interfaces are defined where they are consumed.
- Dependencies: `filippo.io/age`, `golang.org/x/term`, `github.com/google/uuid`. Everything else stdlib.
- `gofmt` always. `go vet ./...` clean.
- Every exported identifier has a doc comment starting with its name.
- Keep comments short: one sentence, two only if really needed.
- No `json` tags on `Entry` or `Vault`: stored keys match field names.

## Secrets

- The password is never a command-line argument, never printed, never logged.
- No fallback that prints a password if the clipboard program fails.
- Files: vault `0600`, directory `0700`. Atomic save (temp file, then rename).
- Never put a real password or vault file in the repo or in tests. Tests use temp dirs and fake data.
