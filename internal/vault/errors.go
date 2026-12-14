package vault

// This file holds all of the vault package's errors.

import (
	"errors"
	"fmt"
	"strings"
)

// ErrNoVault means the vault file does not exist.
var ErrNoVault = errors.New("no vault found")

// ErrDuplicateCode means an entry with this code already exists.
var ErrDuplicateCode = errors.New("duplicate code")

// ErrWrongPassword means the master password is wrong.
var ErrWrongPassword = errors.New("wrong password")

// ErrNotFound means no entry matches the code.
var ErrNotFound = errors.New("no entry matches")

// AmbiguousError means a code matched several entries, so none was picked.
type AmbiguousError struct {
	Query string
	Codes []string
}

// Error lists the matching codes so the user can type one in full.
func (e *AmbiguousError) Error() string {
	return fmt.Sprintf("several entries match %q: %s (type the full code)", e.Query, strings.Join(e.Codes, ", "))
}
