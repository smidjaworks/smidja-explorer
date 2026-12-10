package extensions

import (
	"bytes"
	"encoding/json"
)

// Localised is words by language ({"en": …, "cs": …}, English required) or
// Key, a key into locales/<language>.json written as "%key%".
type Localised struct {
	Key  string
	Text map[string]string
}

// MarshalJSON writes the key as "%key%", else the words.
func (l Localised) MarshalJSON() ([]byte, error) {
	if l.Key != "" {
		return json.Marshal("%" + l.Key + "%")
	}
	return json.Marshal(l.Text)
}

// UnmarshalJSON reads "%key%" or the words.
func (l *Localised) UnmarshalJSON(b []byte) error {
	var key string
	if err := stringOr(b, &key, &l.Text); err != nil {
		return err
	}
	if len(key) >= 2 {
		l.Key = key[1 : len(key)-1]
	}
	return nil
}

// Icon is the extension's mark: Name, an icon of the design system, or
// File, a picture of its own in the package (SVG or PNG) with the icon
// shown when it fails.
type Icon struct {
	Name     string
	File     string
	Fallback string
}

// iconFile is an Icon of its own as JSON.
type iconFile struct {
	File     string `json:"file"`
	Fallback string `json:"fallback,omitempty"`
}

// MarshalJSON writes the name, else the file.
func (i Icon) MarshalJSON() ([]byte, error) {
	if i.Name != "" {
		return json.Marshal(i.Name)
	}
	return json.Marshal(iconFile{File: i.File, Fallback: i.Fallback})
}

// UnmarshalJSON reads a name or {"file", "fallback"?}.
func (i *Icon) UnmarshalJSON(b []byte) error {
	var f iconFile
	if err := stringOr(b, &i.Name, &f); err != nil {
		return err
	}
	i.File, i.Fallback = f.File, f.Fallback
	return nil
}

// Entry is run's entry: Path, one for every system, or ByPlatform, one per
// system and processor ("windows-amd64").
type Entry struct {
	Path       string
	ByPlatform map[string]string
}

// For is the entry on target ("windows-amd64"): the path for every system,
// else target's; "" when it names none.
func (e Entry) For(target string) string {
	if e.Path != "" {
		return e.Path
	}
	return e.ByPlatform[target]
}

// MarshalJSON writes the path, else the map.
func (e Entry) MarshalJSON() ([]byte, error) {
	if e.Path != "" {
		return json.Marshal(e.Path)
	}
	return json.Marshal(e.ByPlatform)
}

// UnmarshalJSON reads a path or the map.
func (e *Entry) UnmarshalJSON(b []byte) error {
	return stringOr(b, &e.Path, &e.ByPlatform)
}

// stringOr reads a JSON string into s, or anything else into other.
func stringOr[T any](b []byte, s *string, other *T) error {
	if bytes.HasPrefix(bytes.TrimSpace(b), []byte(`"`)) {
		return json.Unmarshal(b, s)
	}
	return json.Unmarshal(b, other)
}
