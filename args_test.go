package main

import (
	"flag"
	"io"
	"slices"
	"testing"
)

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
