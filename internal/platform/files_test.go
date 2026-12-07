package platform

import (
	"testing"

	"reflib/internal/platform/filestest"
)

// The real implementation in a temporary folder, the recycle bin left alone
// (the Windows package's trash_windows_test.go tries it on its own files).
func TestFilesOnDiskPassTheSuite(t *testing.T) {
	filestest.Run(t, func(t *testing.T) filestest.Subject {
		return filestest.Subject{Files: NewFiles(), Dir: t.TempDir(), Link: linkForTest}
	})
}
