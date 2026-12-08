//go:build windows

package windows

import (
	"fmt"
	"runtime"
	"unsafe"

	"reflib/internal/contracts"

	"golang.org/x/sys/windows"
)

// Files on the clipboard (board 23): read and written as Explorer copies
// and cuts them, CF_HDROP and "Preferred DropEffect" (clipfiles.go).

var (
	procEmptyClipboard   = user32.NewProc("EmptyClipboard")
	procSetClipboardData = user32.NewProc("SetClipboardData")
	procGlobalAllocMem   = kernel32.NewProc("GlobalAlloc")
)

// gmemMoveable is the memory SetClipboardData takes.
const gmemMoveable = 0x2

func (native) ClipboardFiles() (contracts.ClipboardFiles, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !formatAvailable(cfHDrop) {
		return contracts.ClipboardFiles{}, nil
	}
	if err := openClipboard(); err != nil {
		return contracts.ClipboardFiles{}, err
	}
	defer call(procCloseClipboard)
	h, _, err := procGetClipboardData.Call(cfHDrop)
	if h == 0 {
		return contracts.ClipboardFiles{}, fmt.Errorf("read the clipboard: %w", err)
	}
	out := contracts.ClipboardFiles{Paths: dropList(h)}
	if effect := effectFormat(); effect != 0 && formatAvailable(effect) {
		block, err := clipboardBytes(effect)
		if err != nil {
			return contracts.ClipboardFiles{}, err
		}
		out.Cut = isMove(block)
	}
	return out, nil
}

func (native) SetClipboardFiles(files contracts.ClipboardFiles) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := openClipboard(); err != nil {
		return err
	}
	defer call(procCloseClipboard)
	if r, _, err := procEmptyClipboard.Call(); r == 0 {
		return fmt.Errorf("empty the clipboard: %w", err)
	}
	if len(files.Paths) == 0 {
		return nil
	}
	if err := setClipboard(cfHDrop, dropFiles(files.Paths)); err != nil {
		return err
	}
	effect := effectFormat()
	if effect == 0 {
		return fmt.Errorf("register the clipboard's drop effect")
	}
	return setClipboard(effect, dropEffect(files.Cut))
}

// effectFormat is the number of the registered "Preferred DropEffect"
// format; 0 when it could not be had.
func effectFormat() uintptr {
	name, err := windows.UTF16PtrFromString("Preferred DropEffect")
	if err != nil {
		return 0
	}
	r, _, _ := procRegisterClipboardFormatW.Call(uintptr(unsafe.Pointer(name)))
	return r
}

// setClipboard puts bytes on the open clipboard in a format; the system
// owns the memory once it took it.
func setClipboard(format uintptr, block []byte) error {
	mem, _, err := procGlobalAllocMem.Call(gmemMoveable, uintptr(len(block)))
	if mem == 0 {
		return fmt.Errorf("write the clipboard: %w", err)
	}
	p, _, err := procGlobalLock.Call(mem)
	if p == 0 {
		call(procGlobalFree, mem)
		return fmt.Errorf("write the clipboard: %w", err)
	}
	_, _, _ = procRtlMoveMemory.Call(p, uintptr(unsafe.Pointer(&block[0])), uintptr(len(block)))
	call(procGlobalUnlock, mem)
	if r, _, err := procSetClipboardData.Call(format, mem); r == 0 {
		call(procGlobalFree, mem)
		return fmt.Errorf("write the clipboard: %w", err)
	}
	return nil
}
