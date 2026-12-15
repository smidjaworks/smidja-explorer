package extensions

import "encoding/json"

// Manifest is extension.json, the schema's manifest: what an extension is,
// what it asks for and serves, and how it starts.
type Manifest struct {
	Schema        string     `json:"$schema,omitempty"`
	Protocol      []int      `json:"protocol"`
	App           string     `json:"app"`
	Profile       []int      `json:"profile"`
	ID            string     `json:"id"`
	Version       string     `json:"version"`
	Name          Localised  `json:"name"`
	About         Localised  `json:"about"`
	Homepage      string     `json:"homepage,omitempty"`
	Icon          *Icon      `json:"icon,omitempty"`
	Publisher     *Publisher `json:"publisher,omitempty"`
	License       string     `json:"license,omitempty"`
	Repository    string     `json:"repository,omitempty"`
	Permissions   []string   `json:"permissions,omitempty"`
	DeclaresHosts []string   `json:"declaresHosts,omitempty"`
	// DeclaresSourceHosts: the tool contacts the addresses in the given
	// files' sources (with file.sources); shown, never enforced.
	DeclaresSourceHosts bool          `json:"declaresSourceHosts,omitzero"`
	Tags                []DeclaredTag `json:"tags,omitempty"`
	Hooks               []string      `json:"hooks"`
	Events              []string      `json:"events,omitempty"`
	Commands            []Command     `json:"commands,omitempty"`
	Places              []Place       `json:"places,omitempty"`
	Components          []Component   `json:"components,omitempty"`
	SourceFind          *SourceFind   `json:"sourceFind,omitempty"`
	Previews            *Previews     `json:"previews,omitempty"`
	Concurrency         int           `json:"concurrency,omitzero"`
	ChecksKey           bool          `json:"checksKey,omitzero"`
	Run                 *Run          `json:"run,omitempty"`
	Needs               *Needs        `json:"needs,omitempty"`
	Address             string        `json:"address,omitempty"`
}

// Publisher is who publishes an extension; with one, its full name is
// <publisher>.<id>.
type Publisher struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// DeclaredTag is a tag the extension's replies may make when the library
// lacks it (profile §3.1), of Kind (general when "").
type DeclaredTag struct {
	Name string `json:"name"`
	Kind string `json:"kind,omitempty"`
}

// Command is an entry of the menu, the palette or a key. Ask is a form
// block shown before the call (read by the blocks' package).
type Command struct {
	ID    string          `json:"id"`
	Scope string          `json:"scope"`
	Label Localised       `json:"label"`
	Max   int             `json:"max,omitzero"`
	Hook  string          `json:"hook,omitempty"`
	Ask   json.RawMessage `json:"ask,omitempty"`
}

// Place is where a view of the extension is shown: in the viewer, a tab or
// settings.
type Place struct {
	ID           string    `json:"id"`
	In           string    `json:"in"`
	Title        Localised `json:"title"`
	Kinds        []string  `json:"kinds,omitempty"`
	WantsPreview bool      `json:"wantsPreview,omitzero"`
}

// Component is a canvas component: an HTML entry in the extension's folder.
type Component struct {
	ID     string `json:"id"`
	Entry  string `json:"entry"`
	Height int    `json:"height,omitzero"`
}

// SourceFind says how the extension serves source.find: asked for by the
// owner, in the background, and how often.
type SourceFind struct {
	OnDemand   bool `json:"onDemand"`
	Background bool `json:"background"`
	PerMinute  int  `json:"perMinute,omitzero"`
}

// Run is how the app starts the tool; never served by it.
type Run struct {
	Runtime          string   `json:"runtime"`
	Entry            *Entry   `json:"entry,omitempty"`
	Requires         string   `json:"requires,omitempty"`
	Image            string   `json:"image,omitempty"`
	Port             int      `json:"port,omitzero"`
	Command          string   `json:"command,omitempty"`
	Args             []string `json:"args,omitempty"`
	IdleAfterMinutes int      `json:"idleAfterMinutes,omitzero"`
}

// Needs are the programs the tool calls, which the app finds on PATH.
type Needs struct {
	Programs []string `json:"programs,omitempty"`
}

// KeptManifest is the manifest the store keeps as raw: checked before it
// was kept, so it is only read here.
func KeptManifest(raw json.RawMessage) (Manifest, error) {
	var m Manifest
	err := json.Unmarshal(raw, &m)
	return m, err
}
