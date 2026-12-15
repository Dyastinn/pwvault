// Package clipboard copies text to and reads it from the system clipboard on Linux and Windows.
// Each system has its own file with New; it never prints, prompts or exits.
package clipboard

import (
	"context"
	"time"
)

// Clipboard puts text on the system clipboard and reads it back.
type Clipboard interface {
	Copy(text string) error
	Read() (string, error)
}

// WaitAndClear waits until d has passed or ctx is cancelled, then empties the clipboard.
// It reports whether the clipboard still held password just before.
func WaitAndClear(ctx context.Context, c Clipboard, d time.Duration, password string) (bool, error) {
	select {
	case <-time.After(d):
	case <-ctx.Done():
	}
	got, readErr := c.Read()
	if err := c.Copy(""); err != nil {
		return false, err
	}
	if readErr != nil {
		return false, readErr
	}
	return got == password, nil
}
