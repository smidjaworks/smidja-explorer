// Command dockertest runs the Go tests in a Linux container, so this
// computer's antivirus sees none of the files, the renames and the loopback
// connections they make, and those that hold only on Windows here (ADR 0086):
//
//	dockertest linux [go test's flags and packages]    in the container; -short ./... when none is given
//	dockertest windows [go test's flags]               the Windows group, on this computer
//
// The container is build/tests/Dockerfile (image.go), one run is a fresh one
// with the working tree streamed in (run.go), and the Windows group is the
// tests that call testkit.Windows with the packages that are Windows' own
// (windows.go). SMIDJA_TEST_CPUS is how many processors a container may use.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	err := run(ctx, os.Args[1:])
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, "dockertest:", err)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() > 0 {
		os.Exit(exit.ExitCode())
	}
	os.Exit(1)
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New("which tests: linux or windows")
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	switch part, rest := args[0], args[1:]; part {
	case "linux":
		return inBox(ctx, root, goCommand(rest))
	case "windows":
		return onWindows(ctx, root, rest)
	default:
		return fmt.Errorf("no tests are called %q: linux or windows", part)
	}
}

// goCommand is go test with what was asked, or the short run of everything.
func goCommand(args []string) []string {
	if len(args) == 0 {
		args = []string{"-short", "./..."}
	}
	return append([]string{"go", "test", "-vet=off"}, args...) // vet runs on this computer, over Windows' files too
}
