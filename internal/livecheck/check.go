// Package livecheck runs a live check of the built app inside a throwaway
// sandbox (ADR 0073): a check is data, a list of steps on the app's
// controls by their accessible names; the runner hands it to a Sandbox,
// waits for the driver inside to finish, and reads what it left in the
// results folder.
//
// This package holds what every system shares and no system's code: the
// checks, the plan the driver reads, the results, the run. A system adds a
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
	"time"
)

// The kinds of step a check may take. Every driver does each of them.
const (
	// DoWait waits until a control with the name is there.
	DoWait = "wait"
	// DoInvoke presses, selects or opens the control with the name.
	DoInvoke = "invoke"
	// DoType puts text into the field with the name.
	DoType = "type"
	// DoKeys presses keys on the app, each a chord such as "ctrl+f".
	DoKeys = "keys"
	// DoShot saves a picture of the screen as File plus ".png".
	DoShot = "shot"
	// DoPause waits for a while, so a recording shows what happened.
	DoPause = "pause"
)

// The roles a step may narrow a name by; a driver maps each to its
// system's own kind of control.
var roles = map[string]bool{
	"": true, "button": true, "tab": true, "treeitem": true, "listitem": true,
	"link": true, "edit": true, "menuitem": true, "checkbox": true, "text": true,
}

// DefaultTimeout is how long a step that looks for a control waits when
// the check names no timeout.
const DefaultTimeout = 30 * time.Second

// Check is one live check as it is written in build/livecheck/checks.
type Check struct {
	Name  string `json:"name"`
	About string `json:"about"`
	Steps []Step `json:"steps"`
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
	case DoWait, DoInvoke:
		return need(s.Name != "", "a name")
	case DoType:
		return need(s.Name != "" && s.Text != "", "a name and a text")
	case DoKeys:
		return validKeys(s.Keys)
	case DoShot:
		return validFile(s.File)
	case DoPause:
		return positive(s.For)
	}
	return fmt.Errorf("unknown step %q", s.Do)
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
	if name == "" {
		return errors.New("the step needs a file")
	}
	for _, r := range name {
		ok := r == '-' || r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z'
		if !ok {
			return fmt.Errorf("file %q may hold only a to z, 0 to 9, - and _", name)
		}
	}
	return nil
}
