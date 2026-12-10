package extensions

import (
	"slices"
)

// Default is how a permission is offered when a manifest asks for it.
type Default int

// The defaults of the profile's table (smidja-extensions, profiles/explorer.md §3).
const (
	// Always: given whenever asked; the owner cannot take it back.
	Always Default = iota
	// Ticked: offered ticked.
	Ticked
	// Unticked: offered unticked.
	Unticked
	// Warned: offered unticked, with a warning.
	Warned
)

// Group is where the owner reads a permission (board 201): what it is
// given, may read, may change, where it shows, what it hears.
type Group string

// The groups, in the order the owner reads them.
const (
	GroupGive  Group = "give"
	GroupRead  Group = "read"
	GroupWrite Group = "write"
	GroupPlace Group = "place"
	GroupEvent Group = "event"
)

// The permissions the profile's checks name.
const (
	PermFacts       = "file.facts"
	PermMD5         = "file.md5"
	PermSources     = "file.sources"
	PermMetadata    = "file.metadata"
	PermLocation    = "file.location"
	PermDescription = "file.description"
	PermNote        = "file.note"
	PermThumbnail   = "file.thumbnail"
	PermPreview     = "file.preview"
	PermPath        = "file.path"
	PermBytes       = "file.bytes"
	PermClaim       = "sources.claim"
	PermTagsAdd     = "tags.add"
	PermTagsRemove  = "tags.remove"
	PermCommand     = "ui.command"
	PermEventsFiles = "events.files"
	PermEventsTags  = "events.tags"
)

// Permission is a row of the profile's table: its name, its group, its
// default, the given file's fields it lets the app send (JSON names), and
// whether only a later version of the app gives it. What it means to the
// owner is the interface's words, by name.
type Permission struct {
	Name    string
	Group   Group
	Default Default
	Sends   []string
	Later   bool
}

// permissionTable is profile 1's permissions, in the order the owner sees
// them.
var permissionTable = []Permission{
	{Name: PermFacts, Group: GroupGive, Default: Always, Sends: []string{"ref", "path", "name", "folder", "kind", "size", "added", "modified", "width", "height", "tags", "held"}},
	{Name: PermMD5, Group: GroupGive, Default: Ticked, Sends: []string{"md5"}},
	{Name: PermSources, Group: GroupGive, Default: Ticked, Sends: []string{"origin", "sources", "sidecars"}},
	{Name: PermMetadata, Group: GroupGive, Default: Ticked, Sends: []string{"metadata"}},
	{Name: PermLocation, Group: GroupGive, Default: Unticked, Sends: []string{"location"}},
	{Name: PermDescription, Group: GroupGive, Default: Ticked, Sends: []string{"description"}},
	{Name: PermNote, Group: GroupGive, Default: Ticked, Sends: []string{"note"}},
	{Name: PermThumbnail, Group: GroupGive, Default: Ticked, Sends: []string{"thumbnail"}},
	{Name: PermPreview, Group: GroupGive, Default: Ticked, Sends: []string{"preview"}},
	{Name: PermPath, Group: GroupGive, Default: Unticked, Sends: []string{"fullPath", "fileURL"}},
	{Name: PermBytes, Group: GroupGive, Default: Warned},
	{Name: "library.read", Group: GroupRead, Default: Ticked},
	{Name: PermClaim, Group: GroupWrite, Default: Ticked},
	{Name: PermTagsAdd, Group: GroupWrite, Default: Ticked},
	{Name: PermTagsRemove, Group: GroupWrite, Default: Ticked},
	{Name: "tags.suggest", Group: GroupWrite, Default: Ticked, Later: true},
	{Name: "files.create", Group: GroupWrite, Default: Unticked, Later: true},
	{Name: "ui.viewer", Group: GroupPlace, Default: Ticked},
	{Name: "ui.tab", Group: GroupPlace, Default: Ticked},
	{Name: PermCommand, Group: GroupPlace, Default: Ticked},
	{Name: "ui.settings", Group: GroupPlace, Default: Ticked},
	{Name: PermEventsFiles, Group: GroupEvent, Default: Ticked},
	{Name: PermEventsTags, Group: GroupEvent, Default: Ticked},
}

