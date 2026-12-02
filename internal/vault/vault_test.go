package vault

import (
	"reflect"
	"strings"
	"testing"
)

// TestParseTags is a table-driven test: one list of cases, one loop that runs
// them all. To test a new input, add a row instead of writing a new test.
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
		// t.Run gives each row its own name in the output, so a failure says
		// exactly which row broke.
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
