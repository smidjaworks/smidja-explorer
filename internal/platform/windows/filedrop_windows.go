package windows

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"reflib/internal/contracts"

	"golang.org/x/sys/windows"
)

// The window's drop target for files from Explorer. The window's web view
// is hosted by composition (ADR 0022), and a web view hosted so takes no
// drop of its own: the system asks the window, which must have registered
// a drop target, and Wails registers none. Without one Explorer shows "no
// drop" over the whole window. This one reads the paths Explorer carries
// and tells the shell where the pointer is; the page is told in turn.

var (
	procOleInit = ole32.NewProc("OleInitialize")
	procRegDrop = ole32.NewProc("RegisterDragDrop")
	procRevoke  = ole32.NewProc("RevokeDragDrop")
	procRelMed  = ole32.NewProc("ReleaseStgMedium")
	procQueryFn = shell32.NewProc("DragQueryFileW")
	procToCli   = user32.NewProc("ScreenToClient")
)

// What OLE passes and answers.
const (
	cfHDrop         = 15 // CF_HDROP: the paths of files, as Explorer drags them
	tymedHGlobal    = 1
	dvAspectContent = 1
	mkShift         = 0x4
	mkControl       = 0x8
	dropNone        = 0
	dropCopy        = 1
	dropMove        = 2
	sOK             = 0
	eNoInterface    = 0x80004002
	vtGetData       = 3 // IDataObject::GetData
)

