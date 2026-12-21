package livecheck

import (
	"encoding/json"
	"strings"
	"time"
)

// PlanFile is the name of the plan in the results folder: the runner
// writes it before the sandbox starts and the driver reads it first.
const PlanFile = "plan.json"

// Plan is a check as the driver gets it: every default filled in and every
// duration in milliseconds, so no driver parses a duration or knows one.
type Plan struct {
	Check string `json:"check"`
	// Record asks the driver to record a video of the screen.
	Record bool `json:"record"`
	// Keep leaves the sandbox open after the check, to look around in;
	// otherwise the driver shuts it down when it is done.
	Keep bool `json:"keep"`
	// Serve is where a serve step's folder is answered (ServeAddress).
	Serve string `json:"serve"`
	// Env is the check's Env, set for the app.
	Env   map[string]string `json:"env"`
	Steps []PlanStep        `json:"steps"`
}

// PlanStep is one step of a Plan.
type PlanStep struct {
	Do        string   `json:"do"`
	Label     string   `json:"label"`
	Name      string   `json:"name,omitempty"`
	Role      string   `json:"role,omitempty"`
	Text      string   `json:"text,omitempty"`
	Keys      []string `json:"keys,omitempty"`
	File      string   `json:"file,omitempty"`
	Dir       string   `json:"dir,omitempty"`
	Args      []string `json:"args,omitempty"`
	ForMs     int64    `json:"forMs,omitempty"`
	TimeoutMs int64    `json:"timeoutMs"`
}

// PlanOf turns a validated check into the driver's plan.
func PlanOf(c Check, record, keep bool) Plan {
	env := c.Env
	if env == nil {
		env = map[string]string{}
	}
	p := Plan{Check: c.Name, Record: record, Keep: keep, Serve: ServeAddress, Env: env, Steps: make([]PlanStep, len(c.Steps))}
	for i, s := range c.Steps {
		p.Steps[i] = planStep(s)
	}
	return p
}

func planStep(s Step) PlanStep {
	timeout := DefaultTimeout
	if s.Timeout != "" {
		timeout, _ = time.ParseDuration(s.Timeout)
	}
	var pause time.Duration
	if s.For != "" {
		pause, _ = time.ParseDuration(s.For)
	}
	label := s.Label
	if label == "" {
		label = defaultLabel(s)
	}
	return PlanStep{
		Do: s.Do, Label: label, Name: s.Name, Role: s.Role, Text: s.Text, Keys: s.Keys,
		File: s.File, Dir: s.Dir, Args: s.Args, ForMs: pause.Milliseconds(), TimeoutMs: timeout.Milliseconds(),
	}
}

func defaultLabel(s Step) string {
	switch {
	case s.Name != "":
		return s.Do + " " + s.Name
	case s.Do == DoRun:
		return strings.Join(append([]string{s.Do, s.File}, s.Args...), " ")
	case s.File != "":
		return s.Do + " " + s.File
	case s.Dir != "":
		return s.Do + " " + s.Dir
	}
	return s.Do
}

// Encode gives the plan as the driver reads it.
func (p Plan) Encode() ([]byte, error) {
	return json.MarshalIndent(p, "", "  ")
}
