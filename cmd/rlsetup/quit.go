package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"time"

	"reflib/internal/contracts"
	"reflib/internal/instance"
)

// sleep waits between two looks at the app's process; tests replace it.
var sleep = time.Sleep

// dial opens the app's pipe for the data folder; nil, nil when no copy
// serves it.
func (e env) dial() (io.ReadWriteCloser, error) {
	f, err := e.folders()
	if err != nil {
		return nil, err
	}
	conn, err := e.plat.DialLocal(instance.PipeName(f.Data))
	if errors.Is(err, contracts.ErrNoListener) {
		return nil, nil
	}
	return conn, err
}

// running exits 0 when a copy of the app serves the data folder's pipe.
func (e env) running(args []string) int {
	if len(args) != 0 {
		return e.wrongUse()
	}
	conn, err := e.dial()
	if err != nil || conn == nil {
		return exitFailed
	}
	_ = conn.Close()
	_, _ = fmt.Fprintln(e.out, "running")
	return exitOK
}

// quit asks the running copy to quit and waits until its process ends.
func (e env) quit(args []string) int {
	if len(args) != 0 {
		return e.wrongUse()
	}
	conn, err := e.dial()
	if err != nil {
		return e.fail(err)
	}
	if conn == nil {
		_, _ = fmt.Fprintln(e.out, "not running")
		return exitOK
	}
	pid, err := askQuit(conn)
	if err != nil {
		return e.fail(err)
	}
	if !e.ended(pid) {
		return e.fail(fmt.Errorf("the app (process %d) did not end within %s", pid, e.wait))
	}
	_, _ = fmt.Fprintln(e.out, "quit")
	return exitOK
}

// askQuit sends the quit hello and reads the app's process from the
// answer.
func askQuit(conn io.ReadWriteCloser) (int, error) {
	defer conn.Close()
	if err := instance.WriteLine(conn, instance.Hello{Mode: instance.ModeQuit}); err != nil {
		return 0, fmt.Errorf("ask the app to quit: %w", err)
	}
	var ans instance.Answer
	if err := instance.ReadLine(bufio.NewReader(conn), &ans); err != nil {
		return 0, fmt.Errorf("the app's answer: %w", err)
	}
	if !ans.OK || ans.PID <= 0 {
		return 0, fmt.Errorf("the app refused to quit (%q): a version before quitting over its pipe; quit it from the tray", ans.Code)
	}
	return ans.PID, nil
}

// ended waits for the process to end, at most e.wait.
func (e env) ended(pid int) bool {
	deadline := e.now().Add(e.wait)
	for e.plat.ProcessRunning(pid) {
		if !e.now().Before(deadline) {
			return false
		}
		sleep(e.poll)
	}
	return true
}
