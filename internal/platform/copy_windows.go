//go:build windows

package platform

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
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

// The routine's first four arguments are 64-bit LARGE_INTEGERs. A callback
// takes only arguments of a machine word, so each comes as one word on a
// 64-bit system and as two (low, then high) on a 32-bit one; the rest are a
// word each. progressRoutine64 and progressRoutine32 read the two layouts.

// progressRoutine64 is the routine for a 64-bit build: total, transferred,
// stream size, stream transferred, stream, reason, source, target, data.
func progressRoutine64(_, transferred, _, _, _, _, _, _, data uintptr) uintptr {
	return reportProgress(data, int64(transferred))
}

// progressRoutine32 is the routine for a 32-bit build, where each of the
// four sizes is two words.
func progressRoutine32(_, _, low, high, _, _, _, _, _, _, _, _, data uintptr) uintptr {
	return reportProgress(data, int64(uint64(high)<<32|uint64(low)))
}

// newProgressRoutine makes the callback for the size of a word.
func newProgressRoutine() uintptr {
	if unsafe.Sizeof(uintptr(0)) == 4 {
		return windows.NewCallback(progressRoutine32)
	}
	return windows.NewCallback(progressRoutine64)
}

// reportProgress tells the copy numbered data how far it got; false from
// its reporter stops it.
func reportProgress(data uintptr, transferred int64) uintptr {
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
	routineOnce.Do(func() { routine = newProgressRoutine() })
	if progress == nil {
		progress = func(int64) bool { return true }
	}
	n := nextReport.Add(1)
	reporters.Store(n, progress)
	defer reporters.Delete(n)
	return call(routine, n)
}

func (disk) CopyFile(_ context.Context, from, to string, progress func(done int64) bool) error {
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

func (disk) MoveFile(_ context.Context, from, to string, progress func(done int64) bool) error {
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
	return sourceTaken(from, to)
}

// sourceTaken checks a move after the system said it succeeded. To another
// drive it copies the file and then deletes the source, and when that
// delete fails (the file is read-only or held open) it still succeeds, with
// the file in both places. Then the move is reported as failed, and both
// stay: the copy is never removed to undo it.
func sourceTaken(from, to string) error {
	info, err := os.Lstat(from)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("move %s to %s: the source is not known to be gone: %w", from, to, err)
	}
	if there, err := os.Lstat(to); err == nil && os.SameFile(info, there) {
		return nil // a change of case, or the same file by another spelling
	}
	cause := contracts.ErrInUse
	if info.Mode().Perm()&0o200 == 0 {
		cause = contracts.ErrDenied // read-only
	}
	return fmt.Errorf("move %s to %s: copied, but the source stayed: %w", from, to, cause)
}

// RemoveEmptyDir uses RemoveDirectory, which the system refuses for a
// folder that holds anything.
func (disk) RemoveEmptyDir(_ context.Context, path string) error {
	p, err := winPath(path)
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
	if src, err = winPath(from); err != nil {
		return nil, nil, err
	}
	dst, err = winPath(to)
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
