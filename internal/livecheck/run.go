package livecheck

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Mount is a folder of the host the sandbox sees. Only Write may be changed
// from inside.
type Mount struct {
	Host  string
	Write bool
}

// Setup is what a Sandbox is started with: the folders it maps, each by
// what it is for, and whether it may reach the network. Each system puts
// the folders at its own paths; its driver knows them.
type Setup struct {
	// App holds the built app (the portable folder).
	App Mount
	// Driver holds this system's driver, the scripts that run the plan.
	Driver Mount
	// Library is the pictures the app is opened on.
	Library Mount
	// Recorder holds the screen recorder; empty when nothing is recorded.
	Recorder Mount
	// Results is where the plan is and where the driver writes; the only
	// mount that may be written.
	Results Mount
	// Fixture is what the check is run against beside the library (a
	// marketplace's lists for its serve steps); empty when it needs none.
	Fixture Mount
	Network bool
}

// Sandbox is one system's throwaway machine: started with the folders of a
// Setup, it runs the driver, which reads the plan and writes the results.
type Sandbox interface {
	// Name is the name -sandbox picks it by.
	Name() string
	// Start starts the sandbox and returns once it is starting.
	Start(ctx context.Context, s Setup) error
	// Stop closes the sandbox if it is still open.
	Stop() error
}

// Options is one run.
type Options struct {
	Check   Check
	Setup   Setup
	Record  bool
	Keep    bool
	Timeout time.Duration
	// Poll is how often the results folder is looked at; a second if zero.
	Poll time.Duration
}

// ErrTimedOut is returned when the driver wrote no done.json in time.
var ErrTimedOut = errors.New("the driver did not finish in time")

// Run writes the plan into the results folder, starts the sandbox, waits for
// the driver's done.json and reads the results. The sandbox is stopped at
// the end unless the run keeps it.
func Run(ctx context.Context, sb Sandbox, o Options) (Result, error) {
	res := Result{Folder: o.Setup.Results.Host}
	if err := writePlan(o); err != nil {
		return res, err
	}
	if err := sb.Start(ctx, o.Setup); err != nil {
		return res, fmt.Errorf("starting %s: %w", sb.Name(), err)
	}
	waitErr := waitDone(ctx, o)
	if !o.Keep || waitErr != nil {
		if err := sb.Stop(); err != nil && waitErr == nil {
			waitErr = fmt.Errorf("stopping %s: %w", sb.Name(), err)
		}
	}
	if waitErr != nil {
		return res, waitErr
	}
	return readResult(res)
}

func writePlan(o Options) error {
	if !o.Setup.Results.Write {
		return errors.New("the results folder must be writable")
	}
	if err := os.MkdirAll(o.Setup.Results.Host, 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(o.Setup.Results.Host, DoneFile)); err == nil {
		return fmt.Errorf("%s already holds a finished run", o.Setup.Results.Host)
	}
	data, err := PlanOf(o.Check, o.Record, o.Keep).Encode()
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(o.Setup.Results.Host, PlanFile), data, 0o644)
}

func waitDone(ctx context.Context, o Options) error {
	poll := o.Poll
	if poll <= 0 {
		poll = time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, o.Timeout)
	defer cancel()
	done := filepath.Join(o.Setup.Results.Host, DoneFile)
	tick := time.NewTicker(poll)
	defer tick.Stop()
	for {
		if _, err := os.Stat(done); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return ErrTimedOut
			}
			return ctx.Err()
		case <-tick.C:
		}
	}
}

func readResult(res Result) (Result, error) {
	data, err := os.ReadFile(filepath.Join(res.Folder, DoneFile))
	if err != nil {
		return res, err
	}
	if res.Done, err = ParseDone(data); err != nil {
		return res, err
	}
	data, err = os.ReadFile(filepath.Join(res.Folder, StepsFile))
	if errors.Is(err, os.ErrNotExist) {
		return res, nil
	}
	if err != nil {
		return res, err
	}
	res.Steps, err = ParseSteps(data)
	return res, err
}
