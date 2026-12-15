package clipboard

import (
	"context"
	"testing"
	"time"
)

// fakeClipboard remembers the last text copied.
type fakeClipboard struct {
	text string
}

func (f *fakeClipboard) Copy(text string) error {
	f.text = text
	return nil
}

func (f *fakeClipboard) Read() (string, error) {
	return f.text, nil
}

func TestFakeClipboard(t *testing.T) {
	var c Clipboard = &fakeClipboard{}
	if err := c.Copy("fake-password-123"); err != nil {
		t.Fatalf("Copy() error = %v", err)
	}
	if got := c.(*fakeClipboard).text; got != "fake-password-123" {
		t.Errorf("clipboard holds %q, want %q", got, "fake-password-123")
	}
}

func TestWaitAndClear(t *testing.T) {
	tests := []struct {
		name      string
		clipboard string
		want      bool
	}{
		{"still the password", "fake-password-123", true},
		{"something else copied", "other text", false},
		{"already empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &fakeClipboard{text: tt.clipboard}
			still, err := WaitAndClear(context.Background(), c, time.Millisecond, "fake-password-123")
			if err != nil {
				t.Fatalf("WaitAndClear() error = %v", err)
			}
			if still != tt.want {
				t.Errorf("still = %v, want %v", still, tt.want)
			}
			if c.text != "" {
				t.Errorf("clipboard holds %q, want it empty", c.text)
			}
		})
	}
}

func TestWaitAndClearCancelled(t *testing.T) {
	c := &fakeClipboard{text: "fake-password-123"}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // like Ctrl+C before the wait is over

	start := time.Now()
	if _, err := WaitAndClear(ctx, c, time.Hour, "fake-password-123"); err != nil {
		t.Fatalf("WaitAndClear() error = %v", err)
	}
	if time.Since(start) > time.Second {
		t.Error("WaitAndClear did not stop when cancelled")
	}
	if c.text != "" {
		t.Errorf("clipboard holds %q, want it empty", c.text)
	}
}
