//go:build windows

package platform

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"

	"reflib/internal/contracts"

	"golang.org/x/sys/windows"
)

// Copying and moving with the system's own calls: they refuse a path that
// is taken, keep times and attributes, and on a stop remove the part they
// wrote themselves (ADR 0033: no code here deletes a file).

var (
	procCopyFileExW           = kernel32.NewProc("CopyFileExW")
	procMoveFileWithProgressW = kernel32.NewProc("MoveFileWithProgressW")
)

const (
	copyFileFailIfExists = 0x1 // COPY_FILE_FAIL_IF_EXISTS
	moveFileCopyAllowed  = 0x2 // MOVEFILE_COPY_ALLOWED
	moveFileWriteThrough = 0x8 // MOVEFILE_WRITE_THROUGH
	progressContinue     = 0   // PROGRESS_CONTINUE
	progressCancel       = 1   // PROGRESS_CANCEL
)

// The progress routine is one callback for every copy (the system allows
// only so many); the copy it reports on is found by the number it carries.
var (
	routineOnce sync.Once
	routine     uintptr
	reporters   sync.Map // uintptr to func(int64) bool
	nextReport  atomic.Uintptr
)

func progressRoutine(_, transferred, _, _ int64, _, _ uint32, _, _ windows.Handle, data uintptr) uintptr {
	fn, ok := reporters.Load(data)
	if !ok {
		return progressContinue
	}
	report, ok := fn.(func(int64) bool)
	if ok && !report(transferred) {
		return progressCancel
	}
	return progressContinue
}

// withReporter registers progress for one call and gives its number.
func withReporter(progress func(int64) bool, call func(cb, data uintptr) error) error {
	routineOnce.Do(func() { routine = windows.NewCallback(progressRoutine) })
	if progress == nil {
		progress = func(int64) bool { return true }
	}
	n := nextReport.Add(1)
	reporters.Store(n, progress)
	defer reporters.Delete(n)
	return call(routine, n)
}

func (native) CopyFile(from, to string, progress func(done int64) bool) error {
	src, dst, err := utf16Pair(from, to)
	if err != nil {
		return err
	}
	err = withReporter(progress, func(cb, data uintptr) error {
		r, _, e := procCopyFileExW.Call(uintptr(unsafe.Pointer(src)), uintptr(unsafe.Pointer(dst)),
			cb, data, 0, copyFileFailIfExists)
		return callError(r, e)
	})
	if err != nil {
		return fmt.Errorf("copy %s to %s: %w", from, to, copyError(err))
	}
	return nil
}

func (native) MoveFile(from, to string, progress func(done int64) bool) error {
	src, dst, err := utf16Pair(from, to)
	if err != nil {
		return err
	}
	err = withReporter(progress, func(cb, data uintptr) error {
		r, _, e := procMoveFileWithProgressW.Call(uintptr(unsafe.Pointer(src)), uintptr(unsafe.Pointer(dst)),
			cb, data, moveFileCopyAllowed|moveFileWriteThrough)
		return callError(r, e)
	})
	if err != nil {
		return fmt.Errorf("move %s to %s: %w", from, to, copyError(err))
	}
	return nil
}

// RemoveEmptyDir uses RemoveDirectory, which the system refuses for a
// folder that holds anything.
func (native) RemoveEmptyDir(path string) error {
	p, err := windows.UTF16PtrFromString(longPath(path))
	if err != nil {
		return err
	}
	err = windows.RemoveDirectory(p)
	if errors.Is(err, windows.ERROR_DIR_NOT_EMPTY) {
		return fmt.Errorf("remove %s: %w", path, contracts.ErrNotEmpty)
	}
	return err
}

func utf16Pair(from, to string) (src, dst *uint16, err error) {
	if src, err = windows.UTF16PtrFromString(longPath(from)); err != nil {
		return nil, nil, err
	}
	dst, err = windows.UTF16PtrFromString(longPath(to))
	return src, dst, err
}

// callError turns a BOOL result into an error.
func callError(r uintptr, e error) error {
	if r != 0 {
		return nil
	}
	if e == nil || errors.Is(e, windows.ERROR_SUCCESS) {
		return windows.ERROR_GEN_FAILURE
	}
	return e
}

// copyError names what the system answered a copy or a move.
func copyError(err error) error {
	switch {
	case errors.Is(err, windows.ERROR_REQUEST_ABORTED):
		return fmt.Errorf("%w (%w)", contracts.ErrCancelled, err)
	case errors.Is(err, windows.ERROR_NOT_SAME_DEVICE):
		return fmt.Errorf("%w (%w)", contracts.ErrOtherDrive, err)
	case errors.Is(err, windows.ERROR_DISK_FULL), errors.Is(err, windows.ERROR_HANDLE_DISK_FULL):
		return fmt.Errorf("%w (%w)", contracts.ErrDiskFull, err)
	case errors.Is(err, windows.ERROR_FILENAME_EXCED_RANGE), errors.Is(err, windows.ERROR_BUFFER_OVERFLOW):
		return fmt.Errorf("%w (%w)", contracts.ErrTooLong, err)
	}
	return renameError(err)
}
