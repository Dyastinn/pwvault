package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// TestCopyOverRunningProgram updates and removes an installed program while it is still running, as with a background __clear.
func TestCopyOverRunningProgram(t *testing.T) {
	if os.Getenv("PWVAULT_TEST_SLEEP") == "1" {
		time.Sleep(10 * time.Second) // the running "installed" program
		return
	}
	dir := t.TempDir()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	target, err := Copy(exe, dir)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(target, "-test.run=^TestCopyOverRunningProgram$")
	cmd.Env = append(os.Environ(), "PWVAULT_TEST_SLEEP=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }() // before t.TempDir deletes the folder
	time.Sleep(300 * time.Millisecond)

	if _, err := Copy(writeFake(t, "version 2"), dir); err != nil {
		t.Fatalf("Copy() over a running program error = %v", err)
	}
	if got := readFile(t, target); got != "version 2" {
		t.Errorf("installed program holds %q, want %q", got, "version 2")
	}
	if _, err := os.Stat(target + ".old"); err != nil {
		t.Errorf("want the running program kept as .old, got %v", err)
	}

	// Uninstall while the old one still runs: the new one is deleted, the .old stays.
	if _, err := Remove(dir); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Errorf("%s still exists after Remove", filepath.Base(target))
	}
}
