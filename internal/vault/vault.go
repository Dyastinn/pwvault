// Package vault holds the password entries and the rules for changing them.
// It never prints, prompts or exits; the CLI does that.
package vault

import "time"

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
