package faces

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// The face pipeline (ADR 0074): a model answers one view at a time, and
// the steps around it are Go's, the same for every model. A step has a
// name, a version and its settings, all in its Key; a part's Signature
// joins its steps' keys, and names what that part's work was made with:
// another signature makes the part again.

// Step is one step of the pipeline.
type Step interface {
	// Key is the step's name, its version and its settings, the same for
	// the same step and different for any change of them: "tiles/1(...)".
	Key() string
}

// Signature joins the steps' keys in their order.
func Signature[S Step](steps []S) string {
	keys := make([]string, len(steps))
	for i, s := range steps {
		keys[i] = s.Key()
	}
	return strings.Join(keys, "+")
}

// StepSpec is a step as a catalogue entry names it: a bare name, or an
// object of one name and its settings ({"tiles": {"max": 6}}).
type StepSpec struct {
	Name     string
	Settings json.RawMessage
}

// UnmarshalJSON reads a name or an object of one name.
func (s *StepSpec) UnmarshalJSON(b []byte) error {
	var name string
	if err := json.Unmarshal(b, &name); err == nil {
		*s = StepSpec{Name: name}
		return nil
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(b, &obj); err != nil || len(obj) != 1 {
		return fmt.Errorf("faces: a step is a name or an object of one name, not %s", b)
	}
	for name, settings := range obj {
		*s = StepSpec{Name: name, Settings: settings}
	}
	return nil
}

// MarshalJSON writes the step back as it was read.
func (s StepSpec) MarshalJSON() ([]byte, error) {
	if len(s.Settings) == 0 {
		return json.Marshal(s.Name)
	}
	return json.Marshal(map[string]json.RawMessage{s.Name: s.Settings})
}

// settingsOf reads a step's settings into v, whose fields keep their
// values where the settings say nothing; unknown fields are refused.
func settingsOf(spec StepSpec, v any) error {
	if len(spec.Settings) == 0 {
		return nil
	}
	dec := json.NewDecoder(strings.NewReader(string(spec.Settings)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("faces: the settings of %s: %w", spec.Name, err)
	}
	return nil
}

// key writes a step's key from its name and version, as "tiles/1", and
// its settings. A step's version is raised when what it does changes.
func key(versioned string, settings ...float64) string {
	parts := make([]string, len(settings))
	for i, v := range settings {
		parts[i] = strconv.FormatFloat(v, 'g', -1, 64)
	}
	k := versioned
	if len(parts) > 0 {
		k += "(" + strings.Join(parts, ",") + ")"
	}
	return k
}

// known reads specs by a table of the steps' makers, by name.
func known[S any](specs []StepSpec, makers map[string]func(StepSpec) (S, error)) ([]S, error) {
	out := make([]S, 0, len(specs))
	for _, spec := range specs {
		mk, ok := makers[spec.Name]
		if !ok {
			return nil, fmt.Errorf("faces: no step %q", spec.Name)
		}
		s, err := mk(spec)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}
