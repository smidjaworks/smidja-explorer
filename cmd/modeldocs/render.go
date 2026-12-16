package main

import (
	"bytes"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	c "reflib/internal/contracts"
	"reflib/internal/models"
)

// purpose is a section of the page: what its models are for, and the
// roles they take there.
type purpose struct {
	title string
	roles []c.ModelRole
	none  string // what the section says while no entry has its roles
}

// purposes are the page's sections, in the order of Settings › Models.
var purposes = []purpose{
	{title: "Finding pictures: image similarity", roles: []c.ModelRole{c.RoleEmbedderImage}},
	{title: "Tagging: art tagger", roles: []c.ModelRole{c.RoleTaggerImage}},
	{title: "Tagging: photo tagger", roles: []c.ModelRole{c.RoleTaggerImagePhoto}},
	{
		title: "Describing pictures", roles: []c.ModelRole{c.RoleCaptionerImage},
		none: "None yet: the description model comes with phase 5 ([ADR 0059](adr/0059-model-contracts-and-search-by-meaning.md)).",
	},
	{
		title: "Search by meaning: text model", roles: []c.ModelRole{c.RoleEmbedderText},
		none: "None yet: the text model comes with phase 5 ([ADR 0059](adr/0059-model-contracts-and-search-by-meaning.md)).",
	},
	{title: "Faces: finding faces", roles: []c.ModelRole{c.RoleDetectorFace}},
	{title: "Faces: recognising faces", roles: []c.ModelRole{c.RoleRecogniserFace}},
	{title: "Runtime: GPU pack", roles: []c.ModelRole{c.RoleRuntime}},
	{title: "Runtime: llama-server", roles: []c.ModelRole{c.RoleServerRuntime}},
	{title: "Videos: ffmpeg", roles: []c.ModelRole{c.RoleVideoRuntime}},
}

// roleNames are the roles as the page names them.
var roleNames = map[c.ModelRole]string{
	c.RoleEmbedderImage:    "image similarity",
	c.RoleTaggerImage:      "art tagger",
	c.RoleTaggerImagePhoto: "photo tagger",
	c.RoleCaptionerImage:   "description",
	c.RoleEmbedderText:     "text embedder",
	c.RoleDetectorFace:     "face detector",
	c.RoleRecogniserFace:   "face recogniser",
	c.RoleRuntime:          "runtime",
	c.RoleServerRuntime:    "model server",
	c.RoleVideoRuntime:     "videos",
}

// page writes markdown.
type page struct {
	bytes.Buffer
	summaries map[string]string
}

func (p *page) line(format string, args ...any) {
	fmt.Fprintf(p, format, args...)
	p.WriteByte('\n')
}

// render is the page for a catalogue.
func render(cat models.Catalogue, summaries map[string]string) []byte {
	p := &page{summaries: summaries}
	p.head(cat)
	for _, pu := range purposes {
		p.section(pu, inPurpose(cat, pu))
	}
	return append(bytes.TrimRight(alignTables(p.Bytes()), "\n"), '\n')
}

// inPurpose are the entries whose first role is one of the purpose's.
func inPurpose(cat models.Catalogue, pu purpose) []models.CatalogueEntry {
	var out []models.CatalogueEntry
	for _, e := range cat.Entries {
		if len(e.Roles) > 0 && slices.Contains(pu.roles, e.Roles[0]) {
			out = append(out, e)
		}
	}
	return out
}

func (p *page) head(cat models.Catalogue) {
	p.line("# The models")
	p.line("")
	p.line("<!-- Written by cmd/modeldocs from internal/models/catalogue.json; do not edit. Run `wails3 task models:docs`. -->")
	p.line("")
	p.line("What the app can download, by what it is for: the catalogue built into the app, format %d, version %d ([ADR 0047](adr/0047-phase-4-fast-models.md) §11, §16). "+
		"Every file is pinned by its size and SHA-256; the app checks both. The GPU memory is the catalogue's estimate of what a model holds on the card while it runs.", cat.Format, cat.Version)
	p.line("")
	p.manual()
}

// manual is how files got by hand reach the app, for every entry.
func (p *page) manual() {
	p.line("## Getting the files by hand")
	p.line("")
	p.line("On a machine without the internet, download each file from its address below on another one, and copy it to the place the table names, under the models folder: Settings › Models shows it (by default `models` beside `smidja-explorer.exe`), and each model's **Where the files come from** names its folder and its files, opens the folder with **Show in Explorer** and copies the addresses with their SHA-256 with **Copy the addresses**. Keep the folders in the names.")
	p.line("")
	p.line("Settings › Models looks at the files by their size when it opens and after **Check for new models**: a model whose files are all in place says **Files in place** and offers **Accept**, one with some says how many, and one whose name is taken by a file of another size says a file is in the way. " +
		"**Accept** shows the licence and installs without the network: each file is hashed and, with the right size and SHA-256, taken as it is; a file of the pack's taken out of its archive is checked the same way. " +
		"With some files in place, **Accept and download** fetches only what is missing, and a partial file kept as `<name>.part` is resumed. Then, as after any download, the app writes the licence texts it holds, reads a tagger's labels and runs the known-answer check.")
	p.line("")
	p.line("A file of other bytes under the name stops the download as a file in the way; the app does not replace it. Models need the GPU pack and a supported NVIDIA card, as when downloading.")
	p.line("")
}

