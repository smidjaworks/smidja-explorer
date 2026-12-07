package base

import (
	"reflib/internal/smallfile"
)

// WriteReplace writes a file of the app's own in its data folder dataDir
// whole, through smallfile, the one writer of the data folder's small
// files (ADR 0050 §6); it refuses any path that is not inside dataDir.
func WriteReplace(dataDir, path string, data []byte) error {
	return smallfile.Write(dataDir, path, data)
}
