// Package fixture is what a live check's fixture of an extension is made
// with (ADR 0073; steps 2.7, 3.5 and 4.7 of
// docs/design/extensions-implementation.md): Windows Sandbox runs neither
// Docker nor a runtime of its own, so an extension is packed for it as an
// exe extension, its tool the program the task built or brought, and
// signed by a key made for the run. It is pure: bytes and an fs.FS in,
// bytes out; the tools that write the fixtures (cmd/fakesites,
// cmd/extlive) read and write the files.
//
//	fixture.go  AsProgram and ScriptRun, a manifest's run made a program's;
//	            ReadTree and Pack, a folder's files packed and signed by a
//	            throwaway key; JoinAt, a path as the sandbox sees it;
//	            AddVars, a fixture's vars.json with more values
package fixture

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"strings"

	"reflib/internal/extensions/pack"
)

// VarsFile is the fixture's file of values a check names as ${name}
// (internal/livecheck's VarsFile, which only the live checks' tool imports).
const VarsFile = "vars.json"

// runtimeExe is the runtime of a tool that is its own program.
const runtimeExe = "exe"

// AsProgram is a manifest with its run replaced by the exe runtime's,
// starting entry on system with args; idleAfterMinutes is kept.
func AsProgram(raw []byte, system, entry string, args []string) ([]byte, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("reading the manifest: %w", err)
	}
	var old struct {
		Idle int `json:"idleAfterMinutes"`
	}
	if r, ok := m["run"]; ok {
		if err := json.Unmarshal(r, &old); err != nil {
			return nil, fmt.Errorf("reading the manifest's run: %w", err)
		}
	}
	run := map[string]any{"runtime": runtimeExe, "entry": map[string]string{system: entry}}
	if len(args) > 0 {
		run["args"] = args
	}
	if old.Idle > 0 {
		run["idleAfterMinutes"] = old.Idle
	}
	data, err := json.Marshal(run)
	if err != nil {
		return nil, err
	}
	m["run"] = data
	out, err := json.MarshalIndent(m, "", "  ")
	return append(out, '\n'), err
}

// ScriptRun reads the run of a manifest whose tool is a script (the node
// and python runtimes): the arguments its runtime's program starts it
// with, the entry first, then the manifest's args.
func ScriptRun(raw []byte) ([]string, error) {
	var m struct {
		Run struct {
			Entry string   `json:"entry"`
			Args  []string `json:"args"`
		} `json:"run"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("reading the manifest's run: %w", err)
	}
	if m.Run.Entry == "" {
		return nil, errors.New("the manifest's run names no script")
	}
	return append([]string{m.Run.Entry}, m.Run.Args...), nil
}

// ReadTree reads every regular file of fsys by its path with /, as Pack
// takes an extension's folder.
func ReadTree(fsys fs.FS) (map[string][]byte, error) {
	files := map[string][]byte{}
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		files[path], err = fs.ReadFile(fsys, path)
		return err
	})
	return files, err
}

// Pack packs an extension's files as smidja extension pack does, signed by
// a key made for this run alone, and returns the package with its name,
// <id>-<version>.smidja-extension. The key is never written: nothing is
// signed by it again. A package the app would refuse is an error.
func Pack(files map[string][]byte) (string, []byte, error) {
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", nil, err
	}
	data, err := pack.Build(files, key)
	if err != nil {
		return "", nil, err
	}
	v := pack.Read(data, pack.DefaultLimits)
	if !v.Accepted {
		return "", nil, fmt.Errorf("the package would be refused (%s): %w", v.Reason, v.Err)
	}
	m := v.Manifest.Manifest
	return m.ID + "-" + m.Version + ".smidja-extension", data, nil
}

// JoinAt is name inside the folder at, a path of the sandbox's system,
// with the separator at already uses.
func JoinAt(at, name string) string {
	sep := "/"
	if strings.Contains(at, `\`) {
		sep = `\`
	}
	return strings.TrimRight(at, `\/`) + sep + name
}

// AddVars is a fixture's vars.json with add's values put in, over those of
// the same name; old is the file as it is, empty when there is none yet.
func AddVars(old []byte, add map[string]string) ([]byte, error) {
	vars := map[string]string{}
	if len(old) > 0 {
		if err := json.Unmarshal(old, &vars); err != nil {
			return nil, fmt.Errorf("reading %s: %w", VarsFile, err)
		}
	}
	maps.Copy(vars, add)
	data, err := json.MarshalIndent(vars, "", "  ")
	return append(data, '\n'), err
}
