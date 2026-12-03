package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/Dyastinn/pwvault/internal/vault"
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

// promptLine shows prompt on stderr and reads one visible line from r,
// without the trailing newline or surrounding spaces. Pass the same r to every
// prompt in one command: a bufio.Reader reads ahead, so a new one per prompt
// could swallow the next answer.
func promptLine(r *bufio.Reader, prompt string) (string, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", errors.New("prompt needs a terminal")
	}

	fmt.Fprint(os.Stderr, prompt)
	line, err := r.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("read answer: %w", err)
	}
	return strings.TrimSpace(line), nil
}

// promptCode asks for a code until a non-empty one is typed.
func promptCode(in *bufio.Reader) (string, error) {
	for {
		code, err := promptLine(in, "Code: ")
		if err != nil || code != "" {
			return code, err
		}
		fmt.Fprintln(os.Stderr, "code is required")
	}
}

// promptTags asks for tags until they parse.
func promptTags(in *bufio.Reader) ([]string, error) {
	for {
		text, err := promptLine(in, "Tags: ")
		if err != nil {
			return nil, err
		}
		tags, err := vault.ParseTags(text)
		if err == nil {
			return tags, nil
		}
		fmt.Fprintln(os.Stderr, err)
	}
}
