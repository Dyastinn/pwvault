//go:build !linux && !windows

package detach

import "syscall"

// sysProcAttr adds nothing; pwvault never gets here, because clipboard.New fails on unsupported systems.
func sysProcAttr() *syscall.SysProcAttr {
	return nil
}
