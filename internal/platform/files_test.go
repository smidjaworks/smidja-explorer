package platform

import (
	"path/filepath"
	"testing"

	"reflib/internal/platform/filestest"
)

// The real implementation in a temporary folder, the recycle bin left alone
// (trash_windows_test.go tries it on its own files).
func TestFilesOnDiskPassTheSuite(t *testing.T) {
	filestest.Run(t, func(t *testing.T) filestest.Subject {
		return filestest.Subject{Files: NewFiles(), Dir: t.TempDir(), Link: linkForTest}
	})
}

func TestFakeFilesPassTheSuite(t *testing.T) {
	filestest.Run(t, func(t *testing.T) filestest.Subject {
		f := NewFakeFiles()
		root := filepath.Join(t.TempDir(), "fake") // only its name: nothing is written there
		f.AddRoot(root)
		return filestest.Subject{
			Files: f, Dir: root, Bin: true,
			Link: func(_ *testing.T, link, target string) { f.AddLink(link, target) },
		}
	})
}
