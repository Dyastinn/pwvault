package main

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

func TestFakeClipboard(t *testing.T) {
	var c Clipboard = &fakeClipboard{}
	if err := c.Copy("fake-password-123"); err != nil {
		t.Fatalf("Copy() error = %v", err)
	}
	if got := c.(*fakeClipboard).text; got != "fake-password-123" {
		t.Errorf("clipboard holds %q, want %q", got, "fake-password-123")
	}
}

func TestClipToolMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // empty PATH: nothing can be found
	if err := (clipTool{name: "wl-copy"}).Copy("fake-password-123"); err == nil {
		t.Error("Copy() with no program returned nil, want an error")
	}
}

func TestChooseTool(t *testing.T) {
	tests := []struct {
		name      string
		installed []string
		env       map[string]string
		want      string // "" means none found
	}{
		{"WSL", []string{"clip.exe", "xclip"}, map[string]string{"DISPLAY": ":0"}, "clip.exe"},
		{"Wayland", []string{"wl-copy", "xclip"}, map[string]string{"WAYLAND_DISPLAY": "wayland-0", "DISPLAY": ":0"}, "wl-copy"},
		{"X11 prefers xclip", []string{"xclip", "xsel"}, map[string]string{"DISPLAY": ":0"}, "xclip"},
		{"X11 with only xsel", []string{"xsel"}, map[string]string{"DISPLAY": ":0"}, "xsel"},
		{"wl-copy but no Wayland session", []string{"wl-copy"}, map[string]string{"DISPLAY": ":0"}, ""},
		{"xclip but no display", []string{"xclip"}, nil, ""},
		{"nothing installed", nil, map[string]string{"DISPLAY": ":0"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			have := func(name string) bool {
				for _, n := range tt.installed {
					if n == name {
						return true
					}
				}
				return false
			}
			getenv := func(key string) string { return tt.env[key] }

			tool, ok := chooseTool(have, getenv)
			if tt.want == "" {
				if ok {
					t.Errorf("chooseTool() = %q, want none", tool.name)
				}
				return
			}
			if !ok || tool.name != tt.want {
				t.Errorf("chooseTool() = %q (found %v), want %q", tool.name, ok, tt.want)
			}
		})
	}
}

func TestWaitAndClear(t *testing.T) {
	c := &fakeClipboard{text: "fake-password-123"}
	if err := waitAndClear(context.Background(), c, time.Millisecond); err != nil {
		t.Fatalf("waitAndClear() error = %v", err)
	}
	if c.text != "" {
		t.Errorf("clipboard holds %q, want it empty", c.text)
	}
}

func TestWaitAndClearCancelled(t *testing.T) {
	c := &fakeClipboard{text: "fake-password-123"}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // like Ctrl+C before the wait is over

	start := time.Now()
	if err := waitAndClear(ctx, c, time.Hour); err != nil {
		t.Fatalf("waitAndClear() error = %v", err)
	}
	if time.Since(start) > time.Second {
		t.Error("waitAndClear did not stop when cancelled")
	}
	if c.text != "" {
		t.Errorf("clipboard holds %q, want it empty", c.text)
	}
}
