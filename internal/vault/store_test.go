package vault

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// testPassword is a fake password used only by tests.
const testPassword = "fake-test-password"

// TestSaveLoadRoundTrip saves entries, loads them back, and checks that
// what came out is exactly what went in.
func TestSaveLoadRoundTrip(t *testing.T) {
	// t.TempDir() makes a fresh folder for this test and deletes it afterwards,
	// so the test never touches a real vault or leaves files behind.
	path := filepath.Join(t.TempDir(), "vault-test.json")

	// A fixed time, not time.Now(). Now() carries an extra "monotonic clock"
	// reading that JSON does not save, so the loaded value would differ.
	when := time.Date(2026, 12, 1, 10, 12, 0, 0, time.UTC)

	want := Vault{Entries: []Entry{
		{
			ID: "fake-id-1", Code: "GMAIL1", Username: "jane",
			Password: "not-a-real-password", Notes: "Main email",
			Tags: []string{"personal", "email"}, CreatedAt: when, UpdatedAt: when,
		},
		{
			ID: "fake-id-2", Code: "FB1", Username: "jane.doe",
			Password: "not-a-real-password", Notes: "",
			Tags: []string{"personal", "social"}, CreatedAt: when, UpdatedAt: when,
		},
	}}

	if err := Save(path, testPassword, want); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := Load(path, testPassword)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Entry holds a slice (Tags), so == does not work on it.
	// reflect.DeepEqual compares everything inside, including slices.
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip changed the entries\n got: %+v\nwant: %+v", got, want)
	}
}

// TestLoadMissingFile checks that a file that does not exist gives ErrNoVault.
func TestLoadMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "does-not-exist.json")

	_, err := Load(path, testPassword)

	// errors.Is(err, ErrNoVault) is true when err is ErrNoVault, or wraps it.
	if !errors.Is(err, ErrNoVault) {
		t.Errorf("Load of a missing file: got %v, want ErrNoVault", err)
	}
}

// TestLoadBrokenFile checks that a file that exists but is not valid gives an
// error that is NOT ErrNoVault. "Missing" and "broken" must stay different.
func TestLoadBrokenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.json")
	if err := os.WriteFile(path, []byte("this is not json"), 0o600); err != nil {
		t.Fatalf("setup: %v", err)
	}

	_, err := Load(path, testPassword)

	if err == nil {
		t.Fatal("Load of a broken file: got no error, want one")
	}
	if errors.Is(err, ErrNoVault) {
		t.Errorf("Load of a broken file returned ErrNoVault, want a different error")
	}
}

// TestSaveIsEncrypted checks that the file on disk does not contain the
// readable entry data.
func TestSaveIsEncrypted(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vault-test.age")
	entries := Vault{Entries: []Entry{{Code: "GMAIL1", Password: "not-a-real-password"}}}

	if err := Save(path, testPassword, entries); err != nil {
		t.Fatalf("Save: %v", err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	// bytes.Contains reports whether one byte slice appears inside another.
	for _, secret := range []string{"GMAIL1", "not-a-real-password"} {
		if bytes.Contains(raw, []byte(secret)) {
			t.Errorf("file contains %q in plain text", secret)
		}
	}
}

// TestLoadWrongPassword checks that a good file opened with the wrong password
// gives ErrWrongPassword, not a generic error.
func TestLoadWrongPassword(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vault-test.age")
	if err := Save(path, testPassword, Vault{Entries: []Entry{{Code: "GMAIL1"}}}); err != nil {
		t.Fatalf("setup: %v", err)
	}

	_, err := Load(path, "a-different-fake-password")

	if !errors.Is(err, ErrWrongPassword) {
		t.Errorf("Load with wrong password: got %v, want ErrWrongPassword", err)
	}
}

// TestSaveLeavesNoTempFile checks that after a save the folder holds only the
// vault itself, and that a second save replaces the first.
func TestSaveLeavesNoTempFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "vault.age")

	for _, code := range []string{"GMAIL1", "FB1"} {
		if err := Save(path, testPassword, Vault{Entries: []Entry{{Code: code}}}); err != nil {
			t.Fatalf("Save %s: %v", code, err)
		}
	}

	// os.ReadDir lists the files in a folder.
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	if len(files) != 1 || files[0].Name() != "vault.age" {
		t.Errorf("folder holds %d files, want only vault.age", len(files))
	}

	got, err := Load(path, testPassword)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(got.Entries) != 1 || got.Entries[0].Code != "FB1" {
		t.Errorf("second save did not replace the first: got %+v", got)
	}
}

// TestSavePermissions checks the file is 0600 and a new folder is 0700.
func TestSavePermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "newfolder") // does not exist yet
	path := filepath.Join(dir, "vault.age")

	if err := Save(path, testPassword, Vault{}); err != nil {
		t.Fatalf("Save: %v", err)
	}

	for p, want := range map[string]os.FileMode{path: 0o600, dir: 0o700} {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatalf("stat %s: %v", p, err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Errorf("%s: mode %o, want %o", p, got, want)
		}
	}
}

func TestDelete(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vault.age")
	if err := Save(path, testPassword, Vault{}); err != nil {
		t.Fatalf("setup: %v", err)
	}
	backup := filepath.Join(BackupDir(path), "old.age")
	if err := os.MkdirAll(BackupDir(path), 0o700); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.WriteFile(backup, []byte("fake"), 0o600); err != nil {
		t.Fatalf("setup: %v", err)
	}

	if err := Delete(path); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	for _, p := range []string{path, BackupDir(path)} {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s still exists", p)
		}
	}
}
