package windows

import (
	"os"
	"path/filepath"
)

// vcRuntimeDLLs are the VC++ runtime DLLs onnxruntime.dll imports from the
// system; the app neither ships nor downloads them. GPUInfo lists those
// missing as the contract's RuntimeMissing.
var vcRuntimeDLLs = []string{"MSVCP140.dll", "MSVCP140_1.dll", "VCRUNTIME140.dll", "VCRUNTIME140_1.dll"}

// vcMissing lists the VC++ runtime DLLs that are not in dir, the system
// folder.
func vcMissing(dir string) []string {
	var missing []string
	for _, name := range vcRuntimeDLLs {
		if info, err := os.Stat(filepath.Join(dir, name)); err != nil || info.IsDir() {
			missing = append(missing, name)
		}
	}
	return missing
}
