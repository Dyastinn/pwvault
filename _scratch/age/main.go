// Throwaway program for step 2.1: try age on its own.
// Delete the _scratch folder after step 2.2.
package main

import (
	"bytes"
	"fmt"
	"io"
	"log"

	"filippo.io/age"
)

func main() {
	password := "correct horse battery staple" // fake, demo only

	locked, err := encrypt(password, "hello")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("encrypted: %d bytes, starts with %q\n", len(locked), locked[:30])

	text, err := decrypt(password, locked)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("decrypted:", text)
}

// encrypt locks text with a password.
func encrypt(password, text string) ([]byte, error) {
	recipient, err := age.NewScryptRecipient(password)
	if err != nil {
		return nil, err
	}

	var out bytes.Buffer
	w, err := age.Encrypt(&out, recipient)
	if err != nil {
		return nil, err
	}
	if _, err := io.WriteString(w, text); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil { // Close finishes the encryption
		return nil, err
	}
	return out.Bytes(), nil
}

// decrypt unlocks data with the same password.
func decrypt(password string, data []byte) (string, error) {
	identity, err := age.NewScryptIdentity(password)
	if err != nil {
		return "", err
	}

	r, err := age.Decrypt(bytes.NewReader(data), identity)
	if err != nil {
		return "", err
	}
	text, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	return string(text), nil
}
