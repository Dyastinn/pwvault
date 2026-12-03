package vault

import "errors"

// ErrNoVault means the vault file does not exist yet.
var ErrNoVault = errors.New("no vault found")

// ErrDuplicateCode means an entry with the same code (ignoring case) exists.
var ErrDuplicateCode = errors.New("duplicate code")

// ErrWrongPassword means the master password did not unlock the vault.
var ErrWrongPassword = errors.New("wrong password")
