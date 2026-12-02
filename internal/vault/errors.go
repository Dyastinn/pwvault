package vault

import "errors"

// ErrNoVault means the vault file does not exist yet.
// The CLI uses it to tell "run pwvault init" apart from a broken file.
var ErrNoVault = errors.New("no vault found")

// ErrWrongPassword means the master password did not unlock the vault.
// The CLI uses it to tell "try again" apart from a damaged file.
var ErrWrongPassword = errors.New("wrong password")
