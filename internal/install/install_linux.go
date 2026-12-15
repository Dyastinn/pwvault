package install

import (
	"os"
	"path/filepath"
	"slices"
)

// programName is the installed program's file name.
const programName = "pwvault"

// ownsDir is false because ~/.local/bin is shared with other programs, so uninstall leaves it.
const ownsDir = false

// Dir is the install folder, ~/.local/bin.
func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "bin"), nil
}

// AddToPath changes nothing on Linux: the PATH is set by the shell's startup files, which pwvault leaves alone.
func AddToPath(dir string) (bool, error) {
	return false, nil
}

// RemoveFromPath changes nothing on Linux, like AddToPath.
func RemoveFromPath(dir string) (bool, error) {
	return false, nil
}

// OnPath reports whether dir is on the PATH this program was started with.
func OnPath(dir string) bool {
	return slices.ContainsFunc(filepath.SplitList(os.Getenv("PATH")), func(e string) bool {
		return filepath.Clean(e) == filepath.Clean(dir)
	})
}
