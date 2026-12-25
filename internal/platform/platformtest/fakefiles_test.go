package platformtest

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/platform/filestest"
)

// Fake passes the suite on the disk, with a folder for its recycle bin and
// with the bin it keeps itself.
func TestFakePassesTheSuite(t *testing.T) {
	for name, bin := range map[string]func(t *testing.T) string{
		"a bin folder": func(t *testing.T) string { return t.TempDir() },
		"no folder":    func(*testing.T) string { return "" },
	} {
		t.Run(name, func(t *testing.T) {
			filestest.Run(t, func(t *testing.T) filestest.Subject {
				f := NewFake()
				f.BinDir = bin(t)
				return filestest.Subject{Files: f, Dir: t.TempDir(), Bin: true, Link: linkTo}
			})
		})
	}
}

// linkTo makes a symbolic link, which Windows may refuse an ordinary user;
// the suite tries a junction there on the real implementation.
func linkTo(t *testing.T, link, target string) {
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink: %v", err)
	}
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
