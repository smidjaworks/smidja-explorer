// Command livecheck runs a live check of the built app inside a throwaway
// sandbox, so the app never takes the owner's screen, keyboard or folders
// (ADR 0073):
//
//	livecheck -check smoke [-record] [-keep] [-net] [-sandbox windows-sandbox]
//	          [-app bin/portable/smidja-explorer] [-library bin/livecheck/library]
//	          [-out bin/livecheck/<check>-<time>] [-timeout 10m] [-fixture <folder>]
//
// The check is build/livecheck/checks/<name>.json. -fixture gives the
// folder a check's serve steps serve and whose vars.json fills its ${name}s
// (the market check's is written by cmd/marketsync -livecheck). The results folder gets
// the plan, every step's result, the screenshots, the app's logs and, with
// -record, check.mkv. The exit code is 0 when every step passed, 1 when one
// failed and 2 when the run could not be made.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"reflib/internal/livecheck"
	"reflib/internal/livecheck/winsandbox"
)

// sandboxes are the sandboxes by the name -sandbox picks, each with its
// driver's folder under build/livecheck. Another system adds a row.
var sandboxes = map[string]struct {
	make   func() livecheck.Sandbox
	driver string
}{
	winsandbox.Name: {func() livecheck.Sandbox { return winsandbox.Sandbox{} }, "windows"},
}

type options struct {
	check, sandbox, app, library, out string
	fixture                           string
	record, keep, net                 bool
	timeout                           time.Duration
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ok, err := run(ctx, os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "livecheck:", err)
		os.Exit(2)
	}
	if !ok {
		os.Exit(1)
	}
}

func parse(args []string) (options, error) {
	var o options
	fs := flag.NewFlagSet("livecheck", flag.ContinueOnError)
	fs.StringVar(&o.check, "check", "", "the check, a file name in build/livecheck/checks without .json (required)")
	fs.StringVar(&o.sandbox, "sandbox", winsandbox.Name, "the sandbox: "+strings.Join(names(), ", "))
	fs.StringVar(&o.app, "app", filepath.Join("bin", "portable", "smidja-explorer"), "the built app's folder")
	fs.StringVar(&o.library, "library", filepath.Join("bin", "livecheck", "library"), "the pictures the app is opened on")
	fs.StringVar(&o.fixture, "fixture", "", "the folder the check is run against: its serve steps' folders and vars.json")
	fs.StringVar(&o.out, "out", "", "the results folder; bin/livecheck/<check>-<time> if empty")
	fs.BoolVar(&o.record, "record", false, "record a video of the screen (needs ffmpeg on PATH)")
	fs.BoolVar(&o.keep, "keep", false, "leave the sandbox open after the check")
	fs.BoolVar(&o.net, "net", false, "let the sandbox reach the network")
	fs.DurationVar(&o.timeout, "timeout", 10*time.Minute, "how long the whole check may take")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if o.check == "" {
		return o, errors.New("-check is required")
	}
	if _, ok := sandboxes[o.sandbox]; !ok {
		return o, fmt.Errorf("unknown sandbox %q: one of %s", o.sandbox, strings.Join(names(), ", "))
	}
	if o.out == "" {
		o.out = filepath.Join("bin", "livecheck", o.check+"-"+time.Now().Format("20060102-150405"))
	}
	return o, nil
}

func names() []string {
	var out []string
	for n := range sandboxes {
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}

func run(ctx context.Context, args []string) (bool, error) {
	o, err := parse(args)
	if err != nil {
		return false, err
	}
	check, err := readCheck(o.check)
	if err != nil {
		return false, err
	}
	setup, err := makeSetup(o)
	if err != nil {
		return false, err
	}
	if check, err = withFixture(check, o, &setup); err != nil {
		return false, err
	}
	sb := sandboxes[o.sandbox]
	fmt.Printf("livecheck: %s in %s, results in %s\n", check.Name, sb.make().Name(), setup.Results.Host)
	res, err := livecheck.Run(ctx, sb.make(), livecheck.Options{
		Check: check, Setup: setup, Record: o.record, Keep: o.keep, Timeout: o.timeout,
	})
	if err != nil {
		return false, err
	}
	report(res, len(check.Steps))
	return res.OK(len(check.Steps)), nil
}

func readCheck(name string) (livecheck.Check, error) {
	data, err := os.ReadFile(filepath.Join("build", "livecheck", "checks", name+".json"))
	if err != nil {
		return livecheck.Check{}, err
	}
	return livecheck.ParseCheck(data)
}

// withFixture mounts the fixture and fills the check's values from it.
func withFixture(c livecheck.Check, o options, s *livecheck.Setup) (livecheck.Check, error) {
	if o.fixture == "" {
		if c.NeedsFixture() {
			return c, fmt.Errorf("check %s needs a fixture: -fixture <folder>", c.Name)
		}
		return c, nil
	}
	abs, err := existingFolder(o.fixture)
	if err != nil {
		return c, err
	}
	vars, err := livecheck.ReadVars(abs)
	if err != nil {
		return c, err
	}
	s.Fixture = livecheck.Mount{Host: abs}
	return c.With(vars)
}

func makeSetup(o options) (livecheck.Setup, error) {
	s := livecheck.Setup{Network: o.net}
	folders := []struct {
		m    *livecheck.Mount
		path string
	}{
		{&s.App, o.app},
		{&s.Driver, filepath.Join("build", "livecheck", sandboxes[o.sandbox].driver)},
		{&s.Library, o.library},
	}
	for _, f := range folders {
		abs, err := existingFolder(f.path)
		if err != nil {
			return s, err
		}
		f.m.Host = abs
	}
	out, err := filepath.Abs(o.out)
	if err != nil {
		return s, err
	}
	s.Results = livecheck.Mount{Host: out, Write: true}
	if o.record {
		ffmpeg, err := exec.LookPath("ffmpeg")
		if err != nil {
			return s, errors.New("-record needs ffmpeg on PATH (winget install Gyan.FFmpeg)")
		}
		s.Recorder = livecheck.Mount{Host: filepath.Dir(ffmpeg)}
	}
	return s, nil
}

func existingFolder(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("%s is not a folder: build it first (wails3 task livecheck does)", abs)
	}
	return abs, nil
}

func report(res livecheck.Result, planned int) {
	for _, s := range res.Steps {
		mark := "ok  "
		if !s.OK {
			mark = "FAIL"
		}
		line := fmt.Sprintf("  %s %2d %s (%d ms)", mark, s.Step, s.Label, s.Ms)
		if s.Error != "" {
			line += ": " + s.Error
		}
		fmt.Println(line)
	}
	if res.Done.Error != "" {
		fmt.Println("  driver:", res.Done.Error)
	}
	if len(res.Steps) < planned {
		fmt.Printf("  %d of %d steps were not taken\n", planned-len(res.Steps), planned)
	}
	if res.Done.Video != "" {
		fmt.Println("  video:", filepath.Join(res.Folder, res.Done.Video))
	}
	fmt.Println("  results:", res.Folder)
}
