//go:build !windows

package platform

import (
	"os"
	"testing"
)

func linkForTest(t *testing.T, link, target string) {
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink: %v", err)
	}
}
