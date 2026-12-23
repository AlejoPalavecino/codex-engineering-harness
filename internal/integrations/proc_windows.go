//go:build windows

package integrations

import (
	"os/exec"
	"syscall"
)

// createNoWindow keeps console programs started from the GUI app from
// flashing a console window.
const createNoWindow = 0x08000000

func hideConsole(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
