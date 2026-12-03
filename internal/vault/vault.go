// Package vault holds the password entries and the rules for changing them.
// It never prints, prompts or exits; the CLI does that.
package vault

import (
	"fmt"
	"strings"
	"time"
	"unicode"
)

// Vault holds all entries and the rules for the list as a whole.
type Vault struct {
	Entries []Entry
}

// Add appends e, or returns ErrDuplicateCode if its code exists (ignoring case).
func (v *Vault) Add(e Entry) error {
	for _, existing := range v.Entries {
		if strings.EqualFold(existing.Code, e.Code) {
			return fmt.Errorf("add %q: %w", e.Code, ErrDuplicateCode)
		}
	}
	v.Entries = append(v.Entries, e)
	return nil
}

// Entry is one saved account.
type Entry struct {
	ID        string // random uuid
	Code      string
	Username  string
	Password  string
	Notes     string
	Tags      []string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ParseTags splits text like "Work SAP" on spaces into lowercase tags with no
// duplicates. A tag may hold only letters, digits, - and _; any other
// character is an error that names the tag.
func ParseTags(text string) ([]string, error) {
	tags := []string{} // not nil, so it is stored as [] and not null
	seen := make(map[string]bool)

	for _, word := range strings.Fields(text) {
		if strings.IndexFunc(word, isBadTagRune) >= 0 {
			return nil, fmt.Errorf("invalid tag %q: use letters, digits, - or _", word)
		}
		tag := strings.ToLower(word)
		if seen[tag] {
			continue
		}
		seen[tag] = true
		tags = append(tags, tag)
	}
	return tags, nil
}

// isBadTagRune reports whether r is not allowed inside a tag.
func isBadTagRune(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_'
}
