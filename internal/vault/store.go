package vault

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"filippo.io/age"
)

// Save encodes entries as JSON, encrypts them with password, and writes the
// result to path. The readable JSON never touches the disk.
func Save(path, password string, entries []Entry) error {
	data, err := json.Marshal(entries)
	if err != nil {
		return fmt.Errorf("encode entries: %w", err)
	}

	encrypted, err := encrypt(password, data)
	if err != nil {
		return fmt.Errorf("encrypt entries: %w", err)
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
	if err := os.WriteFile(path, encrypted, 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// Load reads the file at path, decrypts it with password, and decodes the
// entries. A missing file returns an error wrapping ErrNoVault.
func Load(path, password string) ([]Entry, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		// A missing file becomes ErrNoVault; other failures pass through.
		if errors.Is(err, os.ErrNotExist) {
			err = ErrNoVault
		}
		return nil, fmt.Errorf("load vault: %w", err)
	}

	decrypted, err := decrypt(password, raw)
	if err != nil {
		return nil, fmt.Errorf("decrypt vault: %w", err)
	}

	var entries []Entry
	if err := json.Unmarshal(decrypted, &entries); err != nil {
		return nil, fmt.Errorf("load vault: %w", err)
	}
	return entries, nil
}

// encrypt locks data with a password.
func encrypt(password string, data []byte) ([]byte, error) {
	recipient, err := age.NewScryptRecipient(password)
	if err != nil {
		return nil, err
	}

	var out bytes.Buffer
	w, err := age.Encrypt(&out, recipient)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil { // Close finishes the encryption
		return nil, err
	}
	return out.Bytes(), nil
}

// decrypt unlocks data with the same password.
func decrypt(password string, data []byte) ([]byte, error) {
	identity, err := age.NewScryptIdentity(password)
	if err != nil {
		return nil, err
	}

	r, err := age.Decrypt(bytes.NewReader(data), identity)
	if err != nil {
		// age wraps ErrIncorrectIdentity inside its error when no password
		// matched. errors.Is looks through the wrapping to find it.
		if errors.Is(err, age.ErrIncorrectIdentity) {
			return nil, ErrWrongPassword
		}
		return nil, err
	}
	return io.ReadAll(r)
}
