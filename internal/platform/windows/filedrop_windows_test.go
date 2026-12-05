package windows

import (
	"runtime"
	"slices"
	"syscall"
	"testing"
	"unsafe"

	"reflib/internal/contracts"

	"golang.org/x/sys/windows"
)

// The window's drop target, called as the system calls it: through its
// method table, with a data object that carries paths as Explorer's does.

var (
	procCreateWindow  = user32.NewProc("CreateWindowExW")
	procDestroyWindow = user32.NewProc("DestroyWindow")
	procGlobalAlloc   = kernel32.NewProc("GlobalAlloc")
	procGetProp       = user32.NewProc("GetPropW")
)

// fakeData is an IDataObject whose GetData answers with an HDROP of paths,
// or refuses when paths is nil.
type fakeData struct {
	vtbl  *[12]uintptr
	paths []string
}

func newFakeData(paths []string) *fakeData {
	table := &[12]uintptr{}
	table[vtGetData] = windows.NewCallback(func(this *fakeData, _ *formatEtc, out *stgMedium) uintptr {
		if this.paths == nil {
			return 0x80040064 // DV_E_FORMATETC
		}
		*out = stgMedium{Tymed: tymedHGlobal, Data: hdrop(this.paths)}
		return sOK
	})
	return &fakeData{vtbl: table, paths: paths}
}

// hdrop is a DROPFILES block in memory of the system's, as ReleaseStgMedium frees.
func hdrop(paths []string) uintptr {
	var names []uint16
	for _, p := range paths {
		names = append(names, windows.StringToUTF16(p)...)
	}
	names = append(names, 0)
	const header = 20
	block := make([]byte, header+2*len(names))
	block[0] = header // pFiles: where the names start
	block[16] = 1     // fWide: they are UTF-16
	copy(block[header:], unsafe.Slice((*byte)(unsafe.Pointer(&names[0])), 2*len(names)))
	mem, _, _ := procGlobalAlloc.Call(0x42, uintptr(len(block))) // GMEM_MOVEABLE | GMEM_ZEROINIT
	ptr, _, _ := procGlobalLock.Call(mem)
	_, _, _ = procRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&block[0])), uintptr(len(block)))
	_, _, _ = procGlobalUnlock.Call(mem)
	return mem
}

// testWindow is a hidden window at 100,200 on the screen, without a frame.
func testWindow(t *testing.T) uintptr {
	t.Helper()
	class, _ := windows.UTF16PtrFromString("STATIC")
	const wsPopup = 0x80000000
	hwnd, _, err := procCreateWindow.Call(0, uintptr(unsafe.Pointer(class)), 0, wsPopup, 100, 200, 300, 300, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatalf("CreateWindowEx: %v", err)
	}
	t.Cleanup(func() { _, _, _ = procDestroyWindow.Call(hwnd) })
	return hwnd
}

// invoke calls method n of the target's table as the system would.
func invoke(target *dropTarget, n int, args ...uintptr) {
	table := (*[7]uintptr)(unsafe.Pointer(target.vtbl))
	_, _, _ = syscall.SyscallN(table[n], append([]uintptr{uintptr(unsafe.Pointer(target))}, args...)...)
}

// screenPoint is a POINTL as a 64-bit system passes it by value: in one
// word, x in the low half. The drop target is built only there (the
// tests skip elsewhere), so the word is shifted as a uint64.
func screenPoint(x, y int32) uintptr { return uintptr(uint64(uint32(x)) | uint64(uint32(y))<<32) }

// recorder keeps what the target told.
type recorder struct {
	entered, dropped []string
	at               []contracts.DragPoint
	left             int
	taken            bool
}

func (r *recorder) drag() contracts.FileDrag {
	return contracts.FileDrag{
		Enter: func(paths []string, at contracts.DragPoint) { r.entered = paths; r.at = append(r.at, at) },
		Over:  func(at contracts.DragPoint) { r.at = append(r.at, at) },
		Leave: func() { r.left++ },
		Drop:  func(paths []string, at contracts.DragPoint) { r.dropped = paths; r.at = append(r.at, at) },
		Taken: func() bool { return r.taken },
	}
}

func registered(t *testing.T, r *recorder) *dropTarget {
	t.Helper()
	if unsafe.Sizeof(uintptr(0)) < 8 {
		t.Skip("file drops are taken only by a 64-bit build")
	}
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	hwnd := testWindow(t)
	stop, err := desktop{}.TakeFileDrops(hwnd, r.drag())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	// The system finds a window's drop target by this property; the app's
	// window had none before (ADR 0022).
	name, _ := windows.UTF16PtrFromString("OleDropTargetInterface")
	if p, _, _ := procGetProp.Call(hwnd, uintptr(unsafe.Pointer(name))); p == 0 {
		t.Fatal("the window has no drop target the system can find")
	}
	return targets[hwnd]
}

const (
	vtEnter = 3
	vtOver  = 4
	vtLeave = 5
	vtDrop  = 6
)

func TestFilesDraggedOverTheWindowAreToldWithTheirPathsAndPlace(t *testing.T) {
	r := &recorder{taken: true}
	target := registered(t, r)
	paths := []string{`C:\pics\a.png`, `C:\pics\b.jpg`}
	data := newFakeData(paths)
	effect := uint32(dropCopy | dropMove)
	invoke(target, vtEnter, uintptr(unsafe.Pointer(data)), 0, screenPoint(150, 260), uintptr(unsafe.Pointer(&effect)))
	if !slices.Equal(r.entered, paths) || effect != dropCopy {
		t.Fatalf("entered %v, effect %d", r.entered, effect)
	}
	effect = dropCopy | dropMove
	invoke(target, vtOver, mkShift, screenPoint(160, 270), uintptr(unsafe.Pointer(&effect)))
	if effect != dropMove {
		t.Fatalf("with Shift the effect is %d, want a move", effect)
	}
	invoke(target, vtDrop, uintptr(unsafe.Pointer(data)), 0, screenPoint(170, 280), uintptr(unsafe.Pointer(&effect)))
	if !slices.Equal(r.dropped, paths) {
		t.Fatalf("dropped %v", r.dropped)
	}
	want := []contracts.DragPoint{{X: 50, Y: 60}, {X: 60, Y: 70, Shift: true}, {X: 70, Y: 80}}
	if !slices.Equal(r.at, want) {
		t.Fatalf("places %v, want %v in the window", r.at, want)
	}
}

func TestWhereThePageTakesNothingTheDropIsRefused(t *testing.T) {
	r := &recorder{taken: false}
	target := registered(t, r)
	data := newFakeData([]string{`C:\pics\a.png`})
	effect := uint32(dropCopy)
	invoke(target, vtEnter, uintptr(unsafe.Pointer(data)), 0, screenPoint(150, 260), uintptr(unsafe.Pointer(&effect)))
	if effect != dropNone {
		t.Fatalf("effect %d where nothing takes the files", effect)
	}
	invoke(target, vtLeave)
	if r.left != 1 {
		t.Fatalf("left %d times", r.left)
	}
}

func TestADragOfAnythingButFilesIsNotTold(t *testing.T) {
	r := &recorder{taken: true}
	target := registered(t, r)
	data := newFakeData(nil)
	effect := uint32(dropCopy)
	invoke(target, vtEnter, uintptr(unsafe.Pointer(data)), 0, screenPoint(150, 260), uintptr(unsafe.Pointer(&effect)))
	invoke(target, vtLeave)
	if r.entered != nil || r.left != 0 || effect != dropNone {
		t.Fatalf("told of a drag without files: entered %v, left %d, effect %d", r.entered, r.left, effect)
	}
}
