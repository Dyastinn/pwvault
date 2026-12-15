// Package clipboard copies text to and reads it from the system clipboard on Linux and Windows.
// Each system has its own file with New; it never prints, prompts or exits.
package clipboard

import (
	"context"
	"time"
)

// Clipboard puts text on the system clipboard and reads it back; WaitAndClear uses it and each system's New returns it.
type Clipboard interface {
	Copy(text string) error
	Read() (string, error)
}

// WaitAndClear waits until d has passed or ctx is cancelled, then calls ClearIfUnchanged and returns its result.
func WaitAndClear(ctx context.Context, c Clipboard, d time.Duration, password string) (bool, error) {
	select {
	case <-time.After(d):
	case <-ctx.Done():
	}
	return ClearIfUnchanged(c, password)
}

// ClearIfUnchanged empties the clipboard if it still holds password, or if it cannot be read, and reports whether it did.
func ClearIfUnchanged(c Clipboard, password string) (bool, error) {
	got, err := c.Read()
	if err == nil && got != password {
		return false, nil
	}
	if err := c.Copy(""); err != nil {
		return false, err
	}
	return true, nil
}
