package linux_test

import (
	"path/filepath"
	"testing"

	"reflib/internal/platform"
	"reflib/internal/platform/filestest"
	"reflib/internal/platform/linux"
)

// Linux's Files passes the suite with its trash really used: a home trash
// of the test's own, on the same device as the test's folder.
func TestFilesPassTheSuiteWithTheTrash(t *testing.T) {
	filestest.Run(t, func(t *testing.T) filestest.Subject {
		home := filepath.Join(t.TempDir(), "Trash")
		return filestest.Subject{Files: linux.FilesWithHomeTrash(platform.NewFiles(), home), Dir: t.TempDir(), Bin: true}
	})
}
