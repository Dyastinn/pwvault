// Package vault holds the password entries and the rules for changing them.
// It never prints, prompts or exits; the CLI does that.
package vault

import (
	"strings"
	"time"
)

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

// ParseTags splits text like "Work SAP" into lowercase tags with no duplicates.
func ParseTags(text string) []string {
	tags := []string{}
	seen := make(map[string]bool)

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
