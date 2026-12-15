package clipboard

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// New returns the clipboard program installed on this Linux machine, including WSL.
func New() (Clipboard, error) {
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
		return powershellTool(), true
	case wayland && have("wl-copy"):
		return waylandTool(), true
	case x11 && have("xclip"):
		return xclipTool(), true
	case x11 && have("xsel"):
		return xselTool(), true
	}
	return clipTool{}, false
}

// powershellTool uses PowerShell from inside WSL, where the Windows clipboard cannot be called directly.
func powershellTool() clipTool {
	powershell := func(script string) command {
		return command{"powershell.exe", []string{"-NoProfile", "-NonInteractive", "-Command", script}}
	}
	return clipTool{copy: powershell(winCopyScript()), read: powershell("Get-Clipboard"), trimCRLF: true}
}

// winCopyScript copies stdin to the Windows clipboard, marked to stay out of clipboard history and cloud sync.
// The lines are joined with "; " into one line, which WSL passes to Windows unchanged.
func winCopyScript() string {
	return strings.Join([]string{
		`$ErrorActionPreference = 'Stop'`, // any error makes PowerShell exit with a failure
		`Add-Type -AssemblyName System.Windows.Forms`,

		// Read the text from stdin as UTF-8.
		`$buf = [IO.MemoryStream]::new()`,
		`[Console]::OpenStandardInput().CopyTo($buf)`,
		`$text = [Text.Encoding]::UTF8.GetString($buf.ToArray())`,

		// No text means clear: empty the clipboard, so no blank entry lands in history.
		`if ($text.Length -eq 0) { [Windows.Forms.Clipboard]::Clear(); exit 0 }`,

		// The text, plus three markers set to 0 that keep it out of history, cloud sync and clipboard watchers.
		`$data = [Windows.Forms.DataObject]::new()`,
		`$data.SetText($text)`,
		`$no = [byte[]](0, 0, 0, 0)`,
		`$data.SetData('ExcludeClipboardContentFromMonitorProcessing', [IO.MemoryStream]::new($no))`,
		`$data.SetData('CanIncludeInClipboardHistory', [IO.MemoryStream]::new($no))`,
		`$data.SetData('CanUploadToCloudClipboard', [IO.MemoryStream]::new($no))`,

		// Keep it after PowerShell exits; retry up to 10 times, 100 ms apart, if the clipboard is busy.
		`[Windows.Forms.Clipboard]::SetDataObject($data, $true, 10, 100)`,
	}, "; ")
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