var (
	iidUnknown    = windows.GUID{Data1: 0x00000000, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidDropTarget = windows.GUID{Data1: 0x00000122, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
)

type point struct{ X, Y int32 }

type formatEtc struct {
	Format uint16
	Device uintptr
	Aspect uint32
	Index  int32
	Tymed  uint32
}

type stgMedium struct {
	Tymed   uint32
	Data    uintptr
	Release uintptr
}

// dropTargetVtbl is IDropTarget's method table.
type dropTargetVtbl struct {
	QueryInterface, AddRef, Release, DragEnter, DragOver, DragLeave, Drop uintptr
}

// dropTarget is the COM object the system calls. Its first field is the
// method table, as COM wants; the system holds a pointer to it, so every
// one made is kept in targets for as long as the program runs.
type dropTarget struct {
	vtbl   *dropTargetVtbl
	refs   atomic.Int32
	window uintptr
	drag   contracts.FileDrag
	paths  []string // what the drag carries, read on entering; nil for anything but files
	web    bool     // the drag carries a picture from a web browser, without a path
}

var (
	vtblOnce sync.Once
	vtbl     *dropTargetVtbl
	targetMu sync.Mutex
	targets  = map[uintptr]*dropTarget{}
)

func dropVtbl() *dropTargetVtbl {
	vtblOnce.Do(func() {
		vtbl = &dropTargetVtbl{
			QueryInterface: windows.NewCallback(dtQueryInterface),
			AddRef:         windows.NewCallback(dtAddRef),
			Release:        windows.NewCallback(dtRelease),
			DragEnter:      windows.NewCallback(dtDragEnter),
			DragOver:       windows.NewCallback(dtDragOver),
			DragLeave:      windows.NewCallback(dtDragLeave),
			Drop:           windows.NewCallback(dtDrop),
		}
	})
	return vtbl
}

// TakeFileDrops registers the window as a target for files dragged in from
// Explorer and tells drag what happens over it. It must run on the
// window's own thread. stop takes the registration back.
func (desktop) TakeFileDrops(window uintptr, drag contracts.FileDrag) (stop func(), err error) {
	if unsafe.Sizeof(uintptr(0)) < 8 {
		return func() {}, errors.New("file drops: a 64-bit build is needed")
	}
	if hr, _, _ := procOleInit.Call(0); int32(hr) < 0 {
		return func() {}, fmt.Errorf("file drops: OleInitialize: 0x%08X", uint32(hr))
	}
	t := &dropTarget{vtbl: dropVtbl(), window: window, drag: drag}
	targetMu.Lock()
	targets[window] = t
	targetMu.Unlock()
	if hr, _, _ := procRegDrop.Call(window, uintptr(unsafe.Pointer(t))); int32(hr) < 0 {
		return func() {}, fmt.Errorf("file drops: RegisterDragDrop: 0x%08X", uint32(hr))
	}
	return func() { _, _, _ = procRevoke.Call(window) }, nil
}

func dtQueryInterface(this *dropTarget, iid *windows.GUID, out *unsafe.Pointer) uintptr {
	if *iid != iidUnknown && *iid != iidDropTarget {
		*out = nil
		return eNoInterface
	}
	*out = unsafe.Pointer(this)
	this.refs.Add(1)
	return sOK
}

func dtAddRef(this *dropTarget) uintptr { return uintptr(this.refs.Add(1)) }

// dtRelease counts down; the object itself is kept in targets.
func dtRelease(this *dropTarget) uintptr { return uintptr(this.refs.Add(-1)) }

func dtDragEnter(this *dropTarget, data unsafe.Pointer, keys uint32, pt point, effect *uint32) uintptr {
	this.paths = droppedPaths(data)
	this.web = false
	switch {
	case this.paths != nil:
		if this.drag.Enter != nil {
			this.drag.Enter(this.paths, this.at(keys, pt))
		}
	case this.drag.EnterWeb != nil:
		if name, address, ok := webName(data); ok {
			this.web = true
			this.drag.EnterWeb(name, address, this.at(keys, pt))
		}
	}
	*effect = this.effect(keys, *effect)
	return sOK
}

// carries says whether the drag is one the window takes: files, or a
// picture from a web browser.
func (t *dropTarget) carries() bool { return t.paths != nil || t.web }

func dtDragOver(this *dropTarget, keys uint32, pt point, effect *uint32) uintptr {
	if this.carries() && this.drag.Over != nil {
		this.drag.Over(this.at(keys, pt))
	}
	*effect = this.effect(keys, *effect)
	return sOK
}

func dtDragLeave(this *dropTarget) uintptr {
	if this.carries() && this.drag.Leave != nil {
		this.drag.Leave()
	}
	this.paths, this.web = nil, false
	return sOK
}

func dtDrop(this *dropTarget, data unsafe.Pointer, keys uint32, pt point, effect *uint32) uintptr {
	*effect = this.effect(keys, *effect)
	at := this.at(keys, pt)
	if paths := droppedPaths(data); paths != nil {
		if this.drag.Drop != nil {
			this.drag.Drop(paths, at)
		}
	} else if this.web && this.drag.DropWeb != nil && *effect != dropNone {
		this.drag.DropWeb(readWeb(data), at)
	}
	this.paths, this.web = nil, false
	return sOK
}

// at is where the pointer is in the window, in its pixels, and the keys held.
func (t *dropTarget) at(keys uint32, pt point) contracts.DragPoint {
	p := pt
	_, _, _ = procToCli.Call(t.window, uintptr(unsafe.Pointer(&p)))
	return contracts.DragPoint{X: int(p.X), Y: int(p.Y), Shift: keys&mkShift != 0, Ctrl: keys&mkControl != 0}
}

// effect is what the drop would do, of those the source allows: nothing
// for anything but files or a browser's picture, or where the page takes
// none; a copy of a browser's picture; a move of files while Shift is
// held; else a copy.
func (t *dropTarget) effect(keys, allowed uint32) uint32 {
	if !t.carries() || (t.drag.Taken != nil && !t.drag.Taken()) {
		return dropNone
	}
	if t.web {
		return allowed & dropCopy
	}
	if keys&mkShift != 0 && allowed&dropMove != 0 {
		return dropMove
	}
	if allowed&dropCopy != 0 {
		return dropCopy
	}
	return allowed & dropMove
}

// droppedPaths are the paths of the files a drag carries; nil when it
// carries none, as a drag of text or of the page's own items.
func droppedPaths(data unsafe.Pointer) []string {
	if data == nil {
		return nil
	}
	medium, ok := getData(data, cfHDrop, -1, tymedHGlobal)
	if !ok {
		return nil
	}
	defer medium.release()
	return dropList(medium.Data)
}

// getData asks the data object for a format, the item index (-1 for
// all) by one of the media in tymed; ok false when it has none. A medium
// had is released with release. Both structures are on the heap: the
// data object may be Go's own, whose callback can move this goroutine's
// stack while it writes the medium.
func getData(data unsafe.Pointer, format uint16, index int32, tymed uint32) (*stgMedium, bool) {
	f := onHeap(formatEtc{Format: format, Aspect: dvAspectContent, Index: index, Tymed: tymed})
	medium := onHeap(stgMedium{})
	table := *(**[8]uintptr)(data)
	hr, _, _ := syscall.SyscallN(table[vtGetData], uintptr(data),
		uintptr(unsafe.Pointer(f)), uintptr(unsafe.Pointer(medium)))
	return medium, int32(hr) >= 0
}

// heapSink is where onHeap leaves its last value, so that escape analysis
// must put each on the heap.
var heapSink atomic.Pointer[any]

// onHeap is a pointer to a copy of v on the heap, never on the stack, for
// a structure handed to a COM call that may call back into Go.
func onHeap[T any](v T) *T {
	p := &v
	var held any = p
	heapSink.Store(&held)
	return p
}

// release gives a medium back to the system.
func (m *stgMedium) release() { _, _, _ = procRelMed.Call(uintptr(unsafe.Pointer(m))) }

// dropList reads the paths of an HDROP.
func dropList(drop uintptr) []string {
	n, _, _ := procQueryFn.Call(drop, 0xFFFFFFFF, 0, 0)
	paths := make([]string, 0, n)
	for i := uintptr(0); i < n; i++ {
		size, _, _ := procQueryFn.Call(drop, i, 0, 0)
		buf := make([]uint16, size+1)
		_, _, _ = procQueryFn.Call(drop, i, uintptr(unsafe.Pointer(&buf[0])), size+1)
		paths = append(paths, windows.UTF16ToString(buf))
	}
	return paths
}
