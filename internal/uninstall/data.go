package uninstall

import (
	"io/fs"
	"os"
	"path/filepath"

	"reflib/internal/contracts"
	"reflib/internal/datafiles"
	"reflib/internal/instance"
)

// The data folder's own files, by name, as internal/datafiles names them:
// the one list Settings › Storage reads too. internal/app's test
// TestUninstallKnowsTheDataFolder writes a file under every name the app
// uses and fails when one is not found here.

// ResultName is the installer's result in the data folder, written after
// an update the app started (ADR 0058) and read by the app's next start.
const ResultName = datafiles.InstallerResult

// DataFiles is what the data folder holds of the app's: the files at its
// top datafiles names, and in the app's folders the files it names there;
// a folder of the app's goes only when it is left empty. The default
// folder's bootstrap file, when the data folder is another one, is
// DefaultFiles.
func DataFiles(dir string) Found {
	f := Found{Root: dir}
	c := collector{&f}
	for _, e := range names(dir) {
		path := filepath.Join(dir, e.Name())
		switch {
		case e.IsDir() && containsFold(datafiles.Folders, e.Name()):
			c.named(path, e.Name())
		case !e.IsDir() && datafiles.Of(e.Name()) != datafiles.Foreign:
			c.file(path)
		}
	}
	return f
}

// DefaultFiles is the bootstrap file of the default data folder, which
// names the data folder in use when the owner chose another, and the
// language chosen before there was one.
func DefaultFiles(dir string) Found {
	f := Found{Root: dir}
	c := collector{&f}
	for _, name := range []string{instance.BootstrapName, datafiles.LanguageName} {
		c.file(filepath.Join(dir, name))
		c.file(filepath.Join(dir, name+".new"))
	}
	return f
}

// named adds the files below one of the app's folders that datafiles
// names there, and the folders they are in, which go when left empty. A
// link is neither followed nor taken.
func (c collector) named(dir, folder string) {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return
	}
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return filepath.SkipDir // a folder that cannot be read is left as it is
		}
		rel, _ := filepath.Rel(dir, path)
		switch {
		case d.Type()&fs.ModeSymlink != 0 || d.Type()&fs.ModeIrregular != 0:
			return skip(d)
		case d.IsDir():
			c.f.Dirs = append(c.f.Dirs, path)
		case datafiles.In(folder, rel) != datafiles.Foreign:
			c.file(path)
		}
		return nil
	})
}

func containsFold(list []string, name string) bool {
	for _, s := range list {
		if contracts.SameName(s, name) {
			return true
		}
	}
	return false
}
