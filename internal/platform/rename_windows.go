//go:build windows

package platform

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"reflib/internal/contracts"

	"golang.org/x/sys/windows"
)

// CheckName applies the rules of Windows (board 15).
func (native) CheckName(name string) contracts.NameCheck { return windowsName(name) }

// Rename moves without MOVEFILE_REPLACE_EXISTING, so the system itself
// refuses a name that is taken: there is no gap between a check and the
// rename for another file to fall into. A change of case alone renames the
// same file, which Windows allows.
func (native) Rename(from, to string) error {
	src, err := windows.UTF16PtrFromString(longPath(from))
	if err != nil {
		return err
	}
	dst, err := windows.UTF16PtrFromString(longPath(to))
	if err != nil {
		return err
	}
	if err := windows.MoveFileEx(src, dst, 0); err != nil {
		return fmt.Errorf("rename %s to %s: %w", from, to, renameError(err))
	}
	return nil
}

// renameError names what the system answered.
func renameError(err error) error {
	switch {
	case errors.Is(err, windows.ERROR_ALREADY_EXISTS), errors.Is(err, windows.ERROR_FILE_EXISTS):
		return fmt.Errorf("%w (%w)", contracts.ErrNameTaken, err)
	case errors.Is(err, windows.ERROR_SHARING_VIOLATION), errors.Is(err, windows.ERROR_LOCK_VIOLATION):
		return fmt.Errorf("%w (%w)", contracts.ErrInUse, err)
	case errors.Is(err, windows.ERROR_ACCESS_DENIED), errors.Is(err, windows.ERROR_WRITE_PROTECT):
		return fmt.Errorf("%w (%w)", contracts.ErrDenied, err)
	case errors.Is(err, windows.ERROR_NOT_SAME_DEVICE):
		return fmt.Errorf("%w (%w)", contracts.ErrOtherDrive, err)
	}
	return err
}

// longPath gives a path past the old limit of 260 characters the prefix
// that lifts it, as the os package does for its own calls.
func longPath(p string) string {
	if len(p) < 248 || strings.HasPrefix(p, `\\?\`) || !filepath.IsAbs(p) {
		return p
	}
	p = filepath.Clean(p)
	if strings.HasPrefix(p, `\\`) {
		return `\\?\UNC\` + p[2:]
	}
	return `\\?\` + p
}
