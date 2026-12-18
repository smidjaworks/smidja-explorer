package shell

import (
	"os/exec"

	"reflib/internal/contracts"
)

// windowless is what the worker's host and the model servers are given for
// each command before it starts: the program runs in the background, with
// no window of its own, as the platform starts such a child
// (contracts.Processes' WindowlessChild).
func windowless(plat contracts.Processes) func(*exec.Cmd) {
	return func(cmd *exec.Cmd) { cmd.SysProcAttr = plat.WindowlessChild() }
}
