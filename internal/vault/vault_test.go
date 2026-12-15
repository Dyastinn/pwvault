package vault

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

// TestParseTags is table-driven: to test a new input, add a row.
func TestParseTags(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    []string
		wantErr string // empty means no error; otherwise the text the error must contain
	}{
		{"two words", "Work SAP", []string{"work", "sap"}, ""},
		{"extra spaces and a duplicate", "  work  work ", []string{"work"}, ""},
		{"empty", "", []string{}, ""},
		{"only spaces", "   ", []string{}, ""},
		{"duplicate in different case", "SAP sap Sap", []string{"sap"}, ""},
		{"keeps first-seen order", "b a b c a", []string{"b", "a", "c"}, ""},
		{"hyphen stays inside a tag", "Remote-Desktop work", []string{"remote-desktop", "work"}, ""},
		{"underscore and digits", "sap_2 q3", []string{"sap_2", "q3"}, ""},
		{"unicode letters", "Café 日本", []string{"café", "日本"}, ""},
		{"slash is rejected", "work sap/hr", nil, `invalid tag "sap/hr"`},
		{"comma is rejected", "work, sap", nil, `invalid tag "work,"`},
		{"hash is rejected", "#work", nil, `invalid tag "#work"`},
		{"quote is rejected", `say"hi`, nil, `invalid tag "say\"hi"`},
	}

	for _, tt := range tests {
		// t.Run names each row, so a failure says which one broke.
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseTags(tt.in)

			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("ParseTags(%q) error = %v, want one containing %s", tt.in, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseTags(%q) unexpected error: %v", tt.in, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseTags(%q) = %#v, want %#v", tt.in, got, tt.want)
			}
		})
	}
}

// TestVaultAddDuplicate checks that a code differing only in case is rejected.
func TestVaultAddDuplicate(t *testing.T) {
	var v Vault
	if err := v.Add(Entry{Code: "GMAIL1"}); err != nil {
		t.Fatalf("first Add: %v", err)
	}

	err := v.Add(Entry{Code: "gmail1"})

	if !errors.Is(err, ErrDuplicateCode) {
		t.Errorf("Add of gmail1: got %v, want ErrDuplicateCode", err)
	}
	if len(v.Entries) != 1 {
		t.Errorf("vault holds %d entries, want 1", len(v.Entries))
	}
}

func TestVaultAddDifferent(t *testing.T) {
	var v Vault
	for _, code := range []string{"GMAIL1", "FB1"} {
		if err := v.Add(Entry{Code: code}); err != nil {
			t.Fatalf("Add %s: %v", code, err)
		}
	}
	if len(v.Entries) != 2 {
		t.Errorf("vault holds %d entries, want 2", len(v.Entries))
	}
	a, b := v.Entries[0], v.Entries[1]
	if a.ID == "" || a.ID == b.ID {
		t.Errorf("IDs not set or not unique: %q, %q", a.ID, b.ID)
	}
	if a.CreatedAt.IsZero() || a.UpdatedAt != a.CreatedAt {
		t.Errorf("times not set: created %v, updated %v", a.CreatedAt, a.UpdatedAt)
	}
}

func TestVaultAddAll(t *testing.T) {
	v := Vault{Entries: []Entry{{Code: "GMAIL1", Password: "fake-1"}}}
	err := v.AddAll([]Entry{
		{Code: "FB1", Password: "fake-2", Tags: []string{"social"}},
		{Code: "SAP11", Password: "fake-3"},
	})
	if err != nil {
		t.Fatalf("AddAll() error = %v", err)
	}
	if len(v.Entries) != 3 {
		t.Fatalf("vault holds %d entries, want 3", len(v.Entries))
	}
	for _, e := range v.Entries[1:] {
		if e.ID == "" || e.CreatedAt.IsZero() {
			t.Errorf("%s: ID or time not set", e.Code)
		}
	}
}

