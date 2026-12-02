// Package vault holds the password entries and the rules for changing them.
// It never prints, prompts or exits; the CLI does that.
package vault

import (
	"strings"
	"time"
)

// Entry is one saved account, looked up by its Code.
type Entry struct {
	ID        string // random uuid, set by Add, never shown or typed
	Code      string // what you type, e.g. "GMAIL1"; unique ignoring case
	Username  string
	Password  string // copied to the clipboard, never printed
	Notes     string
	Tags      []string // lowercase, no duplicates, no spaces
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ParseTags turns text typed by a person, like "Work SAP", into a clean tag
// list: split on spaces, lowercased, no duplicates, in first-seen order.
// Empty text gives an empty list.
func ParseTags(text string) []string {
	tags := []string{} // not nil, so it is stored as [] and not null
	seen := make(map[string]bool)

	// strings.Fields splits on any run of whitespace and drops empty pieces.
	for _, word := range strings.Fields(text) {
		tag := strings.ToLower(word)
		if seen[tag] {
			continue
		}
		seen[tag] = true
		tags = append(tags, tag)
	}
	return tags
}
