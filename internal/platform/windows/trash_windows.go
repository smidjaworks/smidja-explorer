//go:build windows

package windows

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"reflib/internal/contracts"

	ole "github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Trash moves files to the recycle bin through the shell, as Explorer does.
// It never deletes for good (ADR 0033): every path is checked first, and if
// the bin could not take one of them nothing is moved at all.
func (disk) Trash(_ context.Context, paths []string) error {
	if len(paths) == 0 {
		return nil
	}
	clean := make([]string, len(paths))
	for i, p := range paths {
		abs, err := filepath.Abs(plainPath(p))
		if err != nil {
			return err
		}
		where, err := canRecycle(abs)
		if err != nil {
			return fmt.Errorf("%s: %w", abs, err)
		}
		clean[i] = where
	}
	if err := onShellThread(func() error { return recycle(clean) }); err != nil {
		return err
	}
	return allGone(clean)
}

// allGone is the check after the move: a path still there was not recycled.
func allGone(paths []string) error {
	for _, p := range paths {
		if _, err := os.Lstat(p); err == nil {
			return fmt.Errorf("%s: %w", p, contracts.ErrNotRecycled)
		}
	}
	return nil
}

// ---- may this file go to the bin? ----

// bin is what Windows is set to do with deleted files on one drive.
type bin struct {
	fixed      bool  // a drive inside this computer
	off        bool  // the bin is switched off, by a policy or for this drive
	capacityMB int64 // the largest the bin may grow; a larger file would be deleted for good
}

// accepts reports whether a file of this size would land in the bin.
func (b bin) accepts(size int64) error {
	switch {
	case !b.fixed, b.off:
		return contracts.ErrNoRecycleBin
	case b.capacityMB <= 0, size > b.capacityMB<<20:
		return contracts.ErrTooLargeForBin
	}
	return nil
}

// canRecycle checks one file against the bin and returns where it really
// is, the path the shell is given. A path past MAX_PATH is refused here: the
// shell cannot recycle it and would instead ask whether to delete it for
// good, a question the app must never put.
//
// The bin is that of the volume the file is really on, not of the drive
// letter it was reached by: a folder can be another volume mounted there, or
// a junction or link to another drive or a share, and such a volume has a bin
// of its own or none.
func canRecycle(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", contracts.ErrNotAFile
	}
	if pastMaxPath(path) {
		return "", contracts.ErrTooLongForBin
	}
	where, err := realPath(path)
	if err != nil {
		return "", err
	}
	if pastMaxPath(where) {
		return "", contracts.ErrTooLongForBin
	}
	root, err := volumeRoot(where)
	if err != nil {
		return "", contracts.ErrNoRecycleBin
	}
	return where, binOf(root).accepts(info.Size())
}

// realPath is where a file really is, every junction, link and mounted
// folder on the way followed. A drive made with subst has no bin, nor does a
// share: the shell would delete from them for good.
func realPath(path string) (string, error) {
	if substDrive(filepath.VolumeName(path)) {
		return "", contracts.ErrNoRecycleBin
	}
	final, err := finalPath(path)
	if err != nil {
		return "", err
	}
	return localFinal(final)
}

