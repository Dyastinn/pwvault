# Usage: make check | make build
# Command lines under a target must start with a TAB.

.PHONY: check build

## check: format, vet and test (run before each commit)
check:
	gofmt -w .
	go vet ./...
	go test ./...

## build: format and vet, then compile to bin/pwvault
build:
	gofmt -w .
	go vet ./...
	go build -o bin/pwvault .
