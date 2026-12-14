package main

import "testing"

func TestRunHelp(t *testing.T) {
	for _, arg := range []string{"help", "-h", "--help"} {
		if err := run([]string{arg}); err != nil {
			t.Errorf("run(%q) error = %v, want nil", arg, err)
		}
	}
}

func TestRunUnknownFlag(t *testing.T) {
	// Must fail before openVault, so no prompt and no vault are needed.
	for _, arg := range []string{"-x", "--version"} {
		if err := run([]string{arg}); err == nil {
			t.Errorf("run(%q) error = nil, want unknown flag error", arg)
		}
	}
}

func TestRunNoArgs(t *testing.T) {
	if err := run(nil); err == nil {
		t.Error("run(nil) error = nil, want missing command error")
	}
}
