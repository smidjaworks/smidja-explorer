//go:build windows

package windows

import (
	"context"
	"errors"
	"fmt"

	"reflib/internal/contracts"
	"reflib/internal/platform/anyos"

	"golang.org/x/sys/windows"
)

// CheckName applies the rules of Windows (board 15).
func (native) CheckName(name string) contracts.NameCheck { return anyos.WindowsName(name) }

// Rename moves without MOVEFILE_REPLACE_EXISTING, so the system itself
// refuses a name that is taken: there is no gap between a check and the
// rename for another file to fall into. A change of case alone renames the
// same file, which Windows allows.
func (disk) Rename(_ context.Context, from, to string) error {
	src, err := winPath(from)
	if err != nil {
		return err
	}
	dst, err := winPath(to)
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
	case errors.Is(err, windows.ERROR_DISK_FULL), errors.Is(err, windows.ERROR_HANDLE_DISK_FULL):
		return fmt.Errorf("%w (%w)", contracts.ErrDiskFull, err)
	case errors.Is(err, windows.ERROR_FILENAME_EXCED_RANGE):
		return fmt.Errorf("%w (%w)", contracts.ErrTooLong, err)
	}
	return err
}
