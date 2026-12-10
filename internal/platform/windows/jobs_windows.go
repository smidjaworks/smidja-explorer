//go:build windows

package windows

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"unsafe"

	"reflib/internal/contracts"

	"golang.org/x/sys/windows"
)

// StartInJob starts the program suspended, puts it in a job object of its
// own with the caps asked for, and only then lets it run: nothing it starts
// can escape the job. The job kills what is left in it when its handle
// closes, at Stop, when the program exits, or when the app ends.
func (n native) StartInJob(s contracts.JobStart) (contracts.JobProcess, error) {
	job, err := newJob(s.MemoryBytes, s.Processes)
	if err != nil {
		return nil, fmt.Errorf("job for %s: %w", s.Path, err)
	}
	cmd := n.jobCommand(s)
	if err := cmd.Start(); err != nil {
		_ = windows.CloseHandle(job)
		return nil, err
	}
	p := &jobProcess{cmd: cmd, job: job, done: make(chan struct{})}
	if err := p.enter(); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		p.end()
		p.closeProcess()
		return nil, fmt.Errorf("job for %s: %w", s.Path, err)
	}
	go p.wait()
	return p, nil
}

// jobCommand is the command of s, windowless and suspended.
func (n native) jobCommand(s contracts.JobStart) *exec.Cmd {
	cmd := exec.Command(s.Path, s.Args...)
	cmd.Dir = s.Dir
	cmd.Env = append(os.Environ(), s.Env...)
	cmd.Stdout, cmd.Stderr = s.Out, s.Out
	cmd.SysProcAttr = n.WindowlessChild()
	cmd.SysProcAttr.CreationFlags |= windows.CREATE_SUSPENDED
	return cmd
}

// jobProcess is a program in a job of its own.
type jobProcess struct {
	cmd     *exec.Cmd
	job     windows.Handle
	process windows.Handle // kept open to wait on, while the program runs
	ended   sync.Once
	done    chan struct{}
	err     error
}

// enter puts the suspended program in the job and lets it run.
func (p *jobProcess) enter() error {
	pid := uint32(p.cmd.Process.Pid)
	h, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, pid)
	if err != nil {
		return err
	}
	p.process = h
	if err := windows.AssignProcessToJobObject(p.job, h); err != nil {
		return err
	}
	return resumeThreads(pid)
}

// wait waits for the program, then ends the job so nothing it started
// stays behind, then collects its exit and the last of its output.
func (p *jobProcess) wait() {
	_, _ = windows.WaitForSingleObject(p.process, windows.INFINITE)
	p.closeProcess()
	p.end()
	p.err = p.cmd.Wait()
	close(p.done)
}

// end ends the job's processes and lets go of its handle, once.
func (p *jobProcess) end() {
	p.ended.Do(func() {
		_ = windows.TerminateJobObject(p.job, 1)
		_ = windows.CloseHandle(p.job)
	})
}

// closeProcess lets go of the handle waited on, once nothing waits on it.
func (p *jobProcess) closeProcess() {
	if p.process != 0 {
		_ = windows.CloseHandle(p.process)
	}
}

func (p *jobProcess) PID() int              { return p.cmd.Process.Pid }
func (p *jobProcess) Done() <-chan struct{} { return p.done }
func (p *jobProcess) Err() error            { return p.err }

// Stop ends the job; the waiting goroutine sees the program go and closes
// Done.
func (p *jobProcess) Stop() { p.end() }

// resumeThreads lets every thread of a process started suspended run: a
// new process has one, which exec does not hand back.
func resumeThreads(pid uint32) error {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPTHREAD, 0)
	if err != nil {
		return err
	}
	defer func() { _ = windows.CloseHandle(snap) }()
	entry := windows.ThreadEntry32{Size: uint32(unsafe.Sizeof(windows.ThreadEntry32{}))}
	resumed := 0
	for err = windows.Thread32First(snap, &entry); err == nil; err = windows.Thread32Next(snap, &entry) {
		if entry.OwnerProcessID != pid {
			continue
		}
		if resumeThread(entry.ThreadID) == nil {
			resumed++
		}
	}
	if resumed == 0 {
		return errors.New("no thread of the program to resume")
	}
	return nil
}

func resumeThread(id uint32) error {
	h, err := windows.OpenThread(windows.THREAD_SUSPEND_RESUME, false, id)
	if err != nil {
		return err
	}
	defer func() { _ = windows.CloseHandle(h) }()
	_, err = windows.ResumeThread(h)
	return err
}
