# Commands

Run from the repo root, in WSL.

```
go run .          # run the program
go test ./...     # run all tests
go test -v ./...  # same, with each test named
go vet ./...      # check for likely mistakes
gofmt -l .        # list unformatted files (no output = good)
gofmt -w .        # format files in place
go mod tidy       # fix dependencies after changing imports
```

Before each commit: `make check`.

## Make

`make check` runs `gofmt -w .`, `go vet ./...` and `go test ./...` in order, and stops at the first failure. Run it before each commit.

`make build` runs the same format and vet steps (no tests), then compiles the program to `bin/pwvault`. `bin/` is in `.gitignore`.

## pwvault commands

Run with `go run . <command>`. The prompts need a real terminal.
The vault is `~/.pwvault/vault.age`.

```
go run . init                         # create the vault (asks for a new master password twice)
go run . add                          # add an entry (code, username, password, notes, tags)
go run . ls                           # list every entry as a table
go run . ls -c gmail                  # code contains "gmail", ignoring case
go run . ls -t email                  # has the tag "email" (exact)
go run . ls -t "personal email"       # has both tags
go run . ls -c gmail -t email         # both must match
go run . gmail1                       # copy the password, clear it after 30s (several matches: lists them)
go run . rm gmail1                    # asks [y/N] (does not delete yet)
go run . reset                        # delete the vault AND all backups (asks you to type a phrase)
```

Put quoted text after `-c` and `-t`. Passwords are never printed.

Not built yet: real `rm` deletion, `edit`, `passwd`, `-l` / `--login`, `--clear N`.
