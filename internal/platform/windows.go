//go:build windows

package platform

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"reflib/internal/contracts"

	"golang.org/x/sys/windows"
)

type native struct{}

func newNative() contracts.Platform { return native{} }

var (
	user32                = windows.NewLazySystemDLL("user32.dll")
	kernel32              = windows.NewLazySystemDLL("kernel32.dll")
	procGetLastInputInfo  = user32.NewProc("GetLastInputInfo")
	procGetTickCount      = kernel32.NewProc("GetTickCount")
	procGetPowerStatus    = kernel32.NewProc("GetSystemPowerStatus")
	procNotificationState = shell32.NewProc("SHQueryUserNotificationState")
	procProcessMemoryInfo = kernel32.NewProc("K32GetProcessMemoryInfo")
	procProcessIoCounters = kernel32.NewProc("GetProcessIoCounters")
)

// Created returns when a file landed on this disk, from what a directory
// listing already holds.
func Created(info fs.FileInfo) time.Time {
	if d, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		return time.Unix(0, d.CreationTime.Nanoseconds())
	}
	return info.ModTime()
}

// MarkHidden gives a file or folder the hidden attribute. The tests use it
// to make what the scans must leave out.
func MarkHidden(path string) error {
	name, err := winPath(path)
	if err != nil {
		return err
	}
	attrs, err := windows.GetFileAttributes(name)
	if err != nil {
		return err
	}
	return windows.SetFileAttributes(name, attrs|windows.FILE_ATTRIBUTE_HIDDEN)
}

// Hidden reports whether a listing entry is hidden or a system file.
func Hidden(info fs.FileInfo) bool {
	if d, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		return d.FileAttributes&(windows.FILE_ATTRIBUTE_HIDDEN|windows.FILE_ATTRIBUTE_SYSTEM) != 0
	}
	return false
}

// ReadOnly reports whether a listing entry carries the read-only mark.
func ReadOnly(info fs.FileInfo) bool {
	if d, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		return d.FileAttributes&windows.FILE_ATTRIBUTE_READONLY != 0
	}
	return false
}

