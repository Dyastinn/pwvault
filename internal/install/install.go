// Package install puts the pwvault program in a folder on the PATH, and takes it out again.
// Each system has its own file with Dir, AddToPath, RemoveFromPath and OnPath; it never prints, prompts or exits.
package install

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Copy copies the program at src into dir and returns its new path; an existing copy is renamed to .old first.
func Copy(src, dir string) (string, error) {
	target := filepath.Join(dir, programName)
	same, err := sameFile(src, target)
	if err != nil {
		return "", err
	}
	if same {
		return target, nil // already running the installed copy
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	tmp, err := writeTemp(src, dir)
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp) // gone after the rename below; removed if anything fails first

	// Windows cannot overwrite a running program (a background __clear may use it), but it can rename it.
	old := target + ".old"
	_ = os.Remove(old) // a leftover from the last update; still in use if this fails
	if err := os.Rename(target, old); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if err := os.Rename(tmp, target); err != nil {
		return "", err
	}
	_ = os.Remove(old) // fails while the old program still runs; the next install retries
	return target, nil
}

// Remove deletes the program from dir and returns the path of anything it had to leave behind.
// A running program cannot be deleted on Windows, so it is renamed to .old instead.
func Remove(dir string) (string, error) {
	target := filepath.Join(dir, programName)
	old := target + ".old"
	_ = os.Remove(old)
	leftover := ""
	if err := os.Remove(target); err != nil && !errors.Is(err, fs.ErrNotExist) {
		if renameErr := os.Rename(target, old); renameErr != nil {
			return "", err
		}
		leftover = old
	}
	if ownsDir {
		_ = os.Remove(dir) // only works once the folder is empty
	}
	return leftover, nil
}

// sameFile reports whether a and b are the same file; a missing b is not an error.
func sameFile(a, b string) (bool, error) {
	ai, err := os.Stat(a)
	if err != nil {
		return false, err
	}
	bi, err := os.Stat(b)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return os.SameFile(ai, bi), nil
}

// writeTemp copies src into a new temp file in dir, marked as a program, and returns its path.
func writeTemp(src, dir string) (string, error) {
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.CreateTemp(dir, ".pwvault-*.tmp")
	if err != nil {
		return "", err
	}
	_, copyErr := io.Copy(out, in)
	if err := errors.Join(copyErr, out.Chmod(0o755), out.Close()); err != nil {
		os.Remove(out.Name())
		return "", err
	}
	return out.Name(), nil
}

// sameDir reports whether two Windows PATH entries name the same folder: case and a trailing slash do not matter.
func sameDir(a, b string) bool {
	return strings.EqualFold(strings.TrimRight(a, `\/`), strings.TrimRight(b, `\/`))
}

// pathHas reports whether the ;-separated Windows PATH text list contains dir.
func pathHas(list, dir string) bool {
	return slices.ContainsFunc(strings.Split(list, ";"), func(e string) bool { return sameDir(e, dir) })
}

// addToPath returns list with dir added at the end, or list unchanged if dir is already in it.
func addToPath(list, dir string) string {
	switch {
	case pathHas(list, dir):
		return list
	case list == "" || strings.HasSuffix(list, ";"):
		return list + dir
	}
	return list + ";" + dir
}

// removeFromPath returns list without dir; other entries stay exactly as they were.
func removeFromPath(list, dir string) string {
	entries := slices.DeleteFunc(strings.Split(list, ";"), func(e string) bool { return sameDir(e, dir) })
	return strings.Join(entries, ";")
}
