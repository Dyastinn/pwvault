package clipboard

import "testing"

func TestClipToolMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // empty PATH: nothing can be found
	if err := (clipTool{copy: command{name: "wl-copy"}}).Copy("fake-password-123"); err == nil {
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
		{"WSL", []string{"powershell.exe", "xclip"}, map[string]string{"DISPLAY": ":0"}, "powershell.exe"},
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
					t.Errorf("chooseTool() = %q, want none", tool.copy.name)
				}
				return
			}
			if !ok || tool.copy.name != tt.want {
				t.Errorf("chooseTool() = %q (found %v), want %q", tool.copy.name, ok, tt.want)
			}
		})
	}
}

func TestClipToolReadTrimsCRLF(t *testing.T) {
	// printf stands in for PowerShell, which ends its output with "\r\n".
	tool := clipTool{read: command{"printf", []string{"fake-pw\r\n"}}, trimCRLF: true}
	got, err := tool.Read()
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if got != "fake-pw" {
		t.Errorf("Read() = %q, want %q", got, "fake-pw")
	}
}
