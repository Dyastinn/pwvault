// Package vault holds the password entries and the rules for changing them.
// It never prints, prompts or exits; the CLI does that.
package vault

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
)

// Vault holds all entries and the rules for the list as a whole.
type Vault struct {
	Entries []Entry
}

// Entry is one saved account.
type Entry struct {
	ID        string // uuid v7: time first, then random
	Code      string
	Username  string
	Password  string
	Notes     string
	Tags      []string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Add sets e's ID and times and appends it, or returns ErrDuplicateCode if the code exists in any case.
func (v *Vault) Add(e Entry) error {
	for _, existing := range v.Entries {
		if strings.EqualFold(existing.Code, e.Code) {
			return fmt.Errorf("add %q: %w", e.Code, ErrDuplicateCode)
		}
	}
	id, err := uuid.NewV7() // time first, then random bits: sorts by creation
	if err != nil {
		return fmt.Errorf("add %q: new id: %w", e.Code, err)
	}
	e.ID = id.String()
	e.CreatedAt = time.Now().UTC()
	e.UpdatedAt = e.CreatedAt
	v.Entries = append(v.Entries, e)
	return nil
}

// AddAll adds every entry, or none: it returns every problem (missing code or password, duplicate code) joined, leaving v unchanged.
func (v *Vault) AddAll(entries []Entry) error {
	trial := Vault{Entries: slices.Clone(v.Entries)} // try on a copy, so a problem changes nothing
	var problems []error
	for i, e := range entries {
		switch {
		case strings.TrimSpace(e.Code) == "":
			problems = append(problems, fmt.Errorf("entry %d: code is required", i+1))
		case e.Password == "":
			problems = append(problems, fmt.Errorf("entry %d (%s): password is required", i+1, e.Code))
		default:
			if err := trial.Add(e); err != nil {
				problems = append(problems, fmt.Errorf("entry %d: %w", i+1, err))
			}
		}
	}
	if len(problems) > 0 {
		return errors.Join(problems...)
	}
	v.Entries = trial.Entries
	return nil
}

// FilterTags returns the entries that have every tag in tags.
func (v *Vault) FilterTags(tags []string) []Entry {
	return v.filter(func(e Entry) bool {
		return hasAll(e.Tags, tags)
	})
}

// FilterCode returns the entries whose code contains text, ignoring case.
func (v *Vault) FilterCode(text string) []Entry {
	text = strings.ToLower(text)
	return v.filter(func(e Entry) bool {
		return strings.Contains(strings.ToLower(e.Code), text)
	})
}

// Find returns an exact match (any case) alone, else every entry whose code contains query.
func (v *Vault) Find(query string) []Entry {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil
	}
	for _, e := range v.Entries {
		if strings.EqualFold(e.Code, query) {
			return []Entry{e}
		}
	}
	return v.FilterCode(query)
}

// Remove deletes the entry with this exact code (any case), or returns ErrNotFound.
func (v *Vault) Remove(code string) error {
	i := slices.IndexFunc(v.Entries, func(e Entry) bool {
		return strings.EqualFold(e.Code, code)
	})
	if i < 0 {
		return fmt.Errorf("%w %q", ErrNotFound, code)
	}
	v.Entries = slices.Delete(v.Entries, i, i+1)
	return nil
}

// Update runs fn on a copy of the entry with this exact code (any case) and stores it with a new UpdatedAt.
// It returns ErrNotFound or ErrDuplicateCode, leaving the vault unchanged.
func (v *Vault) Update(code string, fn func(*Entry)) error {
	i := slices.IndexFunc(v.Entries, func(e Entry) bool {
		return strings.EqualFold(e.Code, code)
	})
	if i < 0 {
		return fmt.Errorf("%w %q", ErrNotFound, code)
	}

	e := v.Entries[i] // a copy, stored only if all checks pass
	fn(&e)
	for j, other := range v.Entries {
		if j != i && strings.EqualFold(other.Code, e.Code) {
			return fmt.Errorf("update %q: %w", e.Code, ErrDuplicateCode)
		}
	}
	e.UpdatedAt = time.Now().UTC()
	v.Entries[i] = e
	return nil
}

// FindOne returns the one entry Find gives for query, or ErrNotFound or an *AmbiguousError.
func (v *Vault) FindOne(query string) (Entry, error) {
	matches := v.Find(query)
	switch len(matches) {
	case 0:
		return Entry{}, fmt.Errorf("%w %q", ErrNotFound, query)
	case 1:
		return matches[0], nil
	}
	codes := make([]string, len(matches))
	for i, e := range matches {
		codes[i] = e.Code
	}
	return Entry{}, &AmbiguousError{Query: query, Codes: codes}
}

// filter returns the entries for which keep is true, or nil if there are none.
func (v *Vault) filter(keep func(Entry) bool) []Entry {
	var out []Entry
	for _, e := range v.Entries {
		if keep(e) {
			out = append(out, e)
		}
	}
	return out
}

// hasAll reports whether have contains every item in want.
func hasAll(have, want []string) bool {
	for _, w := range want {
		if !slices.Contains(have, w) {
			return false
		}
	}
	return true
}

// ParseTags splits text into unique lowercase tags of letters, digits, - and _, or returns an error naming a bad tag.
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
