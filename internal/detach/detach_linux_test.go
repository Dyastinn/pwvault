package detach

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStart(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out")
	// The program copies its stdin to out, after Start has already returned.
	if err := Start("fake-input", "sh", "-c", `cat > "$0"`, out); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		got, err := os.ReadFile(out)
		if err == nil && string(got) == "fake-input" {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("out holds %q (err %v), want %q", got, err, "fake-input")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
