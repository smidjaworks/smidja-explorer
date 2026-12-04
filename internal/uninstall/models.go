package uninstall

import (
	"path/filepath"

	"reflib/internal/models"
)

// ModelFiles is what the models folder holds of the app's: every model,
// pack and llama-server version under the folders the app makes there
// (models.OwnFolders), and the write test's part. The folder's other
// contents stay; it may be a folder of the owner's chosen in Settings.
func ModelFiles(root string) Found {
	f := Found{Root: root}
	c := collector{&f}
	for _, sub := range models.OwnFolders {
		dir := filepath.Join(root, sub)
		if !exists(dir) {
			continue
		}
		c.tree(dir)
	}
	c.file(filepath.Join(root, models.WriteProbe))
	return f
}