func (p *page) section(pu purpose, entries []models.CatalogueEntry) {
	p.line("## %s", pu.title)
	p.line("")
	if len(entries) == 0 {
		p.line("%s", pu.none)
		p.line("")
		return
	}
	for _, e := range entries {
		p.entry(e)
	}
}

func (p *page) entry(e models.CatalogueEntry) {
	p.line("### %s", e.Name)
	p.line("")
	p.line("%s", e.About)
	p.line("")
	p.facts(e)
	p.files(e)
	p.extracts(e)
	p.licences(e)
	p.line("**By hand.** %s", e.Manual)
	p.line("")
}

func (p *page) facts(e models.CatalogueEntry) {
	p.line("| | |")
	p.line("|---|---|")
	p.line("| ID | `%s` |", e.ID)
	p.line("| Roles | %s |", roles(e))
	if e.VRAMMB > 0 {
		p.line("| GPU memory | about %s MB, estimated |", grouped(int64(e.VRAMMB)))
	}
	p.line("| Download | %s in %d files |", size(e.Size()), len(e.Files))
	p.line("| Folder | `%s` in the models folder |", e.Folder())
	if e.Faces != nil && e.Faces.Steps() != "" {
		p.line("| Face steps | %s ([ADR 0074](adr/0074-the-face-pipeline.md)) |", faceSteps(e.Faces.Steps()))
	}
	label := "Model card"
	if e.Kind == models.KindRuntime {
		label = "Home page"
	}
	p.line("| %s | %s |", label, link(e.Homepage))
	p.line("| Sizes and hashes | %s |", verified(e))
	p.line("")
}

// faceSteps are a face model's steps, its parts apart: a table's cell
// cannot hold the bar between them.
func faceSteps(steps string) string {
	var parts []string
	for _, part := range strings.Split(steps, "|") {
		if part != "" {
			parts = append(parts, "`"+part+"`")
		}
	}
	return strings.Join(parts, ", then ")
}

// roles names an entry's roles, marking the one it is the default for.
func roles(e models.CatalogueEntry) string {
	names := make([]string, len(e.Roles))
	for i, r := range e.Roles {
		names[i] = roleNames[r]
		if names[i] == "" {
			names[i] = string(r)
		}
		if i == 0 && e.Default {
			names[i] += " (the default)"
		}
	}
	return strings.Join(names, ", ")
}

func verified(e models.CatalogueEntry) string {
	text := "Hashed from a download, and equal to the host's records"
	if e.Verified != "downloaded" {
		text = "From the host's records"
	}
	if e.Unverified != "" {
		text += ". " + e.Unverified
	}
	return text
}

func (p *page) files(e models.CatalogueEntry) {
	p.line("| Put it at | Size | SHA-256 | Address |")
	p.line("|---|---|---|---|")
	for _, f := range e.Files {
		p.line("| `%s` | %s | `%s` | %s |", e.Place(f), size(f.Size), f.SHA256, link(f.URL))
	}
	p.line("")
}

// extracts are the files the app takes out of the pack's archives.
func (p *page) extracts(e models.CatalogueEntry) {
	if !slices.ContainsFunc(e.Files, func(f models.File) bool { return len(f.Extract) > 0 }) {
		return
	}
	p.line("The app takes these out of the archives, into `%s`:", e.Folder())
	p.line("")
	p.line("| File | From | Size | SHA-256 |")
	p.line("|---|---|---|---|")
	for _, f := range e.Files {
		for _, x := range f.Extract {
			p.line("| `%s` | `%s` in `%s` | %s | `%s` |", x.To, x.From, f.Name, size(x.Size), x.SHA256)
		}
	}
	p.line("")
}

func (p *page) licences(e models.CatalogueEntry) {
	p.line("| Part | Licence | What it allows | Licence | Source |")
	p.line("|---|---|---|---|---|")
	for _, l := range e.Licences {
		summary := p.summaries[l.Summary]
		if summary == "" {
			summary = l.Summary
		}
		p.line("| %s | `%s` | %s | %s | %s: %s |", l.Part, l.SPDX, summary, link(l.LicenceURL), link(l.CardURL), l.Source)
	}
	p.line("")
}

// link is an address as a link named by its host and path.
func link(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return address
	}
	name := u.Host + strings.TrimSuffix(u.Path, "/")
	if len(name) > 60 {
		name = u.Host + "/…/" + u.Path[strings.LastIndex(u.Path, "/")+1:]
	}
	return "[" + name + "](" + address + ")"
}

// size is bytes in MB or GB, with the exact count.
func size(n int64) string {
	switch {
	case n >= 1e9:
		return strconv.FormatFloat(float64(n)/1e9, 'f', 2, 64) + " GB (" + grouped(n) + " bytes)"
	case n >= 1e6:
		return strconv.FormatFloat(float64(n)/1e6, 'f', 1, 64) + " MB (" + grouped(n) + " bytes)"
	}
	return grouped(n) + " bytes"
}

// grouped is n with its thousands apart by commas.
func grouped(n int64) string {
	s := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return b.String()
}
