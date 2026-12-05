package windows

import (
	"errors"
	"slices"
	"strings"
	"unsafe"

	"reflib/internal/platform/anyos"

	"golang.org/x/sys/windows"
)

// process is one entry of the system's list of processes.
type process struct {
	pid, parent int
	name        string
}

// processes lists the processes running now, from a snapshot of the system.
func processes() ([]process, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer func() { _ = windows.CloseHandle(snap) }()
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	var out []process
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		out = append(out, process{pid: int(e.ProcessID), parent: int(e.ParentProcessID), name: windows.UTF16ToString(e.ExeFile[:])})
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return out, err
	}
	return out, nil
}

// ChildProcesses follows the parents the system records down from pid. A
// process older than the one it names as parent is left out: its parent
// ended, and pid is a later process given the same number.
func (native) ChildProcesses(pid int) ([]int, error) {
	list, err := processes()
	if err != nil {
		return nil, err
	}
	children := map[int][]int{}
	for _, p := range list {
		if p.pid != p.parent && !olderThan(p.pid, p.parent) {
			children[p.parent] = append(children[p.parent], p.pid)
		}
	}
	return anyos.Descendants(pid, children), nil
}

// olderThan says whether process a started before process b. Either one
// that cannot be asked counts as not older.
func olderThan(a, b int) bool {
	ta, okA := started(a)
	tb, okB := started(b)
	return okA && okB && ta < tb
}

// started is when a process started, in the system's file time.
func started(pid int) (int64, bool) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return 0, false
	}
	defer func() { _ = windows.CloseHandle(h) }()
	var created, exited, kernel, user windows.Filetime
	if windows.GetProcessTimes(h, &created, &exited, &kernel, &user) != nil {
		return 0, false
	}
	return created.Nanoseconds(), true
}

// RunningPrograms lists the file names of the running programs, in lower
// case, each once.
func (native) RunningPrograms() ([]string, error) {
	list, err := processes()
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range list {
		if name := strings.ToLower(p.name); name != "" && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out, nil
}
