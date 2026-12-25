//go:build windows

package windows

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"unsafe"

	"reflib/internal/contracts"

	"golang.org/x/sys/windows"
)

// Watch follows a folder, or a folder tree, with ReadDirectoryChangesW
// (ADR 0037): one handle per root, with the subtree flag for a tree, read
// with overlapped I/O so that stop ends a wait at once.

// watchBuffer is what the system fills between two reads. When more changes
// come than it holds, the read reports none and the root is walked again.
// A variable only so a test can fill a smaller one.
var watchBuffer = 64 << 10

// watchCheck is how often a quiet watch checks that its root is still the
// folder it opened: a root that is renamed or moved away is reported only
// to a watch on the folder above it. A variable only so the tests' TestMain
// can shorten it, once, before any test runs.
var watchCheck uint32 = 2000 // milliseconds

const watchMask = windows.FILE_NOTIFY_CHANGE_FILE_NAME | windows.FILE_NOTIFY_CHANGE_DIR_NAME |
	windows.FILE_NOTIFY_CHANGE_SIZE | windows.FILE_NOTIFY_CHANGE_LAST_WRITE | windows.FILE_NOTIFY_CHANGE_CREATION

type dirWatch struct {
	root    string
	tree    bool           // the subtree flag
	dir     windows.Handle // the root, opened for listing
	io      windows.Handle // set when a read completes
	quit    windows.Handle // set by stop
	changed func(contracts.FolderChange)
	buf     []byte
	ov      windows.Overlapped
	pin     runtime.Pinner // the system writes into buf and ov after the call returns
}

func (disk) Watch(_ context.Context, root string, tree bool, changed func(contracts.FolderChange)) (func(), error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	w := &dirWatch{root: contracts.CleanDirPath(root), tree: tree, changed: changed, buf: make([]byte, watchBuffer)}
	opened, done := make(chan error, 1), make(chan struct{})
	go w.run(opened, done)
	if err := <-opened; err != nil {
		<-done
		if w.quit != 0 {
			_ = windows.CloseHandle(w.quit)
		}
		return nil, err
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			_ = windows.SetEvent(w.quit)
			<-done
			_ = windows.CloseHandle(w.quit)
		})
	}, nil
}

// run opens the watch, says on opened how that went, and reports changes
// until stop; done is closed once everything it held is given back. It keeps
// to one thread for the watch's life: the system ends a read with
// ERROR_OPERATION_ABORTED when the thread that asked for it exits, and Go
// ends a thread whose goroutine never unlocked it (onShellThread).
func (w *dirWatch) run(opened chan<- error, done chan<- struct{}) {
	defer close(done)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer w.close()
	err := w.open()
	opened <- err
	if err == nil {
		w.loop()
	}
}

// open takes the handles and asks for the first changes.
func (w *dirWatch) open() error {
	name, err := winPath(w.root)
	if err != nil {
		return err
	}
	w.dir, err = windows.CreateFile(name, windows.FILE_LIST_DIRECTORY,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OVERLAPPED, 0)
	if err != nil {
		w.dir = windows.InvalidHandle
		return &os.PathError{Op: "watch", Path: w.root, Err: err}
	}
	if w.io, err = windows.CreateEvent(nil, 1, 0, nil); err != nil {
		return err
	}
	if w.quit, err = windows.CreateEvent(nil, 1, 0, nil); err != nil {
		return err
	}
	w.pin.Pin(&w.buf[0])
	w.pin.Pin(&w.ov)
	return w.read()
}

// read asks for the next changes; the io event is set when they are there.
func (w *dirWatch) read() error {
	if err := windows.ResetEvent(w.io); err != nil {
		return err
	}
	w.ov = windows.Overlapped{HEvent: w.io}
	return windows.ReadDirectoryChanges(w.dir, &w.buf[0], uint32(len(w.buf)), w.tree, watchMask, nil, &w.ov, 0)
}

