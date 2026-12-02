//go:build windows

package platform

import (
	"fmt"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The picture on the clipboard (ADR 0055): the "PNG" format a browser's
// "Copy image" puts there as it is, else the bitmap (CF_DIBV5, CF_DIB)
// written as PNG. Files copied in Explorer (CF_HDROP) are not a picture.

var (
	procOpenClipboard              = user32.NewProc("OpenClipboard")
	procCloseClipboard             = user32.NewProc("CloseClipboard")
	procGetClipboardData           = user32.NewProc("GetClipboardData")
	procIsClipboardFormatAvailable = user32.NewProc("IsClipboardFormatAvailable")
	procRegisterClipboardFormatW   = user32.NewProc("RegisterClipboardFormatW")
	procGlobalLock                 = kernel32.NewProc("GlobalLock")
	procGlobalUnlock               = kernel32.NewProc("GlobalUnlock")
	procGlobalSize                 = kernel32.NewProc("GlobalSize")
	procRtlMoveMemory              = kernel32.NewProc("RtlMoveMemory")
)

// The clipboard's standard formats of a bitmap.
const (
	cfDIB   = 8
	cfDIBV5 = 17
)

// clipboardTries is how often the clipboard is asked for while another
// program holds it open, a short wait apart.
const clipboardTries = 5

func (native) ClipboardImage() ([]byte, error) {
	// The clipboard is open to the thread that opened it: closing it from
	// another one fails and leaves it open to every program.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := openClipboard(); err != nil {
		return nil, err
	}
	defer call(procCloseClipboard)
	if png := pngFormat(); png != 0 && formatAvailable(png) {
		return clipboardBytes(png)
	}
	for _, f := range []uintptr{cfDIBV5, cfDIB} {
		if !formatAvailable(f) {
			continue
		}
		dib, err := clipboardBytes(f)
		if err != nil {
			return nil, err
		}
		return dibToPNG(dib)
	}
	return nil, nil
}

// openClipboard opens the clipboard, waiting a little while another
// program has it open.
func openClipboard() error {
	var err error
	for range clipboardTries {
		r, _, e := procOpenClipboard.Call(0)
		if r != 0 {
			return nil
		}
		err = e
		time.Sleep(20 * time.Millisecond)
	}
	return fmt.Errorf("open the clipboard: %w", err)
}

// pngFormat is the number of the registered "PNG" format; 0 when it could
// not be had.
func pngFormat() uintptr {
	name, err := windows.UTF16PtrFromString("PNG")
	if err != nil {
		return 0
	}
	r, _, _ := procRegisterClipboardFormatW.Call(uintptr(unsafe.Pointer(name)))
	return r
}

func formatAvailable(format uintptr) bool {
	r, _, _ := procIsClipboardFormatAvailable.Call(format)
	return r != 0
}

// clipboardBytes copies what the clipboard holds in a format.
func clipboardBytes(format uintptr) ([]byte, error) {
	h, _, err := procGetClipboardData.Call(format)
	if h == 0 {
		return nil, fmt.Errorf("read the clipboard: %w", err)
	}
	size, _, _ := procGlobalSize.Call(h)
	p, _, err := procGlobalLock.Call(h)
	if p == 0 {
		return nil, fmt.Errorf("read the clipboard: %w", err)
	}
	defer call(procGlobalUnlock, h)
	if size == 0 {
		return nil, nil
	}
	out := make([]byte, size)
	_, _, _ = procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&out[0])), p, size) // copied while locked
	return out, nil
}
