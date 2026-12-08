package livecheck

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
)

// The files the driver writes into the results folder.
const (
	// DoneFile is written last; the runner waits for it.
	DoneFile = "done.json"
	// StepsFile holds one line per step taken, as StepResult.
	StepsFile = "steps.jsonl"
)

// Done is the driver's last word on a check.
type Done struct {
	OK bool `json:"ok"`
	// Error is why the driver could not run the steps at all, such as the
	// app's window never coming up.
	Error string `json:"error,omitempty"`
	// Video is the recording's file name in the results, when one was made.
	Video string `json:"video,omitempty"`
}

// StepResult is one step as the driver took it.
type StepResult struct {
	Step  int    `json:"step"`
	Do    string `json:"do"`
	Label string `json:"label"`
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
	Ms    int64  `json:"ms"`
}

// Result is what a run found in the results folder.
type Result struct {
	Done  Done
	Steps []StepResult
	// Folder is the results folder on the host.
	Folder string
}

// OK says whether the driver finished and every step of the plan passed.
func (r Result) OK(planned int) bool {
	if !r.Done.OK || len(r.Steps) != planned {
		return false
	}
	for _, s := range r.Steps {
		if !s.OK {
			return false
		}
	}
	return true
}

// ParseDone reads the driver's done.json.
func ParseDone(data []byte) (Done, error) {
	var d Done
	if err := json.Unmarshal(bytes.TrimPrefix(data, utf8BOM), &d); err != nil {
		return d, fmt.Errorf("reading %s: %w", DoneFile, err)
	}
	return d, nil
}

// ParseSteps reads the driver's steps.jsonl, skipping blank lines.
func ParseSteps(data []byte) ([]StepResult, error) {
	var out []StepResult
	sc := bufio.NewScanner(bytes.NewReader(bytes.TrimPrefix(data, utf8BOM)))
	for n := 1; sc.Scan(); n++ {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var s StepResult
		if err := json.Unmarshal(line, &s); err != nil {
			return out, fmt.Errorf("%s line %d: %w", StepsFile, n, err)
		}
		out = append(out, s)
	}
	return out, sc.Err()
}

// A driver on Windows' PowerShell may write a byte order mark first.
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}
