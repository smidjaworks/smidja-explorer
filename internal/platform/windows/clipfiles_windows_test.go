package windows

import (
	"slices"
	"testing"
	"unsafe"
)

// The block the clipboard is given is read back by the system's own
// DragQueryFile, as Explorer reads it, without touching the clipboard.
func TestDropFilesReadsBackThroughTheSystem(t *testing.T) {
	paths := []string{`C:\pics\a.png`, `D:\Obrázky\b c.jpg`}
	block := dropFiles(paths)
	mem, _, _ := procGlobalAlloc.Call(0x42, uintptr(len(block))) // GMEM_MOVEABLE | GMEM_ZEROINIT
	if mem == 0 {
		t.Fatal("GlobalAlloc failed")
	}
	defer call(procGlobalFree, mem)
	ptr, _, _ := procGlobalLock.Call(mem)
	_, _, _ = procRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&block[0])), uintptr(len(block)))
	call(procGlobalUnlock, mem)
	if got := dropList(mem); !slices.Equal(got, paths) {
		t.Fatalf("read back %q, want %q", got, paths)
	}
}
