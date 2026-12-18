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

// startWait is how long smidja waits for an app it started.
const startWait = 30 * time.Second

// startPoll is how often it tries the channel meanwhile.
const startPoll = 250 * time.Millisecond

// reach is how smidja finds the app: the data folder it would use, its
// channel, and starting it.
type reach struct {
	dataDir func() (string, error)
	dial    func(name string) (io.ReadWriteCloser, error)
	start   func() error
	wait    time.Duration
	poll    time.Duration
	// call is the ID of the extension's call smidja runs in (SMIDJA_CALL),
	// handed on with each request; "" outside one.
	call string
}

// system is what smidja asks of the system: the data folder, the app's
// channel, and starting the app apart from itself.
type system interface {
	contracts.Storage
	contracts.LocalChannel
	contracts.Processes
}

// systemReach reaches the app as installed: REFLIB_DATA or the system's
// data folder, the bootstrap file in it, smidja-explorer.exe beside smidja.exe;
// SMIDJA_CALL when an extension's tool runs smidja during a call.
func systemReach(plat system) reach {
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
		call: os.Getenv(instance.CallEnv),
	}
}

// dataFolder is the data folder the app uses, found as the app finds it.
func dataFolder(plat contracts.Storage) (string, error) {
	f, err := instance.FindFolders(plat.DataDir, os.ReadFile)
	return f.Data, err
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
		return nil, fmt.Errorf("start smidja explorer: %w", err)
	}
	for deadline := time.Now().Add(r.wait); time.Now().Before(deadline); time.Sleep(r.poll) {
		if conn, err = r.dial(name); !errors.Is(err, contracts.ErrNoListener) {
			return conn, err
		}
	}
	return nil, fmt.Errorf("smidja explorer did not answer within %s", r.wait)
}
