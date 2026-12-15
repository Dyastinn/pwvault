package install

import (
	"os"
	"path/filepath"
	"testing"
)

// writeFake writes a fake program with the given text and returns its path.
func writeFake(t *testing.T, text string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "download")
	if err := os.WriteFile(p, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

// readFile returns the text of p, failing the test if it cannot be read.
func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCopy(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "pwvault") // does not exist yet

	target, err := Copy(writeFake(t, "version 1"), dir)
	if err != nil {
		t.Fatalf("first Copy() error = %v", err)
	}
	if target != filepath.Join(dir, programName) {
		t.Errorf("target = %s, want %s", target, filepath.Join(dir, programName))
	}
	if got := readFile(t, target); got != "version 1" {
		t.Errorf("installed program holds %q, want %q", got, "version 1")
	}

	// An update replaces it and leaves no .old behind, since nothing runs it here.
	if _, err := Copy(writeFake(t, "version 2"), dir); err != nil {
		t.Fatalf("second Copy() error = %v", err)
	}
	if got := readFile(t, target); got != "version 2" {
		t.Errorf("installed program holds %q, want %q", got, "version 2")
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Errorf("folder holds %d files, want only %s", len(files), programName)
	}

	// Installing the installed copy itself changes nothing.
	if _, err := Copy(target, dir); err != nil {
		t.Fatalf("Copy() onto itself error = %v", err)
	}
	if got := readFile(t, target); got != "version 2" {
		t.Errorf("installed program holds %q after copying onto itself, want %q", got, "version 2")
	}
}

func TestCopyMissingSource(t *testing.T) {
	if _, err := Copy(filepath.Join(t.TempDir(), "missing"), t.TempDir()); err == nil {
		t.Error("Copy() of a missing file error = nil, want an error")
	}
}

func TestRemove(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "pwvault")
	target, err := Copy(writeFake(t, "version 1"), dir)
	if err != nil {
		t.Fatal(err)
	}
	leftover, err := Remove(dir)
	if err != nil {
		t.Fatalf("Remove() error = %v", err)
	}
	if leftover != "" {
		t.Errorf("leftover = %q, want none", leftover)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Errorf("%s still exists after Remove", target)
	}

	// Removing again is not an error.
	if _, err := Remove(dir); err != nil {
		t.Errorf("second Remove() error = %v", err)
	}
}

func TestAddToPath(t *testing.T) {
	const dir = `C:\Users\fake\AppData\Local\Programs\pwvault`
	tests := []struct {
		name string
		list string
		want string
	}{
		{"empty", "", dir},
		{"adds at the end", `C:\a;C:\b`, `C:\a;C:\b;` + dir},
		{"trailing semicolon", `C:\a;`, `C:\a;` + dir},
		{"already there", `C:\a;` + dir + `;C:\b`, `C:\a;` + dir + `;C:\b`},
		{"other case", `c:\users\FAKE\appdata\local\programs\PWVAULT`, `c:\users\FAKE\appdata\local\programs\PWVAULT`},
		{"trailing backslash", dir + `\`, dir + `\`},
		{"keeps variables", `%USERPROFILE%\bin`, `%USERPROFILE%\bin;` + dir},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := addToPath(tt.list, dir); got != tt.want {
				t.Errorf("addToPath(%q) = %q, want %q", tt.list, got, tt.want)
			}
		})
	}
}

func TestRemoveFromPath(t *testing.T) {
	const dir = `C:\Users\fake\AppData\Local\Programs\pwvault`
	tests := []struct {
		name string
		list string
		want string
	}{
		{"only entry", dir, ""},
		{"at the end", `C:\a;` + dir, `C:\a`},
		{"in the middle", `C:\a;` + dir + `;C:\b`, `C:\a;C:\b`},
		{"other case and trailing backslash", `C:\a;C:\USERS\fake\appdata\local\programs\pwvault\`, `C:\a`},
		{"twice", dir + `;C:\a;` + dir, `C:\a`},
		{"not there", `C:\a;;C:\b`, `C:\a;;C:\b`},
		{"similar name kept", `C:\a;` + dir + `2`, `C:\a;` + dir + `2`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := removeFromPath(tt.list, dir); got != tt.want {
				t.Errorf("removeFromPath(%q) = %q, want %q", tt.list, got, tt.want)
			}
		})
	}
}
