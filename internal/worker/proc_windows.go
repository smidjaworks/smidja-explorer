package worker

import (
	"os/exec"
	"syscall"
)

// hideWindow stops Windows from opening a console for the worker, which is a
// console program started by a window program.
func hideWindow(cmd *exec.Cmd) {
	const createNoWindow = 0x08000000
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
