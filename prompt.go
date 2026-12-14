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

// promptPassword reads one hidden line, and refuses if stdin is not a terminal so a password cannot be piped in.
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

// promptLine reads one visible, trimmed line from r.
// Use one r per command: a bufio.Reader reads ahead, so a new one could swallow the next answer.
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

// promptYesNo returns true only for "y" or "yes" in any case.
func promptYesNo(r *bufio.Reader, prompt string) (bool, error) {
	answer, err := promptLine(r, prompt)
	if err != nil {
		return false, err
	}
	answer = strings.ToLower(answer)
	return answer == "y" || answer == "yes", nil
}

// promptNewPassword asks twice for a new master password and returns it if both match.
func promptNewPassword() (string, error) {
	password, err := promptPassword("New master password: ")
	if err != nil {
		return "", err
	}
	if password == "" {
		return "", errors.New("password cannot be empty")
	}
	again, err := promptPassword("Confirm master password: ")
	if err != nil {
		return "", err
	}
	if password != again {
		return "", errors.New("passwords do not match")
	}
	return password, nil
}

// promptEntryPassword asks twice for an entry's new password, so a typo cannot replace a working one.
// Enter alone returns "" without asking again.
func promptEntryPassword(prompt string) (string, error) {
	password, err := promptPassword(prompt)
	if err != nil || password == "" {
		return "", err
	}
	again, err := promptPassword("Repeat password: ")
	if err != nil {
		return "", err
	}
	if password != again {
		return "", errors.New("passwords do not match")
	}
	return password, nil
}

// promptEdit asks for each field of e, showing its current value; Enter keeps it.
func promptEdit(in *bufio.Reader, e vault.Entry) (vault.Entry, error) {
	var err error
	if e.Code, err = promptKeep(in, "Code", e.Code); err != nil {
		return e, err
	}
	if e.Username, err = promptKeep(in, "Username", e.Username); err != nil {
		return e, err
	}
	password, err := promptEntryPassword("Password (Enter keeps it): ")
	if err != nil {
		return e, err
	}
	if password != "" {
		e.Password = password
	}
	if e.Notes, err = promptKeep(in, "Notes", e.Notes); err != nil {
		return e, err
	}
	for {
		text, err := promptKeep(in, "Tags", strings.Join(e.Tags, " "))
		if err != nil {
			return e, err
		}
		tags, err := vault.ParseTags(text)
		if err == nil {
			e.Tags = tags
			return e, nil
		}
		fmt.Fprintln(os.Stderr, err)
	}
}

// promptKeep shows current in brackets and returns the answer, or current if the answer is empty.
func promptKeep(in *bufio.Reader, label, current string) (string, error) {
	answer, err := promptLine(in, fmt.Sprintf("%s [%s]: ", label, current))
	if err != nil || answer == "" {
		return current, err
	}
	return answer, nil
}

// promptEntry asks for every field of a new entry.
func promptEntry(in *bufio.Reader) (vault.Entry, error) {
	var e vault.Entry
	var err error
	if e.Code, err = promptCode(in); err != nil {
		return e, err
	}
	if e.Username, err = promptLine(in, "Username: "); err != nil {
		return e, err
	}
	if e.Password, err = promptPassword("Password: "); err != nil {
		return e, err
	}
	if e.Password == "" {
		return e, errors.New("password cannot be empty")
	}
	if e.Notes, err = promptLine(in, "Notes: "); err != nil {
		return e, err
	}
	if e.Tags, err = promptTags(in); err != nil {
		return e, err
	}
	return e, nil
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
