package main

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/term"
)

// promptPassword shows prompt on stderr and reads one line from the keyboard
// without echoing it. It refuses to run if stdin is not a terminal, so a
// password can never be piped in or end up in a script.
func promptPassword(prompt string) (string, error) {
	fd := int(os.Stdin.Fd()) // a file descriptor: the number the OS gives an open file
	if !term.IsTerminal(fd) {
		return "", errors.New("password prompt needs a terminal")
	}

	fmt.Fprint(os.Stderr, prompt)
	pw, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr) // the hidden Enter key printed no newline
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}
	return string(pw), nil
}
