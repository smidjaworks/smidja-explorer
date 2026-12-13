// Package capabilities is the one list of what the app's programs outside
// the window may do (ADR 0028): each operation by a stable name, whether
// it reads or writes, and the surfaces that may use it under their own
// names there. MCP (the assistants) gets the agent's subset; smidja (the
// owner's command line) more, but not everything; an extension's canvas
// component (the bridge, ADR 0072) nine, each under a permission of its
// own. The list is
// capabilities.json, embedded and checked when the package loads; the
// MCP server and smidja are each held to it by a test and refuse anything it
// does not give them. Standard library only.
//
// Each operation also has a line about it. Tests hold internal/mcp's tools
// and cmd/smidja's commands to the list, and the app refuses a command not given
// to smidja.
package capabilities

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
)

// Surface is a program outside the window that reaches the library.
type Surface string

// The surfaces.
const (
	// MCP is the assistants' server, under its access level, tool
	// switches and never-send rules.
	MCP Surface = "mcp"
	// CLI is the owner's command line, under none of those.
	CLI Surface = "cli"
	// Extension is an extension's canvas component, through the bridge
	// (ADR 0072): each operation under the extension's grant, its folders
	// and the never-send rules.
	Extension Surface = "extension"
)

// Access says whether a capability only reads or also writes.
type Access string

// The accesses.
const (
	Read  Access = "read"
	Write Access = "write"
)

// Capability is one operation.
type Capability struct {
	// Name is stable: "search", "tags.add".
	Name   string `json:"name"`
	Access Access `json:"access"`
	// About is one line in English for docs and help; the window's text
	// is in its own catalogue.
	About string `json:"about"`
	// Surfaces are the surfaces that may use it, each with its name
	// there: the MCP tool, the smidja command.
	Surfaces map[Surface]string `json:"surfaces"`
}

// Writes says whether the capability writes.
func (c Capability) Writes() bool { return c.Access == Write }

// file is capabilities.json.
type file struct {
	Version      int          `json:"version"`
	Capabilities []Capability `json:"capabilities"`
}

//go:embed capabilities.json
var raw []byte

// all are the capabilities in the file's order.
var all = mustParse(raw)

func mustParse(b []byte) []Capability {
	caps, err := Parse(b)
	if err != nil {
		panic("capabilities.json: " + err.Error())
	}
	return caps
}

// All are every capability, in the file's order.
func All() []Capability { return slices.Clone(all) }

// For are the capabilities a surface may use, in the file's order.
func For(s Surface) []Capability {
	var out []Capability
	for _, c := range all {
		if _, ok := c.Surfaces[s]; ok {
			out = append(out, c)
		}
	}
	return out
}

// Named is the capability a surface uses under its own name; false when
// the surface may use none by that name.
func Named(s Surface, name string) (Capability, bool) {
	for _, c := range all {
		if n, ok := c.Surfaces[s]; ok && n == name {
			return c, true
		}
	}
	return Capability{}, false
}

// Allows says whether a surface may use the operation of its own name.
func Allows(s Surface, name string) bool {
	_, ok := Named(s, name)
	return ok
}

// Parse reads a capabilities file and checks it: a known version, every
// name well formed and once, an access, a line about it, at least one
// known surface, and no surface name used twice.
func Parse(b []byte) ([]Capability, error) {
	var f file
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	if f.Version != 1 {
		return nil, fmt.Errorf("version %d, not 1", f.Version)
	}
	if len(f.Capabilities) == 0 {
		return nil, fmt.Errorf("no capabilities")
	}
	names := map[string]bool{}
	used := map[Surface]map[string]bool{MCP: {}, CLI: {}, Extension: {}}
	for _, c := range f.Capabilities {
		if err := check(c, names, used); err != nil {
			return nil, fmt.Errorf("%q: %w", c.Name, err)
		}
	}
	return f.Capabilities, nil
}

// nameForm is a capability's name: lower-case words joined by dots.
var nameForm = regexp.MustCompile(`^[a-z]+(\.[a-z]+)*$`)

// check checks one capability against those before it.
func check(c Capability, names map[string]bool, used map[Surface]map[string]bool) error {
	switch {
	case !nameForm.MatchString(c.Name):
		return fmt.Errorf("the name is not lower-case words joined by dots")
	case names[c.Name]:
		return fmt.Errorf("listed twice")
	case c.Access != Read && c.Access != Write:
		return fmt.Errorf("access %q, not read or write", c.Access)
	case c.About == "":
		return fmt.Errorf("no about")
	case len(c.Surfaces) == 0:
		return fmt.Errorf("no surface")
	}
	names[c.Name] = true
	for s, n := range c.Surfaces {
		seen, known := used[s]
		switch {
		case !known:
			return fmt.Errorf("surface %q, not mcp, smidja or extension", s)
		case n == "":
			return fmt.Errorf("no name on %s", s)
		case seen[n]:
			return fmt.Errorf("%s's name %q used twice", s, n)
		}
		seen[n] = true
	}
	return nil
}
