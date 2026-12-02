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

Before each commit: `gofmt -l .`, `go vet ./...`, `go test ./...`.
