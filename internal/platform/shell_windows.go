//go:build windows

package platform

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"

	"reflib/internal/contracts"

	"golang.org/x/sys/windows"
)

// Handing a file to the shell. The shell reads paths without the \\?\
// prefix, and Explorer's command line and ShellExecute stop at MAX_PATH. An
// item list from SHParseDisplayName does not, so a long path is revealed
// through one. Opening one cannot be done: ShellExecute and ShellExecuteEx
// refuse it in every form (as it is, as its 8.3 name, as an item list).

// Reveal opens Explorer on the folder of a file, with the file
// selected.
func (disk) Reveal(_ context.Context, path string) error {
	path = filepath.Clean(plainPath(path))
	if pastMaxPath(path) {
		return selectInFolder(path)
	}
	// The path is quoted by hand: Go quotes an argument only when it holds a
	// space, and Explorer splits an unquoted one at a comma. Explorer returns
	// a non-zero exit code even when it worked, so only a failure to start it
	// counts.
	cmd := exec.Command("explorer.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + path + `"`}
	return cmd.Start()
}

// OpenWithSystem hands the file to the shell with its default verb. The file is looked
// for first, so a path that is gone is an error here and never a dialog of
// the shell's. A path past MAX_PATH is ErrTooLong, before the shell is asked.
func (disk) OpenWithSystem(_ context.Context, path string) error {
	path = filepath.Clean(plainPath(path))
	if _, err := os.Stat(path); err != nil {
		return err
	}
	if pastMaxPath(path) {
		return fmt.Errorf("open %s: %w", path, contracts.ErrTooLong)
	}
	file, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	dir, err := windows.UTF16PtrFromString(filepath.Dir(path))
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, nil, file, nil, dir, windows.SW_SHOWNORMAL)
}

// OpenURL hands a web address to the shell, which opens it in the default
// browser. It is checked first: the shell would run a path or any scheme.
func (native) OpenURL(address string) error {
	if !contracts.WebAddress(address) {
		return contracts.ErrNotWebAddress
	}
	target, err := windows.UTF16PtrFromString(address)
	if err != nil {
		return err
	}
	verb, err := windows.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, verb, target, nil, nil, windows.SW_SHOWNORMAL)
}

var (
	procSHParseDisplayName         = shell32.NewProc("SHParseDisplayName")
	procSHOpenFolderAndSelectItems = shell32.NewProc("SHOpenFolderAndSelectItems")
)

// withItemID runs fn with the shell's item list for a path. It needs COM:
// call it on onShellThread.
func withItemID(path string, fn func(id unsafe.Pointer) error) error {
	name, err := windows.UTF16PtrFromString(plainPath(path))
	if err != nil {
		return err
	}
	var id unsafe.Pointer
	hr, _, _ := procSHParseDisplayName.Call(uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&id)), 0, 0)
	if err := hresult("find", path, hr); err != nil {
		return err
	}
	defer windows.CoTaskMemFree(id)
	return fn(id)
}

// selectInFolder opens the folder that holds a path in Explorer, with the
// item selected.
func selectInFolder(path string) error {
	return onShellThread(func() error {
		return withItemID(path, func(id unsafe.Pointer) error {
			hr, _, _ := procSHOpenFolderAndSelectItems.Call(uintptr(id), 0, 0, 0)
			return hresult("reveal", path, hr)
		})
	})
}

// hresult turns a failed HRESULT of the shell into an error.
func hresult(op, path string, hr uintptr) error {
	if int32(hr) >= 0 {
		return nil
	}
	return &os.PathError{Op: op, Path: path, Err: fmt.Errorf("0x%08X", uint32(hr))}
}
