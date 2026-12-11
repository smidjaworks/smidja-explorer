// Command measure runs the phase 0 targets (docs/measured-targets.md) against a library
// folder, headless: the app's own core, stores, scans, backlog, routes and
// worker (bin/smidja-worker.exe), with no window, on a data folder of its own.
//
//	measure -lib <folder> -data <folder> [-kills 2] [-screen 60] [-samples 20]
//	        [-worker bin/smidja-worker.exe] [-out result.json] [-timeout 90m]
//
// -lib is the library to measure, as cmd/synthlib writes it; it is only
// read. -data is where each run makes a new folder, run-<date>-<n>, for its
// databases, its log and its result; nothing there is reused or removed.
// The run marks -lib as a library folder, times its walk, the thumbnails
// of a first screen, the backlog through the real worker while it kills
// the worker -kills times, checks that every image then has its thumbnail
// or a recorded failure, and times the queries of browsing. It prints a
// table of target, measured and verdict, writes it as JSON, and exits 2
// when a target failed.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"time"

	"reflib/internal/platform"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	err := run(ctx, os.Args[1:])
	switch {
	case errors.Is(err, errTargets):
		fmt.Fprintln(os.Stderr, "measure:", err)
		os.Exit(2)
	case err != nil:
		fmt.Fprintln(os.Stderr, "measure:", err)
		os.Exit(1)
	}
}

// errTargets says the run finished and a target failed.
var errTargets = errors.New("a target was not met")

// options is what the command line says.
type options struct {
	lib, data, out, worker string
	kills, screen, samples int
	timeout                time.Duration
}

func parse(args []string) (options, error) {
	var o options
	fs := flag.NewFlagSet("measure", flag.ContinueOnError)
	fs.StringVar(&o.lib, "lib", "", "the library folder to measure (required); only read")
	fs.StringVar(&o.data, "data", "", "the folder each run makes its own data folder in (required)")
	fs.StringVar(&o.out, "out", "", "the JSON result; default measure.json in the run's folder")
	fs.StringVar(&o.worker, "worker", "", "the worker; default the one beside this program or in bin/")
	fs.IntVar(&o.kills, "kills", 2, "how often the worker is killed during the backlog")
	fs.IntVar(&o.screen, "screen", 60, "thumbnails on a first screen")
	fs.IntVar(&o.samples, "samples", 20, "single thumbnails timed, idle and under the backlog")
	fs.DurationVar(&o.timeout, "timeout", 90*time.Minute, "the longest the backlog may take")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if o.lib == "" || o.data == "" {
		return o, errors.New("-lib and -data are required")
	}
	if o.kills < 0 || o.screen < 1 || o.samples < 1 {
		return o, errors.New("-kills must be 0 or more, -screen and -samples above 0")
	}
	var err error
	if o.lib, err = filepath.Abs(o.lib); err != nil {
		return o, err
	}
	return o, nil
}

func run(ctx context.Context, args []string) error {
	o, err := parse(args)
	if err != nil {
		return err
	}
	if o.worker != "" {
		abs, err := filepath.Abs(o.worker)
		if err != nil {
			return err
		}
		if err := os.Setenv("REFLIB_WORKER", abs); err != nil {
			return err
		}
	}
	dir, err := runFolder(o.data)
	if err != nil {
		return err
	}
	if o.out == "" {
		o.out = filepath.Join(dir, "measure.json")
	}
	fmt.Printf("measure: %s, data folder %s\n", o.lib, dir)
	return measureIn(ctx, o, dir)
}

// runFolder makes a new folder for this run's data under base.
func runFolder(base string) (string, error) {
	if err := os.MkdirAll(base, 0o755); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(base, "run-"+time.Now().Format("20060102-150405")+"-")
	if err != nil {
		return "", err
	}
	return filepath.Abs(dir)
}

// measureIn runs every step on the data folder dir and writes the report.
func measureIn(ctx context.Context, o options, dir string) error {
	logs, err := os.Create(filepath.Join(dir, "measure.log"))
	if err != nil {
		return err
	}
	defer logs.Close()
	log.SetOutput(logs)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	h, err := open(ctx, dir, platform.New(), logs)
	if err != nil {
		return err
	}
	rep := newReport()
	rep.Library, rep.DataDir, rep.CPUs = o.lib, dir, runtime.NumCPU()
	m := &measurer{h: h, rep: rep, o: o, dir: dir}
	err = m.all(ctx)
	h.close()
	if rep.Images > 0 {
		m.sizes() // after close, so the write-ahead logs are folded in
	}
	rep.Print(os.Stdout)
	if serr := rep.Save(o.out); serr != nil && err == nil {
		err = serr
	}
	fmt.Printf("\nmeasure: result in %s, log in %s\n", o.out, logs.Name())
	if err == nil && !rep.Passed() {
		err = errTargets
	}
	return err
}
