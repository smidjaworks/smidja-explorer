//go:build windows

package windows

import (
	"context"

	"reflib/internal/contracts"
	"reflib/internal/platform/anyos"

	"golang.org/x/sys/windows"
)

// FindProgram finds the program as every system does, then tells the
// Store's stand-ins from programs installed.
func (native) FindProgram(name, at string) (contracts.FoundProgram, error) {
	found, err := anyos.FindProgram(name, at)
	if err == nil {
		found.StoreAlias = storeAlias(found.Path)
	}
	return found, err
}

// ProgramOutput runs the program without a console window.
func (n native) ProgramOutput(ctx context.Context, path string, args ...string) (string, error) {
	return anyos.ProgramOutput(ctx, n.WindowlessChild(), path, args...)
}

// storeAlias says whether the file at path is an App Execution Alias that
// only stands in for a program not installed. A file that is no alias, or
// whose reparse data cannot be read, is not one.
func storeAlias(path string) bool {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	h, err := windows.CreateFile(name, windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT|windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return false
	}
	defer func() { _ = windows.CloseHandle(h) }()
	buf := make([]byte, windows.MAXIMUM_REPARSE_DATA_BUFFER_SIZE)
	var n uint32
	if err := windows.DeviceIoControl(h, windows.FSCTL_GET_REPARSE_POINT, nil, 0, &buf[0], uint32(len(buf)), &n, nil); err != nil {
		return false
	}
	strs, ok := appExecLinkStrings(buf[:n])
	return ok && standsIn(strs)
}
