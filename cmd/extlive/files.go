package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"reflib/internal/extensions/fixture"
)

// fixtureDir is the fixture's folder under -out, as cmd/fakesites has it.
const fixtureDir = "fixture"

// writeFile writes a file, making its folder.
func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// writePackage packs files into out's fixture, signed by a throwaway key,
// and adds the package's path as the sandbox sees it (at) to the fixture's
// vars.json under name; it returns the package's file name.
func writePackage(files map[string][]byte, out, at, name string) (string, error) {
	pkg, data, err := fixture.Pack(files)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(out, fixtureDir)
	if err := writeFile(filepath.Join(dir, pkg), data); err != nil {
		return "", err
	}
	return pkg, addVars(dir, map[string]string{name: fixture.JoinAt(at, pkg)})
}

// addVars puts values into the fixture's vars.json, beside those another
// tool wrote before (cmd/fakesites livecheck).
func addVars(dir string, add map[string]string) error {
	path := filepath.Join(dir, fixture.VarsFile)
	old, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	data, err := fixture.AddVars(old, add)
	if err != nil {
		return err
	}
	return writeFile(path, data)
}

// program is a program handed in as <system>=<path>: read whole, with the
// name of its file, which is what the package calls it. A path with no
// folder is a name looked up on PATH ("node").
type program struct {
	system string
	name   string
	data   []byte
}

func readProgram(flag string) (program, error) {
	system, path, ok := strings.Cut(flag, "=")
	if !ok || system == "" || path == "" {
		return program{}, fmt.Errorf("%q is not <system>=<path>", flag)
	}
	if !strings.ContainsAny(path, `/\`) {
		found, err := exec.LookPath(path)
		if err != nil {
			return program{}, err
		}
		path = found
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return program{}, err
	}
	return program{system: system, name: filepath.Base(path), data: data}, nil
}
