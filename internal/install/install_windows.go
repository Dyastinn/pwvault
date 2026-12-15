package install

import (
	"errors"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// programName is the installed program's file name.
const programName = "pwvault.exe"

// ownsDir is true because the install folder holds only pwvault, so uninstall may delete it.
const ownsDir = true

// Window messages for telling running programs that the environment changed.
const (
	hwndBroadcast    = 0xffff // HWND_BROADCAST: every top-level window
	wmSettingChange  = 0x001A // WM_SETTINGCHANGE
	smtoAbortIfHung  = 0x0002 // SMTO_ABORTIFHUNG: skip windows that do not answer
	broadcastTimeout = 5000   // milliseconds per window
)

// Dir is the install folder, %LOCALAPPDATA%\Programs\pwvault, where per-user programs go.
func Dir() (string, error) {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return "", errors.New("LOCALAPPDATA is not set")
	}
	return filepath.Join(local, "Programs", "pwvault"), nil
}

// AddToPath adds dir to the user PATH in the registry and reports whether it changed anything.
func AddToPath(dir string) (bool, error) {
	return editUserPath(func(list string) string { return addToPath(list, dir) })
}

// RemoveFromPath takes dir out of the user PATH in the registry and reports whether it changed anything.
func RemoveFromPath(dir string) (bool, error) {
	return editUserPath(func(list string) string { return removeFromPath(list, dir) })
}

// OnPath reports whether dir is on this window's PATH or on the saved user PATH that new windows get.
func OnPath(dir string) bool {
	if pathHas(os.Getenv("PATH"), dir) {
		return true
	}
	key, err := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	list, _, err := key.GetStringValue("Path")
	return err == nil && pathHas(list, dir)
}

// editUserPath rewrites HKEY_CURRENT_USER\Environment\Path with edit, keeping its type, then tells Windows about it.
func editUserPath(edit func(string) string) (bool, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return false, err
	}
	defer key.Close()

	list, kind, err := key.GetStringValue("Path")
	if errors.Is(err, registry.ErrNotExist) {
		list, kind, err = "", registry.EXPAND_SZ, nil
	}
	if err != nil {
		return false, err
	}
	updated := edit(list)
	if updated == list {
		return false, nil
	}
	if kind == registry.EXPAND_SZ {
		err = key.SetExpandStringValue("Path", updated)
	} else {
		err = key.SetStringValue("Path", updated)
	}
	if err != nil {
		return false, err
	}

	// Tell Explorer and other programs to reload the environment, so new terminals see the new PATH.
	name, _ := windows.UTF16PtrFromString("Environment") // fails only on text with a NUL byte
	windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageTimeoutW").Call(
		hwndBroadcast, wmSettingChange, 0, uintptr(unsafe.Pointer(name)), smtoAbortIfHung, broadcastTimeout, 0)
	return true, nil
}
