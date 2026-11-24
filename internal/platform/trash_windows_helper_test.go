//go:build windows

package platform

import (
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// binItems counts what the recycle bin of one drive holds.
func binItems(t *testing.T, root string) int64 {
	t.Helper()
	var info struct {
		size     uint32
		_        uint32
		bytes    int64
		numItems int64
	}
	info.size = uint32(unsafe.Sizeof(info))
	rootPtr, err := windows.UTF16PtrFromString(root)
	if err != nil {
		t.Fatal(err)
	}
	hr, _, _ := shell32.NewProc("SHQueryRecycleBinW").Call(uintptr(unsafe.Pointer(rootPtr)), uintptr(unsafe.Pointer(&info)))
	if int32(hr) < 0 {
		t.Fatalf("SHQueryRecycleBin(%s): 0x%08X", root, uint32(hr))
	}
	return info.numItems
}