func (native) Places() ([]contracts.Place, error) {
	var out []contracts.Place
	for _, k := range []struct {
		id   *windows.KNOWNFOLDERID
		name string
	}{
		{windows.FOLDERID_Pictures, "Pictures"},
		{windows.FOLDERID_Downloads, "Downloads"},
		{windows.FOLDERID_Desktop, "Desktop"},
		{windows.FOLDERID_Documents, "Documents"},
	} {
		if p, err := windows.KnownFolderPath(k.id, 0); err == nil {
			if st, err := os.Stat(p); err == nil && st.IsDir() {
				out = append(out, contracts.Place{Kind: "known", Name: k.name, Path: p})
			}
		}
	}
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return out, err
	}
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) != 0 {
			letter := string(rune('A' + i))
			out = append(out, contracts.Place{Kind: "drive", Name: letter + ":", Path: letter + `:\`})
		}
	}
	return out, nil
}

// ReadOrigin reads the Zone.Identifier stream that browsers attach to a
// download. A file without one gives ok=false and no error, and so does a
// file on a drive that keeps no streams (FAT32, exFAT, some shares).
func (disk) ReadOrigin(_ context.Context, path string) (contracts.Origin, bool, error) {
	f, err := os.Open(path + ":Zone.Identifier")
	if err != nil {
		return contracts.Origin{}, false, originError(path, err)
	}
	defer f.Close()
	return readZone(f)
}

// originError is the error of a failed open of path's Zone.Identifier
// stream: nil when the file has no recorded origin, because it has no
// stream or its drive keeps none while the file itself is there.
func originError(path string, err error) error {
	if os.IsNotExist(err) {
		return nil
	}
	if noStreams(err) {
		if _, statErr := os.Stat(path); statErr == nil {
			return nil
		}
	}
	return err
}

// noStreams says whether an error is how Windows refuses a stream name on
// a drive that keeps no alternate data streams.
func noStreams(err error) bool {
	return errors.Is(err, windows.ERROR_INVALID_NAME) || errors.Is(err, windows.ERROR_NOT_SUPPORTED) ||
		errors.Is(err, windows.ERROR_INVALID_PARAMETER)
}

// Activity fills in what is cheap to ask: a full-screen program in front,
// idle time and battery. The card is GPUUsage's, the running programs
// RunningPrograms'.
func (native) Activity(ownPIDs []int) (contracts.Activity, error) {
	var a contracts.Activity
	a.FullScreenBusy = fullScreenBusy(ownPIDs)
	a.IdleFor = idleFor()
	a.OnBattery = onBattery()
	return a, nil
}

// The states of SHQueryUserNotificationState that mean a full-screen
// program, a game or a presentation is in front.
const (
	qunsBusy          = 2 // a full-screen program, borderless ones included
	qunsD3DFullScreen = 3 // a game in exclusive full-screen mode
	qunsPresentation  = 4
)

// fullScreenBusy asks the shell whether notifications would be held back
// for a full-screen program. A window of one of ownPIDs in front does not
// count: the app's own viewer must not pause the app.
func fullScreenBusy(ownPIDs []int) bool {
	var state uint32
	if r, _, _ := procNotificationState.Call(uintptr(unsafe.Pointer(&state))); r != 0 { // an HRESULT; 0 is S_OK
		return false
	}
	switch state {
	case qunsBusy, qunsD3DFullScreen, qunsPresentation:
	default:
		return false
	}
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(windows.GetForegroundWindow(), &pid); err == nil && slices.Contains(ownPIDs, int(pid)) {
		return false
	}
	return true
}

func idleFor() time.Duration {
	var last struct {
		size uint32
		tick uint32
	}
	last.size = uint32(unsafe.Sizeof(last))
	if r, _, _ := procGetLastInputInfo.Call(uintptr(unsafe.Pointer(&last))); r == 0 {
		return 0
	}
	now, _, _ := procGetTickCount.Call()
	return time.Duration(uint32(now)-last.tick) * time.Millisecond
}

func onBattery() bool {
	var power struct {
		acLine, batteryFlag, batteryPercent, systemStatus byte
		lifetime, fullLifetime                            uint32
	}
	if r, _, _ := procGetPowerStatus.Call(uintptr(unsafe.Pointer(&power))); r == 0 {
		return false
	}
	return power.acLine == 0
}

func (native) LowerPriority(pid int) error {
	h, err := windows.OpenProcess(windows.PROCESS_SET_INFORMATION, false, uint32(pid))
	if err != nil {
		return err
	}
	defer func() { _ = windows.CloseHandle(h) }()
	return windows.SetPriorityClass(h, windows.BELOW_NORMAL_PRIORITY_CLASS)
}

// HideConsole stops Windows from opening a console for a console program
// that a window program starts, such as the worker.
func (native) HideConsole(cmd *exec.Cmd) {
	const createNoWindow = 0x08000000
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}

func (native) DataDir() (string, error) {
	local, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil {
		return "", err
	}
	return filepath.Join(local, appFolder), nil
}

func (native) FreeSpace(path string) (int64, error) {
	p, err := winPath(path)
	if err != nil {
		return 0, err
	}
	var free, total, all uint64
	if err := windows.GetDiskFreeSpaceEx(p, &free, &total, &all); err != nil {
		return 0, err
	}
	return int64(min(free, 1<<62)), nil
}

// DriveSpace is the volume a path is on, with what GetDiskFreeSpaceEx says
// of it.
func (native) DriveSpace(path string) (contracts.DriveSpace, error) {
	p, err := winPath(path)
	if err != nil {
		return contracts.DriveSpace{}, err
	}
	root, err := volumeRoot(path)
	if err != nil {
		return contracts.DriveSpace{}, err
	}
	var free, total, all uint64
	if err := windows.GetDiskFreeSpaceEx(p, &free, &total, &all); err != nil {
		return contracts.DriveSpace{}, err
	}
	return contracts.DriveSpace{Root: root, Free: int64(min(free, 1<<62)), Total: int64(min(total, 1<<62))}, nil
}

// SystemVersion asks the kernel, which does not pretend to an older
// version as GetVersionEx does for a program without a manifest.
func (native) SystemVersion() (contracts.SystemVersion, error) {
	v := windows.RtlGetVersion()
	return contracts.SystemVersion{Major: int(v.MajorVersion), Minor: int(v.MinorVersion), Build: int(v.BuildNumber)}, nil
}

// DisplayLanguage is the first of the user's preferred display languages.
func (native) DisplayLanguage() string {
	langs, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err != nil || len(langs) == 0 {
		return ""
	}
	return langs[0]
}

// processMemoryCounters is PROCESS_MEMORY_COUNTERS.
type processMemoryCounters struct {
	cb                         uint32
	pageFaultCount             uint32
	peakWorkingSetSize         uintptr
	workingSetSize             uintptr
	quotaPeakPagedPoolUsage    uintptr
	quotaPagedPoolUsage        uintptr
	quotaPeakNonPagedPoolUsage uintptr
	quotaNonPagedPoolUsage     uintptr
	pagefileUsage              uintptr
	peakPagefileUsage          uintptr
}

// ProcessMemory reads the working set of a process and its peak.
func (native) ProcessMemory(pid int) (contracts.MemoryUse, error) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return contracts.MemoryUse{}, err
	}
	defer func() { _ = windows.CloseHandle(h) }()
	var pmc processMemoryCounters
	pmc.cb = uint32(unsafe.Sizeof(pmc))
	if r, _, err := procProcessMemoryInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&pmc)), uintptr(pmc.cb)); r == 0 {
		return contracts.MemoryUse{}, err
	}
	return contracts.MemoryUse{Now: int64(pmc.workingSetSize), Peak: int64(pmc.peakWorkingSetSize)}, nil
}

// ProcessReadBytes reads the bytes a process has read, from its I/O
// counters.
func (native) ProcessReadBytes(pid int) (int64, error) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return 0, err
	}
	defer func() { _ = windows.CloseHandle(h) }()
	var io windows.IO_COUNTERS
	if r, _, err := procProcessIoCounters.Call(uintptr(h), uintptr(unsafe.Pointer(&io))); r == 0 {
		return 0, err
	}
	return int64(io.ReadTransferCount), nil
}

// ProcessRunning opens the process and asks whether it has ended.
func (native) ProcessRunning(pid int) bool {
	if pid <= 0 {
		return false
	}
	h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return false
	}
	defer func() { _ = windows.CloseHandle(h) }()
	ev, err := windows.WaitForSingleObject(h, 0)
	return err == nil && ev == uint32(windows.WAIT_TIMEOUT)
}

func (native) DriveKind(path string) (string, error) {
	path = plainPath(path)
	vol := filepath.VolumeName(path)
	if strings.HasPrefix(vol, `\\`) {
		return "network", nil
	}
	if vol == "" {
		abs, err := filepath.Abs(path)
		if err != nil {
			return "", err
		}
		vol = filepath.VolumeName(abs)
	}
	root, err := windows.UTF16PtrFromString(vol + `\`)
	if err != nil {
		return "", err
	}
	switch windows.GetDriveType(root) {
	case windows.DRIVE_FIXED:
		return "fixed", nil
	case windows.DRIVE_REMOTE:
		return "network", nil
	default: // removable, optical, RAM disk, unknown: none may hold a library folder
		return "removable", nil
	}
}
