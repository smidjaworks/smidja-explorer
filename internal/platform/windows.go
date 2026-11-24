//go:build windows

package platform

import (
	"bufio"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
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
	user32               = windows.NewLazySystemDLL("user32.dll")
	kernel32             = windows.NewLazySystemDLL("kernel32.dll")
	procGetLastInputInfo = user32.NewProc("GetLastInputInfo")
	procGetTickCount     = kernel32.NewProc("GetTickCount")
	procGetPowerStatus   = kernel32.NewProc("GetSystemPowerStatus")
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
	name, err := windows.UTF16PtrFromString(path)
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
// download. A file without one gives ok=false and no error.
func (native) ReadOrigin(path string) (contracts.Origin, bool, error) {
	f, err := os.Open(path + ":Zone.Identifier")
	if err != nil {
		if os.IsNotExist(err) {
			return contracts.Origin{}, false, nil
		}
		return contracts.Origin{}, false, err
	}
	defer f.Close()
	var o contracts.Origin
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		key, value, found := strings.Cut(strings.TrimSpace(sc.Text()), "=")
		if !found {
			continue
		}
		switch strings.ToLower(key) {
		case "hosturl":
			o.HostURL = value
		case "referrerurl":
			o.ReferrerURL = value
		}
	}
	return o, o.HostURL != "" || o.ReferrerURL != "", sc.Err()
}

// Activity fills in what is cheap to ask: idle time and battery. Full-screen
// programs, listed programs and GPU and CPU use by other processes are phase
// 0 checks and report "unknown" until then.
func (native) Activity([]int) (contracts.Activity, error) {
	a := contracts.Activity{GPUUtil: -1, GPUMemFreeMB: -1}

	var last struct {
		size uint32
		tick uint32
	}
	last.size = uint32(unsafe.Sizeof(last))
	if r, _, _ := procGetLastInputInfo.Call(uintptr(unsafe.Pointer(&last))); r != 0 {
		now, _, _ := procGetTickCount.Call()
		a.IdleFor = time.Duration(uint32(now)-last.tick) * time.Millisecond
	}

	var power struct {
		acLine, batteryFlag, batteryPercent, systemStatus byte
		lifetime, fullLifetime                            uint32
	}
	if r, _, _ := procGetPowerStatus.Call(uintptr(unsafe.Pointer(&power))); r != 0 {
		a.OnBattery = power.acLine == 0
	}
	return a, nil
}

func (native) LowerPriority(pid int) error {
	h, err := windows.OpenProcess(windows.PROCESS_SET_INFORMATION, false, uint32(pid))
	if err != nil {
		return err
	}
	defer func() { _ = windows.CloseHandle(h) }()
	return windows.SetPriorityClass(h, windows.BELOW_NORMAL_PRIORITY_CLASS)
}

func (native) FileIcon(string, int) ([]byte, error) { return nil, ErrNotImplemented }

func (native) CreatedTime(path string) (time.Time, error) {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}, err
	}
	return Created(info), nil
}

func (native) RevealInFileManager(path string) error {
	// The path is quoted by hand: Go quotes an argument only when it holds a
	// space, and Explorer splits an unquoted one at a comma. Explorer returns
	// a non-zero exit code even when it worked, so only a failure to start it
	// counts.
	cmd := exec.Command("explorer.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + filepath.Clean(path) + `"`}
	return cmd.Start()
}

// Open hands the file to the shell with its default verb. The file is looked
// for first, so a path that is gone is an error here and never a dialog of
// the shell's.
func (native) Open(path string) error {
	path = filepath.Clean(path)
	if _, err := os.Stat(path); err != nil {
		return err
	}
	file, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	dir, err := windows.UTF16PtrFromString(filepath.Dir(path))
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, nil, file, nil, dir, windows.SW_SHOWNORMAL)
}

func (native) DataDir() (string, error) {
	local, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil {
		return "", err
	}
	return filepath.Join(local, appFolder), nil
}

func (native) DriveKind(path string) (string, error) {
	// The long-path forms: \\?\UNC\host\share is a share, \\?\C:\ is a drive.
	if rest, ok := strings.CutPrefix(path, `\\?\UNC\`); ok {
		path = `\\` + rest
	} else if rest, ok := strings.CutPrefix(path, `\\?\`); ok {
		path = rest
	}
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

func (native) BindLifetime(int) error { return ErrNotImplemented }
