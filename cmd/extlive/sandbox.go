package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"reflib/internal/extensions/fixture"
)

// stay is how long copy and run stay once their work is done: a check's
// start step fails a program that is gone within its first second.
const stay = 3 * time.Second

// copyThenStay copies the folder from into to, then stays.
func copyThenStay(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: extlive copy <from> <to>")
	}
	if _, err := copyTree(args[0], args[1]); err != nil {
		return err
	}
	time.Sleep(stay)
	return nil
}

// copyTree copies every file of the folder from into to, made with every
// folder of it, and says how many files it copied.
func copyTree(from, to string) (int, error) {
	files, err := fixture.ReadTree(os.DirFS(from))
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(to, 0o755); err != nil {
		return 0, err
	}
	for name, data := range files {
		if err := writeFile(filepath.Join(to, filepath.FromSlash(name)), data); err != nil {
			return 0, err
		}
	}
	return len(files), nil
}

// runThenStay runs a program with its arguments to its end, what it
// writes going where this program's goes, then stays; the program's
// failure is this one's.
func runThenStay(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: extlive run <program> [arguments]")
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}
	time.Sleep(stay)
	return nil
}
