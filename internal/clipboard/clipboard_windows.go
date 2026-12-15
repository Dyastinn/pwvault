package clipboard

import (
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// Clipboard format numbers and memory flags from the Windows API.
const (
	cfUnicodeText = 13     // CF_UNICODETEXT: text as UTF-16
	gmemMoveable  = 0x0002 // GMEM_MOVEABLE: memory the clipboard can take over
)

// winClipboard calls the clipboard functions in user32.dll and kernel32.dll directly, without PowerShell.
type winClipboard struct {
	openClipboard, closeClipboard, emptyClipboard   *syscall.LazyProc
	setClipboardData, getClipboardData, registerFmt *syscall.LazyProc
	globalAlloc, globalFree, globalLock             *syscall.LazyProc
	globalUnlock, globalSize, moveMemory            *syscall.LazyProc
}

// New returns the Windows clipboard, called directly without PowerShell.
func New() (Clipboard, error) {
	user32 := syscall.NewLazyDLL("user32.dll")
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	return winClipboard{
		openClipboard:    user32.NewProc("OpenClipboard"),
		closeClipboard:   user32.NewProc("CloseClipboard"),
		emptyClipboard:   user32.NewProc("EmptyClipboard"),
		setClipboardData: user32.NewProc("SetClipboardData"),
		getClipboardData: user32.NewProc("GetClipboardData"),
		registerFmt:      user32.NewProc("RegisterClipboardFormatW"),
		globalAlloc:      kernel32.NewProc("GlobalAlloc"),
		globalFree:       kernel32.NewProc("GlobalFree"),
		globalLock:       kernel32.NewProc("GlobalLock"),
		globalUnlock:     kernel32.NewProc("GlobalUnlock"),
		globalSize:       kernel32.NewProc("GlobalSize"),
		moveMemory:       kernel32.NewProc("RtlMoveMemory"),
	}, nil
}

// Copy empties the clipboard, then puts text on it with the three markers; empty text only empties it.
func (w winClipboard) Copy(text string) error {
	runtime.LockOSThread() // Windows ties the open clipboard to one thread
	defer runtime.UnlockOSThread()
	if err := w.open(); err != nil {
		return err
	}
	defer w.closeClipboard.Call()

	if r, _, err := w.emptyClipboard.Call(); r == 0 {
		return fmt.Errorf("empty clipboard: %w", err)
	}
	if text == "" {
		return nil
	}
	// These markers keep the text out of Win+V history, cloud sync and clipboard watchers.
	for _, name := range []string{"ExcludeClipboardContentFromMonitorProcessing", "CanIncludeInClipboardHistory", "CanUploadToCloudClipboard"} {
		if err := w.setMarker(name); err != nil {
			return err
		}
	}
	utf16, err := syscall.UTF16FromString(text) // ends with the 0 that Windows expects
	if err != nil {
		return fmt.Errorf("copy to clipboard: %w", err)
	}
	return w.setData(cfUnicodeText, unsafe.Pointer(&utf16[0]), uintptr(len(utf16)*2))
}

// Read returns the text on the clipboard, or "" if it holds no text.
func (w winClipboard) Read() (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := w.open(); err != nil {
		return "", err
	}
	defer w.closeClipboard.Call()

	h, _, _ := w.getClipboardData.Call(cfUnicodeText)
	if h == 0 {
		return "", nil
	}
	p, _, err := w.globalLock.Call(h)
	if p == 0 {
		return "", fmt.Errorf("read clipboard: %w", err)
	}
	defer w.globalUnlock.Call(h)

	size, _, _ := w.globalSize.Call(h)
	buf := make([]uint16, size/2)
	if len(buf) == 0 {
		return "", nil
	}
	w.moveMemory.Call(uintptr(unsafe.Pointer(&buf[0])), p, size)
	return syscall.UTF16ToString(buf), nil
}

// open opens the clipboard, retrying up to 10 times, 100 ms apart, if another program holds it.
func (w winClipboard) open() error {
	for try := 1; ; try++ {
		r, _, err := w.openClipboard.Call(0)
		if r != 0 {
			return nil
		}
		if try == 10 {
			return fmt.Errorf("open clipboard: %w", err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// setMarker puts the named format on the clipboard with the value 0.
func (w winClipboard) setMarker(name string) error {
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	format, _, err := w.registerFmt.Call(uintptr(unsafe.Pointer(namePtr)))
	if format == 0 {
		return fmt.Errorf("register clipboard format %s: %w", name, err)
	}
	zero := uint32(0)
	return w.setData(format, unsafe.Pointer(&zero), unsafe.Sizeof(zero))
}

// setData copies size bytes at src into new Windows memory and hands it to the clipboard as format.
func (w winClipboard) setData(format uintptr, src unsafe.Pointer, size uintptr) error {
	h, _, err := w.globalAlloc.Call(gmemMoveable, size)
	if h == 0 {
		return fmt.Errorf("allocate clipboard memory: %w", err)
	}
	p, _, err := w.globalLock.Call(h)
	if p == 0 {
		w.globalFree.Call(h)
		return fmt.Errorf("lock clipboard memory: %w", err)
	}
	w.moveMemory.Call(p, uintptr(src), size)
	w.globalUnlock.Call(h)

	if r, _, err := w.setClipboardData.Call(format, h); r == 0 {
		w.globalFree.Call(h) // the clipboard did not take it, so it is still ours to free
		return fmt.Errorf("set clipboard data: %w", err)
	}
	return nil // the clipboard owns h now
}
