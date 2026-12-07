package platformtest

import (
	"path/filepath"
	"testing"

	"reflib/internal/platform/filestest"
)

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