// close gives back the handles the goroutine owns. quit is stop's to close.
func (w *dirWatch) close() {
	if w.dir != 0 && w.dir != windows.InvalidHandle {
		_ = windows.CloseHandle(w.dir)
	}
	if w.io != 0 {
		_ = windows.CloseHandle(w.io)
	}
	w.pin.Unpin()
}

// loop reports each batch of changes until stop, or until the root goes.
func (w *dirWatch) loop() {
	ended := contracts.FolderChange{Dir: w.root, Lost: true, Ended: true}
	for {
		got, err := windows.WaitForMultipleObjects([]windows.Handle{w.quit, w.io}, false, watchCheck)
		if err != nil || got == windows.WAIT_OBJECT_0 {
			w.cancel()
			return
		}
		if got == uint32(windows.WAIT_TIMEOUT) {
			if w.moved() {
				w.changed(ended)
				w.cancel()
				return
			}
			continue
		}
		var n uint32
		err = windows.GetOverlappedResult(w.dir, &w.ov, &n, false)
		switch {
		case errors.Is(err, windows.ERROR_NOTIFY_ENUM_DIR), err == nil && n == 0:
			w.changed(contracts.FolderChange{Dir: w.root, Lost: true})
		case err != nil:
			w.changed(ended)
			return
		default:
			w.report(w.buf[:n])
		}
		if w.moved() {
			w.changed(ended)
			w.cancel()
			return
		}
		if err := w.read(); err != nil {
			w.changed(ended)
			return
		}
	}
}

// moved reports whether the root's path no longer names the folder the
// watch opened: it was removed, renamed or moved away.
func (w *dirWatch) moved() bool {
	var mine, now windows.ByHandleFileInformation
	if windows.GetFileInformationByHandle(w.dir, &mine) != nil {
		return true
	}
	name, err := winPath(w.root)
	if err != nil {
		return true
	}
	h, err := windows.CreateFile(name, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return true
	}
	defer func() { _ = windows.CloseHandle(h) }()
	if windows.GetFileInformationByHandle(h, &now) != nil {
		return true
	}
	return mine.VolumeSerialNumber != now.VolumeSerialNumber ||
		mine.FileIndexHigh != now.FileIndexHigh || mine.FileIndexLow != now.FileIndexLow
}

// cancel ends the read under way and waits until the system no longer
// writes into the buffer.
func (w *dirWatch) cancel() {
	if err := windows.CancelIoEx(w.dir, &w.ov); err == nil {
		var n uint32
		_ = windows.GetOverlappedResult(w.dir, &w.ov, &n, true)
	}
}

// report walks the records of one read.
func (w *dirWatch) report(buf []byte) {
	for off := 0; off+int(unsafe.Sizeof(windows.FileNotifyInformation{})) <= len(buf); {
		info := (*windows.FileNotifyInformation)(unsafe.Pointer(&buf[off]))
		name := unsafe.Slice(&info.FileName, info.FileNameLength/2)
		w.one(info.Action, windows.UTF16ToString(name))
		if info.NextEntryOffset == 0 {
			return
		}
		off += int(info.NextEntryOffset)
	}
}

// one turns a record into the folder it changed. A folder that appeared
// is reported for a walk of its own; a folder whose time changed is not
// reported, since the changes in it are reported themselves.
func (w *dirWatch) one(action uint32, name string) {
	path := filepath.Join(w.root, name)
	switch action {
	case windows.FILE_ACTION_ADDED, windows.FILE_ACTION_RENAMED_NEW_NAME:
		if info, err := os.Lstat(path); err == nil && info.IsDir() {
			w.changed(contracts.FolderChange{Dir: path, New: true})
		}
	case windows.FILE_ACTION_MODIFIED:
		if info, err := os.Lstat(path); err == nil && info.IsDir() {
			return
		}
	}
	w.changed(contracts.FolderChange{Dir: filepath.Dir(path)})
}
