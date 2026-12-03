package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"reflib/internal/contracts"
	"reflib/internal/instance"
)

// startWait is how long rl waits for an app it started.
const startWait = 30 * time.Second

// startPoll is how often it tries the channel meanwhile.
const startPoll = 250 * time.Millisecond

// reach is how rl finds the app: the data folder it would use, its
// channel, and starting it.
type reach struct {
	dataDir func() (string, error)
	dial    func(name string) (io.ReadWriteCloser, error)
	start   func() error
	wait    time.Duration
	poll    time.Duration
}

// systemReach reaches the app as installed: REFLIB_DATA or the system's
// data folder, the bootstrap file in it, reflib.exe beside rl.exe.
func systemReach(plat contracts.Platform) reach {
	return reach{
		dataDir: func() (string, error) { return dataFolder(plat) },
		dial:    plat.DialLocal,
		start: func() error {
			exe, err := os.Executable()
			if err != nil {
				return err
			}
			return plat.StartApart(filepath.Join(filepath.Dir(exe), instance.Program), instance.TrayArg)
		},
		wait: startWait,
		poll: startPoll,
	}
}

// dataFolder is the data folder the app uses, found as the app finds it.
func dataFolder(plat contracts.Platform) (string, error) {
	dir := os.Getenv("REFLIB_DATA")
	if dir == "" {
		var err error
		if dir, err = plat.DataDir(); err != nil {
			return "", fmt.Errorf("find the data folder: %w", err)
		}
	} else if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	if data, err := os.ReadFile(filepath.Join(dir, instance.BootstrapName)); err == nil {
		return instance.FolderIn(data, dir), nil
	}
	return dir, nil // no bootstrap file: the default folder is the one
}

// connect opens the app's channel, starting the app in the tray when no
// copy runs and waiting for it.
func (r reach) connect() (io.ReadWriteCloser, error) {
	dir, err := r.dataDir()
	if err != nil {
		return nil, err
	}
	name := instance.PipeName(dir)
	conn, err := r.dial(name)
	if !errors.Is(err, contracts.ErrNoListener) {
		return conn, err
	}
	if err := r.start(); err != nil {
		return nil, fmt.Errorf("start reflib: %w", err)
	}
	for deadline := time.Now().Add(r.wait); time.Now().Before(deadline); time.Sleep(r.poll) {
		if conn, err = r.dial(name); !errors.Is(err, contracts.ErrNoListener) {
			return conn, err
		}
	}
	return nil, fmt.Errorf("reflib did not answer within %s", r.wait)
}