// Permissions is the profile's table, a copy.
func Permissions() []Permission { return slices.Clone(permissionTable) }

// PermissionOf is the row of name; ok is false for a name the profile lacks.
func PermissionOf(name string) (Permission, bool) {
	i := slices.IndexFunc(permissionTable, func(p Permission) bool { return p.Name == name })
	if i < 0 {
		return Permission{}, false
	}
	return permissionTable[i], true
}

// Grant is what the owner granted an extension, by name: the store keeps it
// as a JSON list (contracts.Extension.Granted).
type Grant []string

// NewGrant is the grant of the permissions ticked among those asked, with
// those always given; one not asked is never granted, nor one only a later
// app gives.
func NewGrant(asked, ticked []string) Grant {
	g := Grant{}
	for _, name := range asked {
		p, ok := PermissionOf(name)
		if !ok || p.Later || slices.Contains(g, name) {
			continue
		}
		if p.Default == Always || slices.Contains(ticked, name) {
			g = append(g, name)
		}
	}
	return g
}

// DefaultGrant is the grant offered for asked: each permission as its
// default says, the ticked and the always given.
func DefaultGrant(asked []string) Grant {
	var ticked []string
	for _, name := range asked {
		if p, ok := PermissionOf(name); ok && p.Default == Ticked {
			ticked = append(ticked, name)
		}
	}
	return NewGrant(asked, ticked)
}

// Allowed says whether g grants permission; the app checks it at every call,
// so a permission taken back takes effect at once.
func Allowed(g Grant, permission string) bool {
	return slices.Contains(g, permission)
}

// AsksMore are the permissions of asked that than does not ask: what a
// changed manifest asks for beyond the one the owner agreed to, or a served
// manifest beyond the file.
func AsksMore(asked, than []string) []string {
	var out []string
	for _, name := range asked {
		if !slices.Contains(than, name) {
			out = append(out, name)
		}
	}
	return out
}

// Give is f as g lets the app send it: the facts, and each part whose
// permission is granted. A part not granted is left out.
func Give(f GivenFile, g Grant) GivenFile {
	out := GivenFile{
		Ref: f.Ref, Path: f.Path, Name: f.Name, Folder: f.Folder, Kind: f.Kind, Size: f.Size,
		Added: f.Added, Modified: f.Modified, Width: f.Width, Height: f.Height, Tags: f.Tags, Held: f.Held,
	}
	if !Allowed(g, PermFacts) {
		out = GivenFile{Ref: f.Ref, Kind: f.Kind, Held: f.Held}
	}
	giveParts(&out, f, g)
	return out
}

// giveParts copies into out the parts of f g grants.
func giveParts(out *GivenFile, f GivenFile, g Grant) {
	if Allowed(g, PermMD5) {
		out.MD5 = f.MD5
	}
	if Allowed(g, PermSources) {
		out.Origin, out.Sources, out.Sidecars = f.Origin, f.Sources, f.Sidecars
	}
	if Allowed(g, PermMetadata) {
		out.Metadata = f.Metadata
	}
	if Allowed(g, PermLocation) {
		out.Location = f.Location
	}
	if Allowed(g, PermDescription) {
		out.Description = f.Description
	}
	if Allowed(g, PermNote) {
		out.Note = f.Note
	}
	if Allowed(g, PermThumbnail) {
		out.Thumbnail = f.Thumbnail
	}
	if Allowed(g, PermPreview) {
		out.Preview = f.Preview
	}
	if Allowed(g, PermPath) {
		out.FullPath, out.FileURL = f.FullPath, f.FileURL
	}
}
