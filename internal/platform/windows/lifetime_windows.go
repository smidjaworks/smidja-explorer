//go:build windows

package windows

import (
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// lifetime is the app's job object: every child bound to it is ended by
// Windows when the app's last handle to it closes, which happens when the
// app exits for any reason, a crash or a kill included.
var lifetime struct {
	once sync.Once
	job  windows.Handle
	err  error
}

// lifetimeJob makes the job object once, set to kill its processes when it
// closes; its handle is never closed by the app.
func lifetimeJob() (windows.Handle, error) {
	lifetime.once.Do(func() {
		lifetime.job, lifetime.err = newJob(0, 0)
	})
	return lifetime.job, lifetime.err
}

// newJob makes a job object that kills its processes when its last handle
// closes: the app's, closed by Windows however the app ends. memory caps
// the bytes its processes hold together and processes how many run at
// once; 0 sets no cap.
func newJob(memory uint64, processes int) (windows.Handle, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, err
	}
	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if memory > 0 {
		info.BasicLimitInformation.LimitFlags |= windows.JOB_OBJECT_LIMIT_JOB_MEMORY
		info.JobMemoryLimit = uintptr(memory)
	}
	if processes > 0 {
		info.BasicLimitInformation.LimitFlags |= windows.JOB_OBJECT_LIMIT_ACTIVE_PROCESS
		info.BasicLimitInformation.ActiveProcessLimit = uint32(processes)
	}
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		_ = windows.CloseHandle(job)
		return 0, err
	}
	return job, nil
}

// BindLifetime puts the child in the app's job object, so it dies with the
// app (the worker, llama-server).
func (native) BindLifetime(pid int) error {
	job, err := lifetimeJob()
	if err != nil {
		return err
	}
	h, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		return err
	}
	defer func() { _ = windows.CloseHandle(h) }()
	return windows.AssignProcessToJobObject(job, h)
}
