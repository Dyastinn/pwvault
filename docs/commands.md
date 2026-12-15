# Commands

Commands for working on pwvault. Run them from the repo root, in WSL or Linux (or in PowerShell on Windows, without `make`).

## Go

```
go run . <command>   # run the program from source
go test ./...        # run all tests
go test -v ./...     # same, with each test named
go vet ./...         # check for likely mistakes
gofmt -l .           # list unformatted files (no output = good)
gofmt -w .           # format files in place
go mod tidy          # fix dependencies after changing imports
```

Check that the Windows build still compiles, from WSL:

```
GOOS=windows go vet ./...
GOOS=windows go build -o bin/pwvault.exe .
```

## Make

```
make check   # gofmt -w, go vet, go test; stops at the first failure. Run before each commit.
make build   # gofmt -w and go vet, then compile to bin/pwvault (bin/ is in .gitignore)
```

## Trying pwvault from source

The prompts need a real terminal. The vault is `~/.pwvault/vault.age` (on Windows `%USERPROFILE%\.pwvault\vault.age`; inside WSL it is a separate, Linux one).

```
go run . help                         # show usage (also -h, --help)
go run . init                         # create the vault (asks for a new master password twice)
go run . add                          # add an entry (code, username, password, notes, tags)
go run . import entries.json          # add every entry in the file, or none (format in the README)
go run . ls                           # list every entry as a table
go run . ls -c gmail                  # code contains "gmail", ignoring case
go run . ls -t "personal email"       # has both tags
go run . gmail1                       # copy the password; a background process clears it after 30s
go run . gmail1 -l                    # copy the username, press Enter, then the password (also --login)
go run . rm gmail1                    # asks [y/N], then deletes the entry
go run . edit gmail1 -n "home pc"     # change the notes (-n "" clears them)
go run . edit gmail1 -t "personal"    # replace the tags (-t "" clears them)
go run . edit gmail1 -p               # asks for the new password twice, hidden
go run . edit gmail1                  # asks for each field; Enter keeps the current value
go run . passwd                       # change the master password (asks current, then new twice)
go run . reset                        # delete the vault AND all backups (asks you to type a phrase)
```

Put quoted text after `-c` and `-t`. Passwords are never printed.

`pwvault install` and `pwvault uninstall` are for a downloaded or built program, not `go run` (that would install a throwaway build). To try them, build first: `go build -o bin/pwvault . && ./bin/pwvault install`.

## Release

Releases are built on GitHub by GoReleaser (`.goreleaser.yaml`) when a `v*` tag is pushed (`.github/workflows/release.yml`).

```
make check
git tag v0.2.1
git push origin v0.2.1
```

Then check the Actions tab, and the Releases page for 4 archives and `checksums.txt`. Bug fix: raise the last number (`v0.2.1` to `v0.2.2`); new feature: the middle one (`v0.3.0`).

Practice build on your machine (output in `dist/`, which is ignored):

```
goreleaser release --snapshot --clean
```
