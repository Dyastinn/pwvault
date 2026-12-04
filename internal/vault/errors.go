package vault

// This file holds all of the vault package's sentinel errors.

import "errors"

// The vault file does not exist.
var ErrNoVault = errors.New("no vault found")

// An entry with this code already exists.
var ErrDuplicateCode = errors.New("duplicate code")

// The master password is wrong.
var ErrWrongPassword = errors.New("wrong password")
