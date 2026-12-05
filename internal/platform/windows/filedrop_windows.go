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
	if this.paths != nil && this.drag.Enter != nil {
		this.drag.Enter(this.paths, this.at(keys, pt))
	}
	*effect = this.effect(keys, *effect)
	return sOK
}

func dtDragOver(this *dropTarget, keys uint32, pt point, effect *uint32) uintptr {
	if this.paths != nil && this.drag.Over != nil {
		this.drag.Over(this.at(keys, pt))
	}
	*effect = this.effect(keys, *effect)
	return sOK
}

func dtDragLeave(this *dropTarget) uintptr {
	if this.paths != nil && this.drag.Leave != nil {
		this.drag.Leave()
	}
	this.paths = nil
	return sOK
}

func dtDrop(this *dropTarget, data unsafe.Pointer, keys uint32, pt point, effect *uint32) uintptr {
	paths := droppedPaths(data)
	*effect = this.effect(keys, *effect)
	if paths != nil && this.drag.Drop != nil {
		this.drag.Drop(paths, this.at(keys, pt))
	}
	this.paths = nil
	return sOK
}

// at is where the pointer is in the window, in its pixels, and the keys held.
func (t *dropTarget) at(keys uint32, pt point) contracts.DragPoint {
	p := pt
	_, _, _ = procToCli.Call(t.window, uintptr(unsafe.Pointer(&p)))
	return contracts.DragPoint{X: int(p.X), Y: int(p.Y), Shift: keys&mkShift != 0, Ctrl: keys&mkControl != 0}
}

// effect is what the drop would do, of those the source allows: nothing
// for anything but files or where the page takes none; a move while Shift
// is held; else a copy.
func (t *dropTarget) effect(keys, allowed uint32) uint32 {
	if t.paths == nil || (t.drag.Taken != nil && !t.drag.Taken()) {
		return dropNone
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
	format := formatEtc{Format: cfHDrop, Aspect: dvAspectContent, Index: -1, Tymed: tymedHGlobal}
	var medium stgMedium
	table := *(**[8]uintptr)(data)
	hr, _, _ := syscall.SyscallN(table[vtGetData], uintptr(data),
		uintptr(unsafe.Pointer(&format)), uintptr(unsafe.Pointer(&medium)))
	if int32(hr) < 0 {
		return nil
	}
	defer func() { _, _, _ = procRelMed.Call(uintptr(unsafe.Pointer(&medium))) }()
	return dropList(medium.Data)
}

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
