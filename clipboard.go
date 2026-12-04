package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Clipboard puts text on the system clipboard.
// It is an interface so tests can use a fake instead of the real clipboard.
type Clipboard interface {
	Copy(text string) error
}

// clipTool is a program that copies its standard input to the clipboard.
type clipTool struct {
	name string
	args []string
}

// Copy sends text to the tool on stdin, never as an argument.
func (t clipTool) Copy(text string) error {
	cmd := exec.Command(t.name, t.args...)
	cmd.Stdin = strings.NewReader(text)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("copy to clipboard with %s: %w", t.name, err)
	}
	return nil
}

// chooseTool picks the first clipboard program that suits this machine.
// Only tested on Fedora (Wayland); the other cases are untested on real machines.
// have and getenv are parameters so tests can fake the machine; newClipboard passes the real ones.
func chooseTool(have func(name string) bool, getenv func(key string) string) (clipTool, bool) {
	wayland := getenv("WAYLAND_DISPLAY") != ""
	x11 := getenv("DISPLAY") != ""

	switch {
	case have("clip.exe"):
		return clipTool{name: "clip.exe"}, true
	case wayland && have("wl-copy"):
		return clipTool{name: "wl-copy"}, true
	case x11 && have("xclip"):
		return clipTool{name: "xclip", args: []string{"-selection", "clipboard"}}, true
	case x11 && have("xsel"):
		return clipTool{name: "xsel", args: []string{"--clipboard", "--input"}}, true
	}
	return clipTool{}, false
}

// newClipboard returns the clipboard for this machine.
func newClipboard() (Clipboard, error) {
	have := func(name string) bool {
		_, err := exec.LookPath(name)
		return err == nil
	}
	tool, ok := chooseTool(have, os.Getenv)
	if !ok {
		return nil, errors.New("no clipboard program found: install wl-clipboard (Wayland), xclip or xsel (X11)")
	}
	return tool, nil
}

// waitAndClear blocks until d has passed or ctx is cancelled, then empties the clipboard.
func waitAndClear(ctx context.Context, c Clipboard, d time.Duration) error {
	select {
	case <-time.After(d):
	case <-ctx.Done():
	}
	return c.Copy("")
}
