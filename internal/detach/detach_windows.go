package detach

import "syscall"

// detachedProcess starts a process with no console window (DETACHED_PROCESS).
const detachedProcess = 0x00000008

// sysProcAttr starts the program with no console and in its own process group, so Ctrl+C or closing the window does not stop it.
func sysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{CreationFlags: detachedProcess | syscall.CREATE_NEW_PROCESS_GROUP}
}
