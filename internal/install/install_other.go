//go:build !linux && !windows

package install

import (
	"fmt"
	"runtime"
)

// programName is the installed program's file name.
const programName = "pwvault"

// ownsDir is false; nothing is installed on unsupported systems.
const ownsDir = false

// Dir returns an error: pwvault runs on Linux and Windows only.
func Dir() (string, error) {
	return "", fmt.Errorf("%s is not supported: pwvault runs on Linux and Windows", runtime.GOOS)
}

// AddToPath changes nothing on unsupported systems.
func AddToPath(dir string) (bool, error) { return false, nil }

// RemoveFromPath changes nothing on unsupported systems.
func RemoveFromPath(dir string) (bool, error) { return false, nil }

// OnPath is always false on unsupported systems.
func OnPath(dir string) bool { return false }
