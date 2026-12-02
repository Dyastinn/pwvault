package vault

import "errors"

// ErrNoVault means the vault file does not exist yet.
// The CLI uses it to tell "run pwvault init" apart from a broken file.
var ErrNoVault = errors.New("no vault found")
