package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Dyastinn/pwvault/internal/vault"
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

func TestRunGetArgs(t *testing.T) {
	// Must fail before openVault, so no prompt and no vault are needed.
	for _, args := range [][]string{{"gmail1", "-x"}, {"gmail1", "fb1"}, {"-l"}} {
		if err := run(args); err == nil {
			t.Errorf("run(%q) error = nil, want an error", args)
		}
	}
}

func TestWaitForEnter(t *testing.T) {
	if err := waitForEnter(context.Background(), strings.NewReader("\n")); err != nil {
		t.Errorf("Enter: error = %v, want nil", err)
	}

	r, w := io.Pipe() // nothing is ever written, like a user who never presses Enter
	defer w.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if err := waitForEnter(ctx, r); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("no Enter: error = %v, want context.DeadlineExceeded", err)
	}

	if err := waitForEnter(context.Background(), strings.NewReader("")); err == nil {
		t.Error("closed input: error = nil, want an error")
	}
}

func TestRunPasswdArgs(t *testing.T) {
	// Must fail before openVault, so no prompt and no vault are needed.
	if err := run([]string{"passwd", "extra"}); err == nil {
		t.Error("run(passwd extra) error = nil, want usage error")
	}
}

func TestRunClearArgs(t *testing.T) {
	// Bad arguments must fail before stdin is read, so the test never blocks.
	for _, args := range [][]string{{"__clear"}, {"__clear", "abc"}, {"__clear", "0"}, {"__clear", "-5"}, {"__clear", "2", "extra"}} {
		if err := run(args); err == nil {
			t.Errorf("run(%q) error = nil, want an error", args)
		}
	}
}

