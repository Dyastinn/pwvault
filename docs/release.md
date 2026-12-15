# pwvault: Releasing

How to publish ready-made pwvault programs for Linux and Windows, so people can
download and run them without the source code or Go.

The tool is GoReleaser. It runs on GitHub (through GitHub Actions) every time a
version tag like `v0.1.0` is pushed.

Each step has:

- **Do:** what to do.
- **Why:** what it is for.
- **Check:** how to know it worked.

Tick a box when the step is done and checked.

---

## How it works

When you push a tag, GitHub starts a fresh Ubuntu machine and runs
`goreleaser release`. GoReleaser then:

1. Reads `.goreleaser.yaml`.
2. Takes the version from the git tag (`v0.1.0` becomes `0.1.0`).
3. Runs `go vet` and `go test`. If either fails, it stops.
4. Builds pwvault for each system: Linux and Windows, each for amd64 and arm64.
5. Packs each program with `README.md`: `.tar.gz` for Linux, `.zip` for Windows.
6. Writes `checksums.txt` with a SHA-256 fingerprint of each download.
7. Writes release notes from the commit messages since the last tag.
8. Creates the GitHub Release and uploads everything.

Everything is built into `dist/` first, then uploaded.

| Command | What it does |
| ------- | ------------ |
| `goreleaser check` | Checks that the config file is valid. Builds nothing. |
| `goreleaser release --snapshot --clean` | Builds everything into `dist/` without publishing. |
| `goreleaser release --clean` | The real thing. Only GitHub Actions runs this. |

`--snapshot` means practice mode: no tag needed, nothing uploaded.
`--clean` deletes the old `dist/` first.

---

## Setup (once)

- [x] 1. Ignore the output folder
  - Do: add `/dist/` to `.gitignore`.
  - Why: `dist/` holds the built files. They belong on the Releases page, not in git.
  - Check: after a snapshot build, `git status` does not list `dist/`.

- [x] 2. Write `.goreleaser.yaml` in the repo root
  - Do: create the file with this content:

    ```yaml
    version: 2

    before:
      hooks:
        - go vet ./...
        - go test ./...

    builds:
      - main: .
        binary: pwvault
        env:
          - CGO_ENABLED=0
        goos:
          - linux
          - windows
        goarch:
          - amd64
          - arm64
        flags:
          - -trimpath
        ldflags:
          - -s -w

    archives:
      - formats: [tar.gz]
        format_overrides:
          - goos: windows
            formats: [zip]
        files:
          - README.md

    checksum:
      name_template: checksums.txt

    changelog:
      sort: asc
    ```

  - Why: this is the recipe GoReleaser follows. What each part means:
    - `version: 2`: the config file format, not pwvault's version.
    - `before.hooks`: checks that must pass before building.
    - `CGO_ENABLED=0`: pure Go, so the program is one file that needs nothing else.
    - `goos` / `goarch`: the systems to build for. Every pair is built (4 programs).
      macOS is left out because the clipboard code has no `pbcopy` yet.
    - `-trimpath`: removes your local folder paths from the program.
    - `-s -w`: leaves out debug information, so the file is smaller.
    - `archives`: how each program is packed for download.
    - `checksum`: lets users check their download is not corrupted.
    - `changelog`: release notes from commit messages, oldest first.
  - Check: `goreleaser check` prints `1 configuration file(s) validated`.

- [x] 3. Try a practice build on your machine (optional)
  - Do: run `goreleaser release --snapshot --clean`, then `ls dist/`.
  - Why: to see what the release will contain before publishing anything.
  - Check: `dist/` has 4 archives (2 `.tar.gz`, 2 `.zip`) and `checksums.txt`.
  - Note: GoReleaser must be installed and on your PATH. See "If something
    goes wrong" below.

- [x] 4. Write `.github/workflows/release.yml`
  - Do: create the folders `.github/workflows/` and the file with this content:

    ```yaml
    name: release

    on:
      push:
        tags:
          - "v*"

    permissions:
      contents: write

    jobs:
      goreleaser:
        runs-on: ubuntu-latest
        steps:
          - uses: actions/checkout@v4
            with:
              fetch-depth: 0

          - uses: actions/setup-go@v5
            with:
              go-version-file: go.mod

          - uses: goreleaser/goreleaser-action@v6
            with:
              version: "~> v2"
              args: release --clean
            env:
              GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
    ```

  - Why: this tells GitHub to run GoReleaser when a version tag is pushed. What
    each part means:
    - `on: push: tags: "v*"`: runs only for tags starting with `v`, not normal pushes.
    - `permissions: contents: write`: lets it create the Release and upload files.
    - `fetch-depth: 0`: gets the full git history, which the changelog needs.
    - `go-version-file: go.mod`: uses the same Go version as the project.
    - `version: "~> v2"`: any GoReleaser 2.x, to match `version: 2` in the config.
    - `GITHUB_TOKEN`: GitHub creates this for each run. Nothing to set up.
  - Check: the file is in `.github/workflows/release.yml` (the folder name starts
    with a dot).

- [x] 5. Commit and push
  - Do: commit `.gitignore`, `.goreleaser.yaml` and `.github/workflows/release.yml`,
    then push.
  - Why: GitHub can only run the workflow once it is on GitHub.
  - Check: the files show on the repo page on GitHub. Nothing runs yet, because
    there is no tag.

---

## Each release

- [ ] 6. Tag and push the tag
  - Do:

    ```bash
    git tag v0.1.0
    git push origin v0.1.0
    ```

  - Why: the tag marks the exact commit to release and gives it a version.
  - Check: the **Actions** tab on GitHub shows a `release` run.

- [ ] 7. Check the Release
  - Do: wait for the run to finish, then open the **Releases** page.
  - Check: `v0.1.0` is there with 4 archives and `checksums.txt`. Download the
    Windows zip, unzip it and run `pwvault.exe` in PowerShell.

For later releases, repeat steps 6 and 7 with a higher number.

| Change | Example |
| ------ | ------- |
| Bug fix only | `v0.1.0` to `v0.1.1` |
| New feature | `v0.1.1` to `v0.2.0` |
| First stable version | `v1.0.0` |

---

## If something goes wrong

- **`goreleaser: command not found`**: `~/go/bin` is not on your PATH. Run
  `~/go/bin/goreleaser`, or add it for good:

  ```bash
  echo 'export PATH="$PATH:$HOME/go/bin"' >> ~/.bashrc
  source ~/.bashrc
  ```

- **The Actions run fails with 403 or "permission denied"**: on GitHub, go to
  Settings, then Actions, then General, then Workflow permissions, and choose
  "Read and write permissions".

- **The Actions run fails in tests or the config**: fix it, commit, then move
  the tag to the new commit:

  ```bash
  git tag -d v0.1.0
  git push origin :refs/tags/v0.1.0
  git tag v0.1.0
  git push origin v0.1.0
  ```

  Only do this if the release was never published. Once people may have
  downloaded a version, use a new number instead.

- **"git is in a dirty state"**: there are uncommitted changes. Commit or stash
  them first.

- **Windows says "Windows protected your PC"**: the program is not code-signed.
  Click "More info", then "Run anyway". This is normal for unsigned programs.
