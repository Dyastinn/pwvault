//go:build !linux && !windows

package clipboard

import (
	"fmt"
	"runtime"
)

// New reports that this system, such as macOS, is not supported: it would need pbcopy and pbpaste.
func New() (Clipboard, error) {
	return nil, fmt.Errorf("%s is not supported: pwvault runs on Linux and Windows", runtime.GOOS)
}
