//go:build windows

package windows

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"reflib/internal/contracts"
)

// The app's local channel on Windows (ADR 0028): a named pipe that only
// the current user may open (its DACL names the user alone) and that
// refuses clients on other machines. Its handles are overlapped, so a read
// and a write go on at once; os.NewFile puts them on the runtime's I/O
// completion port.

const (
	pipePrefix = `\\.\pipe\`
	pipeBuffer = 64 << 10
	// dialTries and dialPause: how long DialLocal waits while every
	// instance of the pipe is busy.
	dialTries = 40
	dialPause = 50 * time.Millisecond
)

// pipeListener makes one instance of the pipe per connection.
type pipeListener struct {
	path string
	sd   *windows.SECURITY_DESCRIPTOR
	stop windows.Handle // set by Close: a waiting Accept returns

	mu      sync.Mutex
	first   bool           // the next instance is the first: none other may exist
	pending windows.Handle // the instance made and not yet connected; 0 for none
	closed  atomic.Bool
}

func (native) ListenLocal(name string) (contracts.LocalListener, error) {
	sd, err := userOnly()
	if err != nil {
		return nil, err
	}
	stop, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return nil, err
	}
	l := &pipeListener{path: pipePrefix + name, sd: sd, stop: stop, first: true}
	// The first instance now: a name another process holds fails here.
	if l.pending, err = l.instance(); err != nil {
		_ = windows.CloseHandle(stop)
		return nil, err
	}
	return l, nil
}

// userOnly is a security descriptor that lets the current user, and no
// one else, open the pipe.
func userOnly() (*windows.SECURITY_DESCRIPTOR, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	return windows.SecurityDescriptorFromString("D:P(A;;GA;;;" + user.User.Sid.String() + ")")
}

// instance makes one instance of the pipe, waiting for a client.
func (l *pipeListener) instance() (windows.Handle, error) {
	sa := &windows.SecurityAttributes{SecurityDescriptor: l.sd}
	sa.Length = uint32(unsafe.Sizeof(*sa))
	flags := uint32(windows.PIPE_ACCESS_DUPLEX | windows.FILE_FLAG_OVERLAPPED)
	l.mu.Lock()
	if l.first {
		flags |= windows.FILE_FLAG_FIRST_PIPE_INSTANCE
		l.first = false
	}
	l.mu.Unlock()
	mode := uint32(windows.PIPE_TYPE_BYTE | windows.PIPE_READMODE_BYTE | windows.PIPE_WAIT | windows.PIPE_REJECT_REMOTE_CLIENTS)
	path, err := windows.UTF16PtrFromString(l.path)
	if err != nil {
		return 0, err
	}
	return windows.CreateNamedPipe(path, flags, mode, windows.PIPE_UNLIMITED_INSTANCES, pipeBuffer, pipeBuffer, 0, sa)
}

// Accept waits for the next client and hands its connection over. An
// instance whose connect failed is closed, and the next Accept makes another.
func (l *pipeListener) Accept() (io.ReadWriteCloser, error) {
	if l.closed.Load() {
		return nil, contracts.ErrListenerClosed
	}
	l.mu.Lock()
	h := l.pending
	l.pending = 0
	l.mu.Unlock()
	if h == 0 {
		var err error
		if h, err = l.instance(); err != nil {
			return nil, err
		}
	}
	if err := l.connect(h); err != nil {
		_ = windows.CloseHandle(h)
		return nil, err
	}
	return os.NewFile(uintptr(h), l.path), nil
}

// connect waits for a client on one instance, or for Close.
func (l *pipeListener) connect(h windows.Handle) error {
	ev, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return err
	}
	defer func() { _ = windows.CloseHandle(ev) }()
	ov := &windows.Overlapped{HEvent: ev}
	var pin runtime.Pinner // the system writes into ov after the call returns
	pin.Pin(ov)
	defer pin.Unpin() // every way out below: the connect has ended
	switch err := windows.ConnectNamedPipe(h, ov); {
	case err == nil, errors.Is(err, windows.ERROR_PIPE_CONNECTED),
		errors.Is(err, windows.ERROR_NO_DATA): // it came and left already; what it wrote is there to read
		return nil
	case !errors.Is(err, windows.ERROR_IO_PENDING):
		return err
	}
	var done uint32
	which, err := windows.WaitForMultipleObjects([]windows.Handle{ev, l.stop}, false, windows.INFINITE)
	if err == nil && which == windows.WAIT_OBJECT_0 {
		return windows.GetOverlappedResult(h, ov, &done, false)
	}
	_ = windows.CancelIoEx(h, ov)
	_ = windows.GetOverlappedResult(h, ov, &done, true)
	if err != nil {
		return fmt.Errorf("wait for a client: %w", err) // the listener is still open
	}
	return contracts.ErrListenerClosed
}

// Close stops the listener: a waiting Accept returns, and the connections
// accepted go on until each is closed.
func (l *pipeListener) Close() error {
	if l.closed.Swap(true) {
		return nil
	}
	_ = windows.SetEvent(l.stop)
	l.mu.Lock()
	h := l.pending
	l.pending = 0
	l.mu.Unlock()
	if h != 0 {
		_ = windows.CloseHandle(h)
	}
	return nil
}

func (native) DialLocal(name string) (io.ReadWriteCloser, error) {
	path, err := windows.UTF16PtrFromString(pipePrefix + name)
	if err != nil {
		return nil, err
	}
	// SECURITY_IDENTIFICATION: the server may learn who connects, never
	// act as this user.
	flags := uint32(windows.FILE_FLAG_OVERLAPPED | windows.SECURITY_SQOS_PRESENT | windows.SECURITY_IDENTIFICATION)
	for range dialTries {
		h, err := windows.CreateFile(path, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, flags, 0)
		switch {
		case err == nil:
			return os.NewFile(uintptr(h), pipePrefix+name), nil
		case errors.Is(err, windows.ERROR_FILE_NOT_FOUND):
			return nil, contracts.ErrNoListener
		case !errors.Is(err, windows.ERROR_PIPE_BUSY):
			return nil, err
		}
		time.Sleep(dialPause)
	}
	return nil, windows.ERROR_PIPE_BUSY
}

// StartApart starts the program out of this process's job object where
// the job allows it, so a client that ends smidja ends nothing it started;
// where it does not, inside it.
func (native) StartApart(program string, args ...string) error {
	start := func(flags uint32) error {
		cmd := exec.Command(program, args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags}
		if err := cmd.Start(); err != nil {
			return err
		}
		return cmd.Process.Release()
	}
	err := start(windows.CREATE_BREAKAWAY_FROM_JOB | windows.CREATE_NEW_PROCESS_GROUP)
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		err = start(windows.CREATE_NEW_PROCESS_GROUP)
	}
	return err
}
