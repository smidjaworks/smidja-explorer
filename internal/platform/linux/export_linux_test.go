package linux

import "reflib/internal/contracts"

// FilesWithHomeTrash is System's Files over base, its home trash at home,
// for the suite's run on a folder of the test's own.
func FilesWithHomeTrash(base contracts.Files, home string) contracts.Files {
	b := hostBin()
	b.home = func() (string, error) { return home, nil }
	return files{Files: base, bin: b}
}
