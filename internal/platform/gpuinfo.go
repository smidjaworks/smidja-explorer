package platform

import (
	"os"
	"path/filepath"

	"reflib/internal/contracts"
)

// vcMissing lists the VC++ runtime DLLs that are not in dir, the system
// folder.
func vcMissing(dir string) []string {
	var missing []string
	for _, name := range contracts.VCRuntimeDLLs {
		if info, err := os.Stat(filepath.Join(dir, name)); err != nil || info.IsDir() {
			missing = append(missing, name)
		}
	}
	return missing
}
