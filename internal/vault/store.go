package vault

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

func Save(path string, entries []Entry) error {
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return fmt.Errorf("encode entries: %w", err)
	}

	// os.WriteFile(path, data, 0o600) takes three things: where to write,
	// what to write, and who is allowed to use the file.
	//
	// The last one is the permission, written in octal (the 0o prefix).
	// It has three digits: owner, group, everyone else.
	// Each digit is the sum of: 4 = read, 2 = write, 1 = run (execute).
	//
	// Common modes (owner, group, everyone else):
	//
	//   Mode   Letters     Who can do what
	//   0o600  rw-------   owner reads and writes, nobody else (the vault file)
	//   0o400  r--------   owner reads only
	//   0o200  -w-------   owner writes only (rare)
	//   0o640  rw-r-----   owner reads and writes, group reads
	//   0o660  rw-rw----   owner and group read and write
	//   0o644  rw-r--r--   owner reads and writes, everyone else reads (normal files)
	//   0o444  r--r--r--   everyone reads, nobody writes (read-only file)
	//   0o666  rw-rw-rw-   everyone reads and writes (never use for secrets)
	//   0o700  rwx------   owner reads, writes and runs (the vault directory)
	//   0o750  rwxr-x---   owner all, group reads and runs
	//   0o755  rwxr-xr-x   owner all, everyone else reads and runs (programs, normal folders)
	//   0o777  rwxrwxrwx   everyone can do everything (never use)
	//
	// So 0o600 reads as: owner 6 (4+2 = read+write), group 0, others 0.
	//
	// Docs: https://pkg.go.dev/os#WriteFile
	//       https://pkg.go.dev/os#FileMode
	//       https://go.dev/ref/spec#Integer_literals
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func Load(path string) ([]Entry, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		// errors.Is looks through wrapped errors. os.ErrNotExist means the
		// file is missing, which is different from a file we could not read.
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrNoVault
		}
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	var entries []Entry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, fmt.Errorf("decode entries: %w", err)
	}
	return entries, nil
}