func TestVaultAddAllProblems(t *testing.T) {
	tests := []struct {
		name    string
		entries []Entry
		want    []string // each must appear in the error
		dup     bool     // the error wraps ErrDuplicateCode
	}{
		{"already in the vault", []Entry{{Code: "gmail1", Password: "fake"}}, []string{"entry 1"}, true},
		{"twice in the file", []Entry{{Code: "FB1", Password: "fake"}, {Code: "fb1", Password: "fake"}}, []string{"entry 2"}, true},
		{"no code", []Entry{{Code: " ", Password: "fake"}}, []string{"entry 1: code is required"}, false},
		{"no password", []Entry{{Code: "FB1"}}, []string{"entry 1 (FB1): password is required"}, false},
		{"every problem listed", []Entry{{Code: "FB1"}, {Code: "GMAIL1", Password: "fake"}, {Code: "", Password: "fake"}},
			[]string{"entry 1 (FB1): password", "entry 2", "entry 3: code"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := Vault{Entries: []Entry{{Code: "GMAIL1", Password: "fake-1"}}}
			err := v.AddAll(append(tt.entries, Entry{Code: "OK1", Password: "fake"}))
			if err == nil {
				t.Fatal("AddAll() error = nil, want problems")
			}
			for _, w := range tt.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q does not mention %q", err, w)
				}
			}
			if errors.Is(err, ErrDuplicateCode) != tt.dup {
				t.Errorf("errors.Is(err, ErrDuplicateCode) = %v, want %v", !tt.dup, tt.dup)
			}
			if len(v.Entries) != 1 {
				t.Errorf("vault holds %d entries, want it unchanged (1)", len(v.Entries))
			}
		})
	}
}

func TestVaultFilterCode(t *testing.T) {
	v := Vault{Entries: []Entry{
		{Code: "GMAIL1"},
		{Code: "GMAIL2"},
		{Code: "WORK-Gmail"},
		{Code: "FB1"},
	}}

	tests := []struct {
		text string
		want []string
	}{
		{"gmail", []string{"GMAIL1", "GMAIL2", "WORK-Gmail"}},
		{"GMAIL1", []string{"GMAIL1"}},
		{"ail2", []string{"GMAIL2"}},
		{"fb", []string{"FB1"}},
		{"bank", nil},
		{"", []string{"GMAIL1", "GMAIL2", "WORK-Gmail", "FB1"}},
	}
	for _, tt := range tests {
		var got []string
		for _, e := range v.FilterCode(tt.text) {
			got = append(got, e.Code)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("FilterCode(%q) = %v, want %v", tt.text, got, tt.want)
		}
	}
}

func TestVaultFind(t *testing.T) {
	v := Vault{Entries: []Entry{
		{Code: "GMAIL1"},
		{Code: "GMAIL12"},
		{Code: "WORK-Gmail"},
		{Code: "FB1"},
		{Code: "bank"},
		{Code: "bank-old"},
	}}

	tests := []struct {
		name  string
		query string
		want  []string
	}{
		{"exact beats partial", "GMAIL1", []string{"GMAIL1"}},
		{"exact ignores case", "gmail1", []string{"GMAIL1"}},
		{"exact when also a prefix", "bank", []string{"bank"}},
		{"one partial match", "fb", []string{"FB1"}},
		{"several partial matches", "gmail", []string{"GMAIL1", "GMAIL12", "WORK-Gmail"}},
		{"no match", "paypal", nil},
		{"empty query", "", nil},
		{"spaces only", "  ", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, e := range v.Find(tt.query) {
				got = append(got, e.Code)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Find(%q) = %v, want %v", tt.query, got, tt.want)
			}
		})
	}
}

func TestVaultFindOne(t *testing.T) {
	v := Vault{Entries: []Entry{
		{Code: "GMAIL1"},
		{Code: "GMAIL2"},
		{Code: "bank"},
		{Code: "bank-old"},
	}}

	tests := []struct {
		name      string
		query     string
		want      string
		wantErr   error
		wantCodes []string // set when an *AmbiguousError is expected
	}{
		{"exact", "gmail1", "GMAIL1", nil, nil},
		{"exact beats partial", "bank", "bank", nil, nil},
		{"one partial match", "old", "bank-old", nil, nil},
		{"no match", "paypal", "", ErrNotFound, nil},
		{"empty query", "", "", ErrNotFound, nil},
		{"several matches", "gmail", "", nil, []string{"GMAIL1", "GMAIL2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := v.FindOne(tt.query)

			if tt.wantCodes != nil {
				var amb *AmbiguousError
				if !errors.As(err, &amb) {
					t.Fatalf("FindOne(%q) error = %v, want *AmbiguousError", tt.query, err)
				}
				if !reflect.DeepEqual(amb.Codes, tt.wantCodes) {
					t.Errorf("codes = %v, want %v", amb.Codes, tt.wantCodes)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("FindOne(%q) error = %v, want %v", tt.query, err, tt.wantErr)
			}
			if got.Code != tt.want {
				t.Errorf("FindOne(%q) = %q, want %q", tt.query, got.Code, tt.want)
			}
		})
	}
}

func TestVaultRemove(t *testing.T) {
	tests := []struct {
		name    string
		code    string
		want    []string // codes left afterwards
		wantErr error
	}{
		{"found", "GMAIL2", []string{"GMAIL1", "FB1"}, nil},
		{"found with different case", "gmail1", []string{"GMAIL2", "FB1"}, nil},
		{"not found", "paypal", []string{"GMAIL1", "GMAIL2", "FB1"}, ErrNotFound},
		{"partial code is not enough", "gmail", []string{"GMAIL1", "GMAIL2", "FB1"}, ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := Vault{Entries: []Entry{{Code: "GMAIL1"}, {Code: "GMAIL2"}, {Code: "FB1"}}}

			err := v.Remove(tt.code)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Remove(%q) error = %v, want %v", tt.code, err, tt.wantErr)
			}
			var got []string
			for _, e := range v.Entries {
				got = append(got, e.Code)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("after Remove(%q) codes = %v, want %v", tt.code, got, tt.want)
			}
		})
	}
}

