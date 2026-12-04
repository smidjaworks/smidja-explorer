package platform

import (
	"errors"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// environmentKey holds the current user's own environment; its Path is the
// part of PATH that is the user's.
const environmentKey = "Environment"

const userPathValue = "Path"

var procSendMessageTimeoutW = user32.NewProc("SendMessageTimeoutW")

func (native) UserPath() (string, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, environmentKey, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer func() { _ = key.Close() }()
	value, _, err := key.GetStringValue(userPathValue)
	if errors.Is(err, registry.ErrNotExist) {
		return "", nil
	}
	return value, err
}

// SetUserPath writes the value as an expandable string, the kind Windows
// gives the user's Path, so a %VARIABLE% in it keeps working; then it
// tells the shell, which passes the new value to the programs it starts.
func (native) SetUserPath(value string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, environmentKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer func() { _ = key.Close() }()
	if strings.TrimSpace(value) == "" {
		err = key.DeleteValue(userPathValue)
		if errors.Is(err, registry.ErrNotExist) {
			err = nil
		}
	} else {
		err = key.SetExpandStringValue(userPathValue, value)
	}
	if err != nil {
		return err
	}
	environmentChanged()
	return nil
}

// environmentChanged tells every top-level window that the environment
// changed, waiting at most five seconds for one that does not answer.
func environmentChanged() {
	const (
		hwndBroadcast   = 0xffff
		wmSettingChange = 0x001a
		smtoAbortIfHung = 0x0002
		timeoutMs       = 5000
	)
	what, err := windows.UTF16PtrFromString(environmentKey)
	if err != nil {
		return
	}
	var result uintptr
	_, _, _ = procSendMessageTimeoutW.Call(hwndBroadcast, wmSettingChange, 0, uintptr(unsafe.Pointer(what)),
		smtoAbortIfHung, timeoutMs, uintptr(unsafe.Pointer(&result)))
}
