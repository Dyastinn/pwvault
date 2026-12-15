package clipboard

import (
	"context"
	"errors"
	"testing"
	"time"
)

// fakeClipboard remembers the last text copied; Read fails with readErr if it is set.
type fakeClipboard struct {
	text    string
	readErr error
}

func (f *fakeClipboard) Copy(text string) error {
	f.text = text
	return nil
}

func (f *fakeClipboard) Read() (string, error) {
	return f.text, f.readErr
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
		name        string
		clipboard   string
		readErr     error
		wantCleared bool
		wantText    string
	}{
		{"still the password", "fake-password-123", nil, true, ""},
		{"something else copied", "other text", nil, false, "other text"},
		{"already empty", "", nil, false, ""},
		{"read fails", "fake-password-123", errors.New("no clipboard"), true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &fakeClipboard{text: tt.clipboard, readErr: tt.readErr}
			cleared, err := WaitAndClear(context.Background(), c, time.Millisecond, "fake-password-123")
			if err != nil {
				t.Fatalf("WaitAndClear() error = %v", err)
			}
			if cleared != tt.wantCleared {
				t.Errorf("cleared = %v, want %v", cleared, tt.wantCleared)
			}
			if c.text != tt.wantText {
				t.Errorf("clipboard holds %q, want %q", c.text, tt.wantText)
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

func TestClearIfUnchanged(t *testing.T) {
	tests := []struct {
		name        string
		clipboard   string
		readErr     error
		wantCleared bool
		wantText    string
	}{
		{"still the password", "fake-password-123", nil, true, ""},
		{"something else copied", "other text", nil, false, "other text"},
		{"already empty", "", nil, false, ""},
		{"read fails", "fake-password-123", errors.New("no clipboard"), true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &fakeClipboard{text: tt.clipboard, readErr: tt.readErr}
			cleared, err := ClearIfUnchanged(c, "fake-password-123")
			if err != nil {
				t.Fatalf("ClearIfUnchanged() error = %v", err)
			}
			if cleared != tt.wantCleared {
				t.Errorf("cleared = %v, want %v", cleared, tt.wantCleared)
			}
			if c.text != tt.wantText {
				t.Errorf("clipboard holds %q, want %q", c.text, tt.wantText)
			}
		})
	}
}
