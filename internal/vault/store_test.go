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

	want := []Entry{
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
	}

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
	entries := []Entry{{Code: "GMAIL1", Password: "not-a-real-password"}}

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
	if err := Save(path, testPassword, []Entry{{Code: "GMAIL1"}}); err != nil {
		t.Fatalf("setup: %v", err)
	}

	_, err := Load(path, "a-different-fake-password")

	if !errors.Is(err, ErrWrongPassword) {
		t.Errorf("Load with wrong password: got %v, want ErrWrongPassword", err)
	}
}
