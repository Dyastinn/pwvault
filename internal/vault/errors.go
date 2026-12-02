package vault

import "errors"

// ErrNoVault means there is no vault file at the given path yet.
// The CLI uses it to tell "run pwvault init" apart from a broken file.
var ErrNoVault = errors.New("no vault found")
