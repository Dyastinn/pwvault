package detach

import "syscall"

// sysProcAttr starts the program in its own session, so Ctrl+C or closing the terminal does not stop it.
func sysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setsid: true}
}
