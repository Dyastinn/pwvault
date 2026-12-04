package main

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Dyastinn/pwvault/internal/vault"
)

func TestParseLsArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    lsFilter
		wantErr bool
	}{
		{"no flags", nil, lsFilter{Tags: []string{}}, false},
		{"code", []string{"-c", "gmail"}, lsFilter{Code: "gmail", Tags: []string{}}, false},
		{"code keeps its case", []string{"-c", " GMail "}, lsFilter{Code: "GMail", Tags: []string{}}, false},
		{"one tag", []string{"-t", "email"}, lsFilter{Tags: []string{"email"}}, false},
		{"messy tags", []string{"-t", "Personal  Email personal"}, lsFilter{Tags: []string{"personal", "email"}}, false},
		{"both, any order", []string{"-t", "email", "-c", "gmail"}, lsFilter{Code: "gmail", Tags: []string{"email"}}, false},
		{"empty values", []string{"-c", "", "-t", ""}, lsFilter{Tags: []string{}}, false},
		{"-c without value", []string{"-c"}, lsFilter{}, true},
		{"-t without value", []string{"-t"}, lsFilter{}, true},
		{"unquoted second word", []string{"-t", "personal", "email"}, lsFilter{}, true},
		{"bad tag", []string{"-t", "a.b"}, lsFilter{}, true},
		{"unknown flag", []string{"-s", "x"}, lsFilter{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseLsArgs(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestPrintEntries(t *testing.T) {
	when := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	entries := []vault.Entry{
		{Code: "GMAIL1", Username: "jane", Password: "secret-one", Notes: "Main email", Tags: []string{"personal", "email"}, UpdatedAt: when},
		{Code: "FB1", Username: "jane.doe", Password: "secret-two", Notes: "Facebook", Tags: []string{"personal", "social"}, UpdatedAt: when},
	}

	var out bytes.Buffer
	if err := printEntries(&out, entries); err != nil {
		t.Fatalf("printEntries: %v", err)
	}
	got := out.String()
	t.Logf("table:\n%s", got) // shown by go test -v

	// Passwords must never appear.
	if strings.Contains(got, "secret") {
		t.Errorf("output contains a password:\n%s", got)
	}

	// The columns line up: every line has TAGS-column text starting at the
	// same position as the TAGS header.
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want 3 (header + 2 entries):\n%s", len(lines), got)
	}
	tagsCol := strings.Index(lines[0], "TAGS")
	for _, want := range []struct {
		line int
		text string
	}{{1, "personal, email"}, {2, "personal, social"}} {
		if idx := strings.Index(lines[want.line], want.text); idx != tagsCol {
			t.Errorf("line %d: %q starts at column %d, want %d\n%s", want.line, want.text, idx, tagsCol, got)
		}
	}
}