func TestRunInstallArgs(t *testing.T) {
	// Extra words must fail before anything is copied or changed.
	for _, args := range [][]string{{"install", "extra"}, {"uninstall", "extra"}} {
		if err := run(args); err == nil {
			t.Errorf("run(%q) error = nil, want a usage error", args)
		}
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

// samePtr reports whether a and b are both nil or point to equal strings.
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

func TestEditApply(t *testing.T) {
	tests := []struct {
		name      string
		req       editRequest
		wantNotes string
		wantTags  []string
		wantPass  string
	}{
		{"notes only", editRequest{Notes: ptr("home")}, "home", []string{"old"}, "old-pw"},
		{"clear notes", editRequest{Notes: ptr("")}, "", []string{"old"}, "old-pw"},
		{"tags only", editRequest{Tags: ptr("a b")}, "old notes", []string{"a", "b"}, "old-pw"},
		{"password only", editRequest{Password: true}, "old notes", []string{"old"}, "new-pw"},
		{"all three", editRequest{Notes: ptr("home"), Tags: ptr("a b"), Password: true}, "home", []string{"a", "b"}, "new-pw"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := vault.Entry{Notes: "old notes", Tags: []string{"old"}, Password: "old-pw"}

			tt.req.apply(&e, []string{"a", "b"}, "new-pw")

			if e.Notes != tt.wantNotes || !slices.Equal(e.Tags, tt.wantTags) || e.Password != tt.wantPass {
				t.Errorf("entry = notes %q, tags %v, password %q; want %q, %v, %q",
					e.Notes, e.Tags, e.Password, tt.wantNotes, tt.wantTags, tt.wantPass)
			}
		})
	}
}

func TestChangedFields(t *testing.T) {
	before := vault.Entry{Code: "GMAIL1", Username: "me", Password: "pw", Notes: "n", Tags: []string{"a"}}
	tests := []struct {
		name   string
		change func(*vault.Entry)
		want   []string
	}{
		{"nothing", func(e *vault.Entry) {}, nil},
		{"same value again", func(e *vault.Entry) { e.Notes = "n" }, nil},
		{"code", func(e *vault.Entry) { e.Code = "GMAIL9" }, []string{"code"}},
		{"username and tags", func(e *vault.Entry) { e.Username = "you"; e.Tags = []string{"b"} }, []string{"username", "tags"}},
		{"password", func(e *vault.Entry) { e.Password = "new" }, []string{"password"}},
		{"tags cleared", func(e *vault.Entry) { e.Tags = []string{} }, []string{"tags"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			after := before
			after.Tags = slices.Clone(before.Tags)
			tt.change(&after)
			if got := changedFields(before, after); !slices.Equal(got, tt.want) {
				t.Errorf("changedFields = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseInterspersed(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantWords []string
		wantP     bool
		wantT     string
	}{
		{"code first", []string{"gmail1", "-p", "-t", "a b"}, []string{"gmail1"}, true, "a b"},
		{"flags first", []string{"-p", "-t", "a b", "gmail1"}, []string{"gmail1"}, true, "a b"},
		{"code in the middle", []string{"-t", "x", "gmail1", "-p"}, []string{"gmail1"}, true, "x"},
		{"no flags", []string{"gmail1"}, []string{"gmail1"}, false, ""},
		{"no code", []string{"-p"}, nil, true, ""},
		{"two words", []string{"a", "-p", "b"}, []string{"a", "b"}, true, ""},
		{"nothing", nil, nil, false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := flag.NewFlagSet("test", flag.ContinueOnError)
			p := fs.Bool("p", false, "")
			tags := fs.String("t", "", "")

			words, err := parseInterspersed(fs, tt.args)
			if err != nil {
				t.Fatalf("error = %v, want nil", err)
			}
			if !slices.Equal(words, tt.wantWords) {
				t.Errorf("words = %q, want %q", words, tt.wantWords)
			}
			if *p != tt.wantP {
				t.Errorf("-p = %v, want %v", *p, tt.wantP)
			}
			if *tags != tt.wantT {
				t.Errorf("-t = %q, want %q", *tags, tt.wantT)
			}
		})
	}
}

func TestParseInterspersedUnknownFlag(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	if _, err := parseInterspersed(fs, []string{"gmail1", "-x"}); err == nil {
		t.Error("error = nil, want unknown flag error")
	}
}

func TestParseImport(t *testing.T) {
	data := `[
		{"Code": "GMAIL1", "Username": "jane", "Password": "fake-1", "Notes": "Main email", "Tags": ["Personal", "email", "email"]},
		{"Code": "FB1", "Username": "", "Password": "fake-2", "Notes": "", "Tags": []}
	]`
	got, err := parseImport([]byte(data))
	if err != nil {
		t.Fatalf("parseImport() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d entries, want 2", len(got))
	}
	if got[0].Code != "GMAIL1" || got[0].Username != "jane" || got[0].Password != "fake-1" || got[0].Notes != "Main email" {
		t.Errorf("entry 1 = %+v", got[0])
	}
	if !slices.Equal(got[0].Tags, []string{"personal", "email"}) {
		t.Errorf("entry 1 tags = %q, want [personal email]", got[0].Tags)
	}
	if got[1].Code != "FB1" || got[1].Username != "" || len(got[1].Tags) != 0 {
		t.Errorf("entry 2 = %+v", got[1])
	}
}

func TestParseImportErrors(t *testing.T) {
	const ok = `"Code": "FB1", "Username": "", "Password": "fake", "Notes": ""`
	tests := []struct {
		name string
		data string
		want string // must appear in the error
	}{
		{"not JSON", `Code=FB1`, "not a JSON list"},
		{"an object, not a list", `{` + ok + `, "Tags": []}`, "not a JSON list"},
		{"text after the list", `[{` + ok + `, "Tags": []}] extra`, "more text"},
		{"empty list", `[]`, "no entries"},
		{"missing keys", `[{"Code": "FB1", "Password": "fake"}]`, "entry 1: missing Username, Notes, Tags"},
		{"null counts as missing", `[{` + ok + `, "Tags": null}]`, "entry 1: missing Tags"},
		{"unknown key", `[{` + ok + `, "Tags": [], "Pasword": "x"}]`, "Pasword"},
		{"tags as text", `[{` + ok + `, "Tags": "work"}]`, "not a JSON list"},
		{"number instead of text", `[{"Code": 1, "Username": "", "Password": "fake", "Notes": "", "Tags": []}]`, "not a JSON list"},
		{"tag with a space", `[{` + ok + `, "Tags": ["work sap"]}]`, `entry 1 (FB1): tag "work sap" has a space`},
		{"bad tag", `[{` + ok + `, "Tags": ["a,b"]}]`, `entry 1 (FB1): invalid tag`},
		{"second entry named", `[{` + ok + `, "Tags": []}, {"Code": "X"}]`, "entry 2: missing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseImport([]byte(tt.data))
			if err == nil {
				t.Fatal("parseImport() error = nil, want an error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %q does not mention %q", err, tt.want)
			}
		})
	}
}

func TestRunImportArgs(t *testing.T) {
	// Must fail before reading a file or asking for the master password.
	for _, args := range [][]string{{"import"}, {"import", "a.json", "b.json"}} {
		if err := run(args); err == nil {
			t.Errorf("run(%q) error = nil, want a usage error", args)
		}
	}
}
