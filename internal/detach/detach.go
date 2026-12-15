// Package detach starts a program in the background, so it keeps running after pwvault exits.
// Each system has its own file with sysProcAttr; it never prints, prompts or exits.
package detach

import (
	"errors"
	"io"
	"os/exec"
)

// Start runs name with args in the background, writes input to its stdin, and returns without waiting.
func Start(input, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = sysProcAttr()
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	_, writeErr := io.WriteString(stdin, input)
	if err := errors.Join(writeErr, stdin.Close()); err != nil {
		_ = cmd.Process.Kill()
		return err
	}
	return cmd.Process.Release()
}
