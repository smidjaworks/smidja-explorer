package livecheck

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

// VarsFile holds a fixture's values: a JSON object of names to strings,
// which a step's name or text, or a script's argument, names as ${name}. A fixture is the folder a run is
// given beside the library (Setup.Fixture), written before the run by the
// tool that makes it, so a check can name what is made fresh for each run,
// such as a throwaway key.
const VarsFile = "vars.json"

var varRef = regexp.MustCompile(`\$\{([a-zA-Z0-9_]+)\}`)

// ReadVars reads a fixture's vars.json; a fixture without one has none.
func ReadVars(folder string) (map[string]string, error) {
	data, err := os.ReadFile(filepath.Join(folder, VarsFile))
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var vars map[string]string
	if err := json.Unmarshal(data, &vars); err != nil {
		return nil, fmt.Errorf("reading %s: %w", VarsFile, err)
	}
	return vars, nil
}

// NeedsFixture says whether the check serves a folder, starts a program or
// names a value, which only a fixture gives.
func (c Check) NeedsFixture() bool {
	for _, s := range c.Steps {
		if s.Do == DoServe || s.Do == DoStart || varRef.MatchString(s.Text) || varRef.MatchString(s.Name) {
			return true
		}
		if s.Do == DoRun && slices.ContainsFunc(s.Args, varRef.MatchString) {
			return true
		}
	}
	return false
}

// With gives the check with every ${name} in its steps' names and text
// replaced by its value; a name with no value is refused, so no step types
// or looks for it as it is.
func (c Check) With(vars map[string]string) (Check, error) {
	out := c
	out.Steps = make([]Step, len(c.Steps))
	var missing error
	for i, s := range c.Steps {
		fill := func(text string) string {
			return varRef.ReplaceAllStringFunc(text, func(ref string) string {
				name := varRef.FindStringSubmatch(ref)[1]
				v, ok := vars[name]
				if !ok && missing == nil {
					missing = fmt.Errorf("check %s, step %d: no value for ${%s} in the fixture's %s", c.Name, i+1, name, VarsFile)
				}
				return v
			})
		}
		s.Text, s.Name = fill(s.Text), fill(s.Name)
		if s.Do == DoRun {
			s.Args = slices.Clone(s.Args)
			for j := range s.Args {
				s.Args[j] = fill(s.Args[j])
			}
		}
		out.Steps[i] = s
	}
	return out, missing
}
