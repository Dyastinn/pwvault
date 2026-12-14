package main

import (
	"fmt"
	"testing"
)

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

func TestParseEdit(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantCode  string
		wantPass  bool
		wantNotes *string // nil: -n not given
		wantTags  *string // nil: -t not given
	}{
		{"no flags", []string{"gmail1"}, "gmail1", false, nil, nil},
		{"tags and password", []string{"gmail1", "-t", "a b", "-p"}, "gmail1", true, nil, ptr("a b")},
		{"flags before code", []string{"-p", "-n", "home", "gmail1"}, "gmail1", true, ptr("home"), nil},
		{"empty tags clears", []string{"gmail1", "-t", ""}, "gmail1", false, nil, ptr("")},
		{"empty notes clears", []string{"-n", "", "gmail1"}, "gmail1", false, ptr(""), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseEdit(tt.args)
			if err != nil {
				t.Fatalf("error = %v, want nil", err)
			}
			if got.Code != tt.wantCode || got.Password != tt.wantPass {
				t.Errorf("code, password = %q, %v; want %q, %v", got.Code, got.Password, tt.wantCode, tt.wantPass)
			}
			if !samePtr(got.Notes, tt.wantNotes) {
				t.Errorf("notes = %s, want %s", show(got.Notes), show(tt.wantNotes))
			}
			if !samePtr(got.Tags, tt.wantTags) {
				t.Errorf("tags = %s, want %s", show(got.Tags), show(tt.wantTags))
			}
		})
	}
}

func TestParseEditErrors(t *testing.T) {
	for _, args := range [][]string{nil, {"-p"}, {"a", "b"}, {"gmail1", "-x"}} {
		if _, err := parseEdit(args); err == nil {
			t.Errorf("parseEdit(%q) error = nil, want an error", args)
		}
	}
}

func ptr(s string) *string { return &s }

// samePtr reports whether both are nil, or both point to equal strings.
func samePtr(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// show prints a *string for test messages.
func show(p *string) string {
	if p == nil {
		return "not given"
	}
	return fmt.Sprintf("%q", *p)
}
