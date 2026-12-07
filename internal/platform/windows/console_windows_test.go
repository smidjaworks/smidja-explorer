package windows

import "testing"

func TestAChildIsStartedWithoutAConsoleWindow(t *testing.T) {
	if a := (native{}).WindowlessChild(); a == nil || !a.HideWindow || a.CreationFlags&0x08000000 == 0 {
		t.Errorf("the command opens a console: %+v", a)
	}
}
