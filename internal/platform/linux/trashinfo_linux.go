package linux

import (
	"os"
)

// writeInfo makes the .trashinfo at path, only if the name is free
// (O_EXCL): the name is then this call's, in the info folder and in files.
// What was written is dropped when the writing fails.
func writeInfo(path string, info trashInfo) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(info.text())
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		dropInfo(path)
	}
	return err
}

// dropInfo removes a .trashinfo: one this package wrote for a move that
// did not happen, or the entry of a file restored. It is the package's only
// removal, and never of a file of the owner's (ADR 0033).
func dropInfo(path string) { _ = os.Remove(path) }
