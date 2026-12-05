//go:build windows

package platform

import (
	"os/exec"
	"testing"
)

// linkForTest makes a junction, as mklink /J does, which needs no privilege.
func linkForTest(t *testing.T, link, target string) {
	t.Helper()
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
		t.Skipf("mklink /J: %v %s", err, out)
	}
}
