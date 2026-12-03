package vault

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"filippo.io/age"
)

// Save encodes v as JSON, encrypts it with password, and writes the
// result to path.
func Save(path, password string, v Vault) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("encode vault: %w", err)
	}

	encrypted, err := encrypt(password, data)
	if err != nil {
		return fmt.Errorf("encrypt vault: %w", err)
	}

	if err := writeAtomic(path, encrypted); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// Load reads the file at path, decrypts it with password, and decodes the
// vault.
func Load(path, password string) (Vault, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		// A missing file becomes ErrNoVault; other failures pass through.
		if errors.Is(err, os.ErrNotExist) {
			err = ErrNoVault
		}
		return Vault{}, fmt.Errorf("load vault: %w", err)
	}

	decrypted, err := decrypt(password, raw)
	if err != nil {
		return Vault{}, fmt.Errorf("decrypt vault: %w", err)
	}

	var v Vault
	if err := json.Unmarshal(decrypted, &v); err != nil {
		return Vault{}, fmt.Errorf("load vault: %w", err)
	}
	return v, nil
}

// BackupDir returns the backups folder that sits next to the vault at path.
func BackupDir(path string) string {
	return filepath.Join(filepath.Dir(path), "backups")
}

// Delete removes the vault at path and all its backups.
func Delete(path string) error {
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("delete vault: %w", err)
	}
	if err := os.RemoveAll(BackupDir(path)); err != nil {
		return fmt.Errorf("delete backups: %w", err)
	}
	return nil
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
		if errors.Is(err, age.ErrIncorrectIdentity) {
			return nil, ErrWrongPassword
		}
		return nil, err
	}
	return io.ReadAll(r)
}

// writeAtomic replaces the file at path with data so that a crash can never
// leave a half-written vault. It writes to a temp file in the same folder,
// flushes it to disk, then renames it over the real file. A rename is
// all-or-nothing: path holds either the whole old file or the whole new one.
//
// The temp file must be in the same folder: a rename cannot cross filesystems.
//
// Permissions are octal numbers (the 0o prefix) with three digits: owner,
// group, everyone else. Each digit is the sum of 4 = read, 2 = write,
// 1 = run (execute).
//
//	Mode   Letters     Who can do what
//	0o600  rw-------   owner reads and writes, nobody else (the vault file)
//	0o400  r--------   owner reads only
//	0o640  rw-r-----   owner reads and writes, group reads
//	0o644  rw-r--r--   owner reads and writes, everyone else reads (normal files)
//	0o666  rw-rw-rw-   everyone reads and writes (never use for secrets)
//	0o700  rwx------   owner reads, writes and runs (the vault directory)
//	0o755  rwxr-xr-x   owner all, everyone else reads and runs (normal folders)
//	0o777  rwxrwxrwx   everyone can do everything (never use)
//
// So 0o600 reads as: owner 6 (4+2 = read+write), group 0, others 0.
//
// Docs: https://pkg.go.dev/os#CreateTemp
//
//	https://pkg.go.dev/os#Rename
//	https://pkg.go.dev/os#FileMode
func writeAtomic(path string, data []byte) (err error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, ".vault-*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		return err
	}

	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
