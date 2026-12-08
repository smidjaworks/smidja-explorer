//go:build windows

package windows

import (
	"errors"
	"os"
	"runtime"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The foreground watched by KeepBehind: a hook on the system's foreground
// changes, told out of context on a thread of its own that runs a message
// loop. Wails activates the app's window as its page first loads, styles
// or not; that foreground is handed back at once. The web view's windows
// live in its own processes: when Chromium brings one forward, the system
// lets only that process give the foreground away, and the hand-back is
// refused unless the system's foreground lock has run out.

const (
	eventSystemForeground = 0x0003 // EVENT_SYSTEM_FOREGROUND
	winEventOutOfContext  = 0x0000 // WINEVENT_OUTOFCONTEXT
	wmQuit                = 0x0012 // WM_QUIT
)

var (
	procSetWinEventHook     = user32.NewProc("SetWinEventHook")
	procUnhookWinEvent      = user32.NewProc("UnhookWinEvent")
	procGetMessage          = user32.NewProc("GetMessageW")
	procPostThreadMessage   = user32.NewProc("PostThreadMessageW")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
)

// keeper is the one watch: a callback the system calls can be made only so
// many times in a process, so it is made once.
var (
	keeper     behind
	keeperOnce sync.Once
	keeperCall uintptr
)

// KeepBehind starts the watch of the foreground; stop ends it.
func (desktop) KeepBehind() (stop func(), err error) {
	keeperOnce.Do(func() { keeperCall = windows.NewCallback(foregroundMoved) })
	if fg := windows.GetForegroundWindow(); fg != 0 && !ours(fg) {
		keeper.moved(uintptr(fg), false)
	}
	started := make(chan uint32, 1)
	failed := make(chan error, 1)
	go watchForeground(started, failed)
	select {
	case thread := <-started:
		return func() { _, _, _ = procPostThreadMessage.Call(uintptr(thread), wmQuit, 0, 0) }, nil
	case err := <-failed:
		return nil, err
	}
}

// watchForeground sets the hook on a thread of its own and runs its message
// loop until stop posts WM_QUIT.
func watchForeground(started chan<- uint32, failed chan<- error) {
	runtime.LockOSThread() // the hook belongs to this thread; it ends with it
	hook, _, err := procSetWinEventHook.Call(eventSystemForeground, eventSystemForeground, 0,
		keeperCall, 0, 0, winEventOutOfContext)
	if hook == 0 {
		failed <- errors.Join(errors.New("set the foreground hook"), err)
		return
	}
	defer func() { _, _, _ = procUnhookWinEvent.Call(hook) }()
	started <- windows.GetCurrentThreadId()
	var msg [48]byte // MSG, read by nobody
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if r == 0 || int32(r) == -1 {
			return
		}
	}
}

// foregroundMoved is the hook's callback: a window became the foreground.
func foregroundMoved(_, _, window, _, _, _, _ uintptr) uintptr {
	hwnd := windows.HWND(window)
	back := keeper.moved(window, ours(hwnd))
	if back == 0 {
		return 0
	}
	if !windows.IsWindow(windows.HWND(back)) {
		keeper.gone(back)
		return 0
	}
	handBack(windows.HWND(back))
	return 0
}

// ours says whether the window belongs to the app's process or to one it
// started, as the web view's are.
func ours(hwnd windows.HWND) bool {
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(hwnd, &pid); err != nil || pid == 0 {
		return false
	}
	self := os.Getpid()
	if int(pid) == self {
		return true
	}
	children, err := native{}.ChildProcesses(self)
	return err == nil && inTree(int(pid), self, children)
}

// handBack gives the foreground back to window. The system allows it while
// the window that took it is the app's own: the app is then the foreground
// process. One the web view took is the web view's process's to give, and
// the system refuses it here; the page keeps it from taking one (the page
// moves no focus out of sight, frontend/src/ui/focus.ts).
func handBack(window windows.HWND) {
	_, _, _ = procSetForegroundWindow.Call(uintptr(window))
}
