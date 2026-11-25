package platform

import (
	"os/exec"
	"testing"
)

func TestAChildIsStartedWithoutAConsoleWindow(t *testing.T) {
	cmd := exec.Command("rlworker.exe")
	native{}.HideConsole(cmd)
	if a := cmd.SysProcAttr; a == nil || !a.HideWindow || a.CreationFlags&0x08000000 == 0 {
		t.Errorf("the command opens a console: %+v", a)
	}
}
