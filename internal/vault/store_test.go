package vault

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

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

	if err := Save(path, want); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Entry holds a slice (Tags), so == does not work on it.
	// reflect.DeepEqual compares everything inside, including slices.
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip changed the entries\n got: %+v\nwant: %+v", got, want)
	}
}
