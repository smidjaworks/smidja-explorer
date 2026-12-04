package uninstall

import (
	"path/filepath"

	"reflib/internal/models"
)

// ModelFiles is what the models folder holds of the app's: the files of
// every model, pack and llama-server version of the catalogue, by name
// (models.KnownFiles), and the write test's part; the folders they are in
// go when left empty. The folder's other contents stay, a file of the
// owner's in a folder of the app's among them: it may be a folder of the
// owner's chosen in Settings.
func ModelFiles(root string) Found {
	f := Found{Root: root}
	known, err := models.KnownFiles(root)
	if err != nil {
		return f
	}
	c := collector{&f}
	dirs := map[string]bool{}
	for _, p := range known {
		c.file(p)
		for d := filepath.Dir(p); len(d) > len(root) && !dirs[d]; d = filepath.Dir(d) {
			dirs[d] = true
		}
	}
	for d := range dirs {
		if exists(d) {
			f.Dirs = append(f.Dirs, d)
		}
	}
	return f
}
