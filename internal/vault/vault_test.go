package vault

import (
	"reflect"
	"testing"
)

// TestParseTags is a table-driven test: one list of cases, one loop that runs
// them all. To test a new input, add a row instead of writing a new test.
func TestParseTags(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"two words", "Work SAP", []string{"work", "sap"}},
		{"extra spaces and a duplicate", "  work  work ", []string{"work"}},
		{"empty", "", []string{}},
		{"only spaces", "   ", []string{}},
		{"duplicate in different case", "SAP sap Sap", []string{"sap"}},
		{"keeps first-seen order", "b a b c a", []string{"b", "a", "c"}},
		{"hyphen stays inside a tag", "Remote-Desktop work", []string{"remote-desktop", "work"}},
	}

	for _, tt := range tests {
		// t.Run gives each row its own name in the output, so a failure says
		// exactly which row broke.
		t.Run(tt.name, func(t *testing.T) {
			got := ParseTags(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseTags(%q) = %#v, want %#v", tt.in, got, tt.want)
			}
		})
	}
}