func TestVaultFilterTags(t *testing.T) {
	v := Vault{Entries: []Entry{
		{Code: "GMAIL1", Tags: []string{"personal", "email"}},
		{Code: "WORK1", Tags: []string{"work", "email"}},
		{Code: "FB1", Tags: []string{"personal", "social"}},
	}}

	tests := []struct {
		tags []string
		want []string
	}{
		{[]string{"email"}, []string{"GMAIL1", "WORK1"}},
		{[]string{"personal", "email"}, []string{"GMAIL1"}},
		{[]string{"bank"}, nil},
		{nil, []string{"GMAIL1", "WORK1", "FB1"}},
	}
	for _, tt := range tests {
		var got []string
		for _, e := range v.FilterTags(tt.tags) {
			got = append(got, e.Code)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("FilterTags(%v) = %v, want %v", tt.tags, got, tt.want)
		}
	}
}

func TestVaultUpdate(t *testing.T) {
	old := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name      string
		code      string
		fn        func(*Entry)
		wantErr   error
		wantCodes []string // codes afterwards
		wantNotes string   // notes of the first entry afterwards
	}{
		{"change notes", "GMAIL1", func(e *Entry) { e.Notes = "home" }, nil, []string{"GMAIL1", "FB1"}, "home"},
		{"code in different case", "gmail1", func(e *Entry) { e.Notes = "home" }, nil, []string{"GMAIL1", "FB1"}, "home"},
		{"rename the code", "GMAIL1", func(e *Entry) { e.Code = "GMAIL9" }, nil, []string{"GMAIL9", "FB1"}, "old"},
		{"same code, new case", "GMAIL1", func(e *Entry) { e.Code = "Gmail1" }, nil, []string{"Gmail1", "FB1"}, "old"},
		{"not found", "paypal", func(e *Entry) { e.Notes = "home" }, ErrNotFound, []string{"GMAIL1", "FB1"}, "old"},
		{"partial code is not enough", "gmail", func(e *Entry) { e.Notes = "home" }, ErrNotFound, []string{"GMAIL1", "FB1"}, "old"},
		{"rename to an existing code", "GMAIL1", func(e *Entry) { e.Code = "fb1"; e.Notes = "home" }, ErrDuplicateCode, []string{"GMAIL1", "FB1"}, "old"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := Vault{Entries: []Entry{
				{Code: "GMAIL1", Notes: "old", UpdatedAt: old},
				{Code: "FB1", Notes: "other", UpdatedAt: old},
			}}

			err := v.Update(tt.code, tt.fn)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update(%q) error = %v, want %v", tt.code, err, tt.wantErr)
			}

			var codes []string
			for _, e := range v.Entries {
				codes = append(codes, e.Code)
			}
			if !reflect.DeepEqual(codes, tt.wantCodes) {
				t.Errorf("codes = %v, want %v", codes, tt.wantCodes)
			}
			if got := v.Entries[0].Notes; got != tt.wantNotes {
				t.Errorf("notes = %q, want %q", got, tt.wantNotes)
			}

			// Only a successful update moves UpdatedAt.
			moved := v.Entries[0].UpdatedAt.After(old)
			if moved != (tt.wantErr == nil) {
				t.Errorf("UpdatedAt moved = %v, want %v", moved, tt.wantErr == nil)
			}
			if other := v.Entries[1]; other.Notes != "other" || !other.UpdatedAt.Equal(old) {
				t.Errorf("other entry changed: %+v", other)
			}
		})
	}
}
