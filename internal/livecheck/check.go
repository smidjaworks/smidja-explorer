// Package livecheck runs a live check of the built app inside a throwaway
// sandbox (ADR 0073): a check is data, a list of steps on the app's
// controls by their accessible names; the runner hands it to a Sandbox,
// waits for the driver inside to finish, and reads what it left in the
// results folder.
//
// This package holds what every system shares and no system's code: the
// checks (check.go, keys.go), the plan the driver reads (plan.go), a check's
// fixture, the folders its serve steps answer, the programs its start steps
// start and the values its steps' names and text name (fixture.go), the results (result.go), the run (run.go). A system adds a
// Sandbox in its own package (winsandbox) and a driver in its own folder of
// build/livecheck; depguard keeps this package from importing either.
//
// build/livecheck/checks holds the checks; build/livecheck/windows the
// driver, PowerShell over UI Automation, keys, mouse, screenshots and
// ffmpeg's video. cmd/livecheck picks a sandbox by name from its table.
package livecheck

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// The kinds of step a check may take. Every driver does each of them.
const (
	// DoWait waits until a control with the name is there.
	DoWait = "wait"
	// DoInvoke presses, selects or opens the control with the name.
	DoInvoke = "invoke"
	// DoMenu opens the context menu of the control with the name, as a
	// right click on it does.
	DoMenu = "menu"
	// DoType puts text into the field with the name.
	DoType = "type"
	// DoKeys presses keys on the app, each a chord such as "ctrl+f"; with
	// a name, on that control, focused first.
	DoKeys = "keys"
	// DoShot saves a picture of the screen as File plus ".png".
	DoShot = "shot"
	// DoTree saves the controls the app shows, as UI Automation or the
	// system's own reader sees them, as File plus ".txt": their kinds and
	// names, for a check of what a screen reader is told.
	DoTree = "tree"
	// DoPause waits for a while, so a recording shows what happened.
	DoPause = "pause"
	// DoServe serves the folder Dir of the run's fixture over HTTP at
	// ServeAddress inside the sandbox, in place of what was served before:
	// a server the app reaches on loopback, which a check moves on from one
	// state to the next (a marketplace's list, then its update).
	DoServe = "serve"
	// DoStart starts the program File of the run's fixture, named without
	// the system's ending, with Args, in the background until the check
	// ends: a server the check needs that a folder of files cannot be (the
	// fake websites of the dead-link checker's check).
	DoStart = "start"
	// DoRun runs the driver's script File, one a system writes in its own
	// driver's scripts folder, with Args, to its end: what a check of the
	// system itself asks that no control shows (the files, shortcuts and
	// registry entries an installer leaves). A script that throws fails.
	DoRun = "run"
)

// ServeAddress is where a serve step's folder is answered inside the
// sandbox; a fixture's addresses name it.
const ServeAddress = "127.0.0.1:8791"

// The roles a step may narrow a name by; a driver maps each to its
// system's own kind of control.
var roles = map[string]bool{
	"": true, "button": true, "tab": true, "treeitem": true, "listitem": true,
	"link": true, "edit": true, "menuitem": true, "checkbox": true, "radio": true, "text": true,
}

// DefaultTimeout is how long a step that looks for a control waits when
// the check names no timeout.
const DefaultTimeout = 30 * time.Second

// Check is one live check as it is written in build/livecheck/checks.
type Check struct {
	Name  string `json:"name"`
	About string `json:"about"`
	// Env is set in the app's environment beside its data folder and
	// places, so the programs it starts (an extension's tool) get it too.
	Env   map[string]string `json:"env,omitempty"`
	Steps []Step            `json:"steps"`
}

// Step is one thing the driver does. Name is a control's accessible name,
// as the app's English text gives it; Role narrows it.
type Step struct {
	Do      string   `json:"do"`
	Name    string   `json:"name,omitempty"`
	Role    string   `json:"role,omitempty"`
	Text    string   `json:"text,omitempty"`
	Keys    []string `json:"keys,omitempty"`
	File    string   `json:"file,omitempty"`
	Dir     string   `json:"dir,omitempty"`
	Args    []string `json:"args,omitempty"`
	For     string   `json:"for,omitempty"`
	Timeout string   `json:"timeout,omitempty"`
	Label   string   `json:"label,omitempty"`
}

// ParseCheck reads a check and validates every step.
func ParseCheck(data []byte) (Check, error) {
	var c Check
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return c, fmt.Errorf("reading the check: %w", err)
	}
	if c.Name == "" {
		return c, errors.New("the check has no name")
	}
	if len(c.Steps) == 0 {
		return c, fmt.Errorf("check %s has no steps", c.Name)
	}
	if err := validEnv(c.Env); err != nil {
		return c, fmt.Errorf("check %s: %w", c.Name, err)
	}
	for i, s := range c.Steps {
		if err := s.validate(); err != nil {
			return c, fmt.Errorf("check %s, step %d (%s): %w", c.Name, i+1, s.Do, err)
		}
	}
	return c, nil
}

func (s Step) validate() error {
	if !roles[s.Role] {
		return fmt.Errorf("unknown role %q", s.Role)
	}
	if s.Timeout != "" {
		if err := positive(s.Timeout); err != nil {
			return fmt.Errorf("timeout: %w", err)
		}
	}
	return s.validateKind()
}

func (s Step) validateKind() error {
	switch s.Do {
	case DoWait, DoInvoke, DoMenu:
		return need(s.Name != "", "a name")
	case DoType:
		return need(s.Name != "" && s.Text != "", "a name and a text")
	case DoKeys:
		return validKeys(s.Keys)
	case DoShot, DoTree:
		return validFile(s.File)
	case DoServe:
		return validName("a folder", s.Dir)
	case DoStart:
		return validName("a program", s.File)
	case DoRun:
		return validName("a script", s.File)
	case DoPause:
		return positive(s.For)
	}
	return fmt.Errorf("unknown step %q", s.Do)
}

// envName is a variable's name a check may set; the app's own (REFLIB_)
// are the driver's.
var envName = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

func validEnv(env map[string]string) error {
	for name := range env {
		if !envName.MatchString(name) || strings.HasPrefix(name, "REFLIB_") {
			return fmt.Errorf("env: %q is not a name a check may set", name)
		}
	}
	return nil
}

func need(ok bool, what string) error {
	if ok {
		return nil
	}
	return fmt.Errorf("the step needs %s", what)
}

func positive(v string) error {
	d, err := time.ParseDuration(v)
	if err != nil {
		return err
	}
	if d <= 0 {
		return fmt.Errorf("%s is not above zero", v)
	}
	return nil
}

// validFile holds a picture's name to a plain name inside the results.
func validFile(name string) error {
	return validName("a file", name)
}

// validName holds a name to a plain one, so it stays inside its folder.
func validName(what, name string) error {
	if name == "" {
		return fmt.Errorf("the step needs %s", what)
	}
	for _, r := range name {
		ok := r == '-' || r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z'
		if !ok {
			return fmt.Errorf("%q may hold only a to z, 0 to 9, - and _", name)
		}
	}
	return nil
}