// localFinal turns the system's final path into a plain one; a path on a
// share, or one with no drive at all, has no bin.
func localFinal(final string) (string, error) {
	if !strings.HasPrefix(final, `\\?\`) || strings.HasPrefix(final, `\\?\UNC\`) {
		return "", contracts.ErrNoRecycleBin
	}
	plain := plainPath(final)
	if len(plain) < 3 || plain[1] != ':' || plain[2] != '\\' {
		return "", contracts.ErrNoRecycleBin
	}
	return plain, nil
}

// substDrive reports whether a drive such as X: is a folder given a letter
// with subst: its device is a path (\??\C:\...), not a volume.
func substDrive(drive string) bool {
	if len(drive) != 2 || drive[1] != ':' {
		return false
	}
	name, err := windows.UTF16PtrFromString(drive)
	if err != nil {
		return true
	}
	var target [windows.MAX_PATH]uint16
	if _, err := windows.QueryDosDevice(name, &target[0], uint32(len(target))); err != nil {
		return true // not known as a device: nothing to trust
	}
	return strings.HasPrefix(windows.UTF16ToString(target[:]), `\??\`)
}

// finalPath asks the system where an open file really is: \\?\C:\..., or
// \\?\UNC\host\share\... for a file on a share. The flag for folders lets
// the same call open one.
func finalPath(path string) (string, error) {
	name, err := winPath(path)
	if err != nil {
		return "", err
	}
	h, err := windows.CreateFile(name, 0,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return "", err
	}
	defer func() { _ = windows.CloseHandle(h) }()
	buf := make([]uint16, windows.MAX_PATH)
	for {
		n, err := windows.GetFinalPathNameByHandle(h, &buf[0], uint32(len(buf)), volumeNameDOS)
		if err != nil {
			return "", contracts.ErrNoRecycleBin // no drive letter or folder leads to its volume
		}
		if int(n) < len(buf) {
			return windows.UTF16ToString(buf[:n]), nil
		}
		buf = make([]uint16, n+1)
	}
}

// volumeNameDOS asks GetFinalPathNameByHandle for a path with a drive letter
// (VOLUME_NAME_DOS, normalised).
const volumeNameDOS = 0

// volumeRoot is the root of the volume a plain path is on: C:\, or the
// folder another volume is mounted at, such as C:\Mounted\Photos\.
func volumeRoot(path string) (string, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return "", err
	}
	var root [windows.MAX_PATH]uint16
	if err := windows.GetVolumePathName(name, &root[0], uint32(len(root))); err != nil {
		return "", err
	}
	return windows.UTF16ToString(root[:]), nil
}

// binOf reads the bin's settings for a drive root such as C:\. Anything it
// cannot find out counts against the bin, never for it.
func binOf(root string) bin {
	rootPtr, err := windows.UTF16PtrFromString(root)
	if err != nil || strings.HasPrefix(root, `\\`) || windows.GetDriveType(rootPtr) != windows.DRIVE_FIXED {
		return bin{}
	}
	b := bin{fixed: true, off: policyOff(), capacityMB: defaultCapacityMB(rootPtr)}
	key, err := registry.OpenKey(registry.CURRENT_USER, binKey+`\`+volumeGUID(rootPtr), registry.QUERY_VALUE)
	if err != nil {
		return b // never set for this drive: Windows uses its defaults
	}
	defer key.Close()
	if nuke, _, err := key.GetIntegerValue("NukeOnDelete"); err == nil && nuke != 0 {
		b.off = true
	}
	if mb, _, err := key.GetIntegerValue("MaxCapacity"); err == nil {
		b.capacityMB = int64(mb)
	}
	return b
}

const (
	binKey    = `Software\Microsoft\Windows\CurrentVersion\Explorer\BitBucket\Volume`
	policyKey = `Software\Microsoft\Windows\CurrentVersion\Policies\Explorer`
)

// policyOff reports the policy "do not move deleted files to the recycle bin".
func policyOff() bool {
	for _, hive := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		key, err := registry.OpenKey(hive, policyKey, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		off, _, err := key.GetIntegerValue("NoRecycleFiles")
		key.Close()
		if err == nil && off != 0 {
			return true
		}
	}
	return false
}

// volumeGUID returns the {…} name of a drive, which is how the bin's settings
// are keyed. Empty when it cannot be read; no settings are then found. The
// name is \\?\Volume{…}\, 49 characters, whatever the length of the file's
// path, so MAX_PATH is room enough.
func volumeGUID(root *uint16) string {
	var name [windows.MAX_PATH]uint16
	if err := windows.GetVolumeNameForVolumeMountPoint(root, &name[0], uint32(len(name))); err != nil {
		return ""
	}
	s := windows.UTF16ToString(name[:])
	from, to := strings.IndexByte(s, '{'), strings.IndexByte(s, '}')
	if from < 0 || to < from {
		return ""
	}
	return s[from : to+1]
}

// defaultCapacityMB is the size Windows gives a bin nobody has set: a tenth
// of the first 40 GB of the drive and a twentieth of the rest. Half of that
// is used here, to stay on the safe side of the real limit.
func defaultCapacityMB(root *uint16) int64 {
	var free, total, totalFree uint64
	if err := windows.GetDiskFreeSpaceEx(root, &free, &total, &totalFree); err != nil {
		return 0
	}
	mb := int64(total >> 20)
	const first = 40 << 10
	if mb <= first {
		return mb / 10 / 2
	}
	return (first/10 + (mb-first)/20) / 2
}

// ---- the move itself, through the shell's IFileOperation ----

var (
	ole32                           = windows.NewLazySystemDLL("ole32.dll")
	shell32                         = windows.NewLazySystemDLL("shell32.dll")
	procCoCreateInstance            = ole32.NewProc("CoCreateInstance")
	procSHCreateItemFromParsingName = shell32.NewProc("SHCreateItemFromParsingName")

	clsidFileOperation = windows.GUID{Data1: 0x3ad05575, Data2: 0x8857, Data3: 0x4850, Data4: [8]byte{0x92, 0x77, 0x11, 0xb8, 0x5b, 0xdb, 0x8e, 0x09}}
	iidFileOperation   = windows.GUID{Data1: 0x947aab5f, Data2: 0x0a5c, Data3: 0x4c13, Data4: [8]byte{0xb4, 0xd6, 0x4b, 0xf7, 0x83, 0x6f, 0xc9, 0xf8}}
	iidShellItem       = windows.GUID{Data1: 0x43826d1e, Data2: 0xe718, Data3: 0x42ee, Data4: [8]byte{0xbc, 0x55, 0xa1, 0xe2, 0x61, 0xc3, 0x7b, 0xfe}}
)

// Positions in the method tables of IUnknown and IFileOperation.
const (
	vtRelease                 = 2
	vtSetOperationFlags       = 5
	vtSetOwnerWindow          = 9
	vtDeleteItem              = 18
	vtPerformOperations       = 21
	vtGetAnyOperationsAborted = 22
)

// The flags of the operation. "Recycle" is asked for twice (the old flag and
// the new one). The shell shows no progress and no error box. It is NOT told
// to answer its questions with yes: the one question it could still have is
// "delete this for good?", and that must never be answered by the app.
const (
	fofSilent           = 0x0004
	fofAllowUndo        = 0x0040
	fofNoErrorUI        = 0x0400
	fofWantNukeWarning  = 0x4000
	fofxRecycleOnDelete = 0x00080000
	fofxEarlyFailure    = 0x00100000
	recycleFlags        = fofSilent | fofAllowUndo | fofNoErrorUI | fofWantNukeWarning | fofxRecycleOnDelete | fofxEarlyFailure

	clsctxAll = 0x17
)

// onShellThread runs fn on a thread of its own that has COM set up, which
// the shell's objects need.
func onShellThread(fn func() error) error {
	done := make(chan error, 1)
	go func() {
		runtime.LockOSThread() // never unlocked: the thread ends with the goroutine
		started, err := startCOM()
		if err != nil {
			done <- err
			return
		}
		if started {
			defer windows.CoUninitialize()
		}
		done <- fn()
	}()
	return <-done
}

// startCOM starts COM on the calling thread, single-threaded as the shell
// wants it. A thread that already has COM is used as it is: S_FALSE (this
// mode, started before) still needs its CoUninitialize; RPC_E_CHANGED_MODE
// (the other mode) does not, and the shell calls work in it too. started
// says whether CoUninitialize is owed.
func startCOM() (started bool, err error) {
	const apartment = windows.COINIT_APARTMENTTHREADED | windows.COINIT_DISABLE_OLE1DDE
	switch err := windows.CoInitializeEx(0, apartment); {
	case err == nil, errors.Is(err, syscall.Errno(sFalse)):
		return true, nil
	case errors.Is(err, syscall.Errno(windows.RPC_E_CHANGED_MODE)):
		return false, nil
	default:
		return false, fmt.Errorf("start COM: %w", err)
	}
}

// sFalse is the HRESULT S_FALSE: done before, nothing new.
const sFalse = 1

// comCall calls method n of a COM object and turns a failed result into an
// error.
func comCall(what string, obj unsafe.Pointer, n int, args ...uintptr) error {
	table := *(**[32]uintptr)(obj)
	hr, _, _ := syscall.SyscallN(table[n], append([]uintptr{uintptr(obj)}, args...)...)
	return failed(what, hr)
}

func failed(what string, hr uintptr) error {
	if int32(hr) < 0 {
		return fmt.Errorf("%s: %w (0x%08X)", what, contracts.ErrNotRecycled, uint32(hr))
	}
	return nil
}

func release(obj unsafe.Pointer) {
	if obj != nil {
		_ = comCall("release", obj, vtRelease)
	}
}

func recycle(paths []string) error {
	var op unsafe.Pointer
	hr, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidFileOperation)), 0, clsctxAll,
		uintptr(unsafe.Pointer(&iidFileOperation)), uintptr(unsafe.Pointer(&op)))
	if err := failed("create the file operation", hr); err != nil {
		return err
	}
	defer release(op)
	if err := comCall("set the flags", op, vtSetOperationFlags, recycleFlags); err != nil {
		return err
	}
	// The shell's one question ("delete this for good?") opens in front of
	// the app's window, not behind it while the call waits for an answer.
	if owner := ownerWindow.Load(); owner != 0 {
		if err := comCall("set the owner window", op, vtSetOwnerWindow, owner); err != nil {
			return err
		}
	}
	for _, p := range paths {
		if err := addDelete(op, p); err != nil {
			return err
		}
	}
	if err := comCall("move to the recycle bin", op, vtPerformOperations); err != nil {
		return err
	}
	var aborted int32
	if err := comCall("ask the outcome", op, vtGetAnyOperationsAborted, uintptr(unsafe.Pointer(&aborted))); err != nil {
		return err
	}
	if aborted != 0 {
		return contracts.ErrNotRecycled
	}
	return nil
}

// addDelete queues one file on the operation.
func addDelete(op unsafe.Pointer, path string) error {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	var item unsafe.Pointer
	hr, _, _ := procSHCreateItemFromParsingName.Call(
		uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&iidShellItem)), uintptr(unsafe.Pointer(&item)))
	if err := failed("find "+path, hr); err != nil {
		return err
	}
	defer release(item)
	return comCall("queue "+path, op, vtDeleteItem, uintptr(item), 0)
}

// ---- putting a file back: the shell's own Restore ----

// binFolder is the shell's number for the recycle bin (ssfBITBUCKET).
const binFolder = 10

// deletedSlack is how far before after an item may be dated: the bin keeps
// the time of a deletion to the second.
const deletedSlack = 2 * time.Second

// Restore is RestoreAll of one file.
func (d disk) Restore(ctx context.Context, path string, after time.Time) error {
	return d.RestoreAll(ctx, []contracts.Binned{{Path: path, After: after}})[0]
}

// RestoreAll finds each file in the bin by its original folder and name, the
// newest deleted at after or later, reading the bin once, and has the shell
// restore it with the item's "undelete" verb, as Explorer's Restore does.
// The shell would ask before replacing a file at the old path, so a taken
// name is refused first.
func (disk) RestoreAll(_ context.Context, items []contracts.Binned) []error {
	errs := make([]error, len(items))
	wants := map[string]*wanted{}
	for i, it := range items {
		w, err := wantedOf(it)
		if err == nil && wants[w.key] != nil {
			err = fmt.Errorf("restore %s: %w", w.path, contracts.ErrNameTaken) // named twice
		}
		if err != nil {
			errs[i] = err
			continue
		}
		w.at = i
		wants[w.key] = w
	}
	if len(wants) == 0 {
		return errs
	}
	err := onShellThread(func() error { return undelete(wants) })
	for _, w := range wants {
		errs[w.at] = w.result(err)
	}
	return errs
}

// wanted is a file to take out of the bin.
type wanted struct {
	at    int    // its place among the items asked for
	path  string // where it goes back to, as the caller names it
	key   string // where the bin says it was, by contracts.PathKey
	after time.Time
	// item is the newest item of the bin for it, deleted at deleted; nil
	// for none.
	item    *ole.IDispatch
	deleted time.Time
	err     error // why the shell did not put it back
}

// wantedOf is what to look for in the bin; a name taken at the path is
// ErrNameTaken.
func wantedOf(it contracts.Binned) (*wanted, error) {
	abs, err := filepath.Abs(plainPath(it.Path))
	if err != nil {
		return nil, err
	}
	if _, err := os.Lstat(abs); err == nil {
		return nil, fmt.Errorf("restore %s: %w", abs, contracts.ErrNameTaken)
	}
	return &wanted{path: abs, key: contracts.PathKey(realPlace(abs)), after: it.After.Add(-deletedSlack)}, nil
}

// realPlace is where a file that is gone from path really was, as Trash
// told the shell (canRecycle): the nearest folder above it that is there,
// every junction, link and mounted folder followed, and the rest of the path
// below it. It is path itself when no folder says.
func realPlace(path string) string {
	rest := filepath.Base(path)
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		if final, err := finalPath(dir); err == nil {
			if plain, err := localFinal(final); err == nil {
				return filepath.Join(plain, rest)
			}
			return path
		}
		if filepath.Dir(dir) == dir {
			return path
		}
		rest = filepath.Join(filepath.Base(dir), rest)
	}
}

// result is what became of the file, once the shell's work ended with err.
func (w *wanted) result(err error) error {
	if err == nil {
		err = w.err
	}
	if err != nil {
		return err
	}
	if _, err := os.Lstat(w.path); err != nil {
		return fmt.Errorf("restore %s: %w", w.path, contracts.ErrNotRestored)
	}
	return nil
}

// putBack has the shell restore the item found.
func (w *wanted) putBack() error {
	if w.item == nil {
		return fmt.Errorf("restore %s: %w", w.path, contracts.ErrNotInBin)
	}
	done, err := oleutil.CallMethod(w.item, "InvokeVerb", "undelete")
	if err != nil {
		return fmt.Errorf("restore %s: %w: %w", w.path, contracts.ErrNotRestored, err)
	}
	_ = done.Clear()
	return nil
}

// undelete restores, for each file wanted, the newest item of the bin that
// was at its path and was deleted after its time. What kept one in the bin
// is its err; an error is one that stopped them all.
func undelete(wants map[string]*wanted) error {
	unknown, err := oleutil.CreateObject("Shell.Application")
	if err != nil {
		return fmt.Errorf("restore: the shell: %w", err)
	}
	defer unknown.Release()
	shell, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return fmt.Errorf("restore: the shell: %w", err)
	}
	defer shell.Release()
	items, err := shellBinItems(shell)
	if err != nil {
		return err
	}
	defer items.Release()
	defer func() {
		for _, w := range wants {
			w.take(nil, time.Time{})
		}
	}()
	if err := findNewest(items, wants); err != nil {
		return err
	}
	for _, w := range wants {
		w.err = w.putBack()
	}
	return nil
}

// shellBinItems is the list of the recycle bin's items, of every drive.
func shellBinItems(shell *ole.IDispatch) (*ole.IDispatch, error) {
	folder, err := oleutil.CallMethod(shell, "NameSpace", binFolder)
	if err != nil {
		return nil, fmt.Errorf("restore: the recycle bin: %w", err)
	}
	bin := dispatchOf(folder)
	if bin == nil {
		return nil, fmt.Errorf("restore: %w", contracts.ErrNotInBin)
	}
	defer bin.Release()
	items, err := oleutil.CallMethod(bin, "Items")
	if err != nil {
		return nil, fmt.Errorf("restore: the recycle bin's items: %w", err)
	}
	list := dispatchOf(items)
	if list == nil {
		return nil, fmt.Errorf("restore: the recycle bin's items: %w", contracts.ErrNotInBin)
	}
	return list, nil
}

// findNewest goes through the bin once and gives each file wanted the
// newest item deleted from its path after its time.
func findNewest(items *ole.IDispatch, wants map[string]*wanted) error {
	count, err := oleutil.GetProperty(items, "Count")
	if err != nil {
		return fmt.Errorf("restore: the recycle bin's items: %w", err)
	}
	n := int(count.Val)
	_ = count.Clear()
	for i := range n {
		v, err := oleutil.CallMethod(items, "Item", i)
		if err != nil {
			continue
		}
		item := dispatchOf(v)
		if item == nil {
			continue
		}
		w := wants[originOf(item)]
		if w == nil {
			item.Release()
			continue
		}
		at, ok := deletedAt(item)
		if !ok || at.Before(w.after) || (w.item != nil && !at.After(w.deleted)) {
			item.Release()
			continue
		}
		w.take(item, at)
	}
	return nil
}

// take makes item the one found, letting go of the one before; nil lets go
// of it alone.
func (w *wanted) take(item *ole.IDispatch, at time.Time) {
	if w.item != nil {
		w.item.Release()
	}
	w.item, w.deleted = item, at
}

// originOf is where an item of the bin was, by contracts.PathKey.
func originOf(item *ole.IDispatch) string {
	return contracts.PathKey(filepath.Join(property(item, "System.Recycle.DeletedFrom"), property(item, "System.FileName")))
}

// deletedAt is when an item of the bin was deleted. The bin's dates are in
// UTC.
func deletedAt(item *ole.IDispatch) (time.Time, bool) {
	when, err := oleutil.CallMethod(item, "ExtendedProperty", "System.Recycle.DateDeleted")
	if err != nil {
		return time.Time{}, false
	}
	at, ok := valueOf(when).(time.Time)
	return at, ok
}

// property is a text property of a shell item; empty when it has none.
func property(item *ole.IDispatch, name string) string {
	v, err := oleutil.CallMethod(item, "ExtendedProperty", name)
	if err != nil {
		return ""
	}
	s, _ := valueOf(v).(string)
	return s
}

// valueOf is the plain value the shell answered with (a text, a number, a
// date), a copy, and frees what the VARIANT held. An object is taken by
// dispatchOf instead: freeing its VARIANT would let go of it.
func valueOf(v *ole.VARIANT) any {
	defer func() { _ = v.Clear() }()
	return v.Value()
}

// dispatchOf is the object the shell answered with, the caller's to
// Release; nil for anything else, which is freed.
func dispatchOf(v *ole.VARIANT) *ole.IDispatch {
	if d := v.ToIDispatch(); d != nil {
		return d
	}
	_ = v.Clear()
	return nil
}
