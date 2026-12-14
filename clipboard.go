package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// Clipboard puts text on the system clipboard; it is an interface so tests can use a fake.
type Clipboard interface {
	Copy(text string) error
	Read() (string, error)
}

// command is a program and its arguments.
type command struct {
	name string
	args []string
}

// run starts c with stdin as its input and returns what it printed.
func (c command) run(stdin string) ([]byte, error) {
	cmd := exec.Command(c.name, c.args...)
	cmd.Stdin = strings.NewReader(stdin)
	return cmd.Output()
}

// clipTool is the pair of programs that copy to and read from the clipboard.
type clipTool struct {
	copy     command // gets the text on stdin, never as an argument
	read     command
	trimCRLF bool // PowerShell adds "\r\n" after the text
}

// Copy puts text on the clipboard.
func (t clipTool) Copy(text string) error {
	if _, err := t.copy.run(text); err != nil {
		return fmt.Errorf("copy to clipboard with %s: %w", t.copy.name, err)
	}
	return nil
}

// Read returns the text on the clipboard.
func (t clipTool) Read() (string, error) {
	out, err := t.read.run("")
	if err != nil {
		return "", fmt.Errorf("read clipboard with %s: %w", t.read.name, err)
	}
	text := string(out)
	if t.trimCRLF {
		text = strings.TrimSuffix(text, "\r\n")
	}
	return text, nil
}

// newClipboard returns the clipboard for this system.
func newClipboard() (Clipboard, error) {
	switch runtime.GOOS {
	case "linux":
		return linuxClipboard()
	case "windows":
		return windowsClipboard()
	case "darwin":
		return macClipboard()
	}
	return nil, fmt.Errorf("the clipboard is not supported on %s: pwvault runs on Linux and Windows", runtime.GOOS)
}

// linuxClipboard picks the clipboard program installed on this Linux machine, including WSL.
func linuxClipboard() (Clipboard, error) {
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

// waylandTool uses wl-copy and wl-paste.
func waylandTool() clipTool {
	return clipTool{copy: command{"wl-copy", nil}, read: command{"wl-paste", []string{"-n"}}}
}

// xclipTool uses xclip on X11.
func xclipTool() clipTool {
	return clipTool{
		copy: command{"xclip", []string{"-selection", "clipboard"}},
		read: command{"xclip", []string{"-selection", "clipboard", "-o"}},
	}
}

// xselTool uses xsel on X11.
func xselTool() clipTool {
	return clipTool{
		copy: command{"xsel", []string{"--clipboard", "--input"}},
		read: command{"xsel", []string{"--clipboard", "--output"}},
	}
}

// chooseTool picks the clipboard tool for this machine; have and getenv are parameters so tests can fake it.
// Only tested on real machines with Fedora (Wayland) and WSL.
func chooseTool(have func(name string) bool, getenv func(key string) string) (clipTool, bool) {
	wayland := getenv("WAYLAND_DISPLAY") != ""
	x11 := getenv("DISPLAY") != ""

	switch {
	case have("powershell.exe"): // WSL
		return windowsTool(), true
	case wayland && have("wl-copy"):
		return waylandTool(), true
	case x11 && have("xclip"):
		return xclipTool(), true
	case x11 && have("xsel"):
		return xselTool(), true
	}
	return clipTool{}, false
}

// windowsClipboard returns the clipboard for Windows.
func windowsClipboard() (Clipboard, error) {
	return windowsTool(), nil
}

// windowsTool uses PowerShell, on Windows or inside WSL.
func windowsTool() clipTool {
	powershell := func(script string) command {
		return command{"powershell.exe", []string{"-NoProfile", "-NonInteractive", "-Command", script}}
	}
	return clipTool{copy: powershell(winCopyScript()), read: powershell("Get-Clipboard"), trimCRLF: true}
}

// winCopyScript copies stdin to the Windows clipboard, marked to stay out of clipboard history and cloud sync.
// Empty input empties the clipboard instead, so the clear leaves no blank history entry.
func winCopyScript() string {
	return strings.Join([]string{
		`$ErrorActionPreference = 'Stop'`,
		`Add-Type -AssemblyName System.Windows.Forms`,
		`$buf = [IO.MemoryStream]::new()`,
		`[Console]::OpenStandardInput().CopyTo($buf)`,
		`$text = [Text.Encoding]::UTF8.GetString($buf.ToArray())`,
		`if ($text.Length -eq 0) { [Windows.Forms.Clipboard]::Clear(); exit 0 }`,
		`$data = [Windows.Forms.DataObject]::new()`,
		`$data.SetText($text)`,
		`foreach ($f in 'ExcludeClipboardContentFromMonitorProcessing', 'CanIncludeInClipboardHistory', 'CanUploadToCloudClipboard') ` +
			`{ $data.SetData($f, [IO.MemoryStream]::new([byte[]](0, 0, 0, 0))) }`,
		`[Windows.Forms.Clipboard]::SetDataObject($data, $true, 10, 100)`,
	}, "; ") // one line: WSL passes it to Windows unchanged
}

// macClipboard reports that macOS is not supported: it would need pbcopy and pbpaste.
func macClipboard() (Clipboard, error) {
	return nil, errors.New("macOS is not supported: pwvault runs on Linux and Windows")
}

// waitAndClear waits until d has passed or ctx is cancelled, then empties the clipboard.
// It reports whether the clipboard still held password just before.
func waitAndClear(ctx context.Context, c Clipboard, d time.Duration, password string) (bool, error) {
	select {
	case <-time.After(d):
	case <-ctx.Done():
	}
	got, readErr := c.Read()
	if err := c.Copy(""); err != nil {
		return false, err
	}
	if readErr != nil {
		return false, readErr
	}
	return got == password, nil
}
