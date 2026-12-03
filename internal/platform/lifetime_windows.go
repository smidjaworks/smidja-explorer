//go:build windows

package platform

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
		job, err := windows.CreateJobObject(nil, nil)
		if err != nil {
			lifetime.err = err
			return
		}
		var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
		info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
		if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
			uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
			_ = windows.CloseHandle(job)
			lifetime.err = err
			return
		}
		lifetime.job = job
	})
	return lifetime.job, lifetime.err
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
