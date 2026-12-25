// Package metadata reads the embedded metadata the worker's probe returns
// (docs/design/protocol.md, `thumbnail`) into the parts the viewer's panel
// shows (design board 31): the camera, the text in the file, description and
// rights, keywords, and every other field under its own name.
//
// Well-known fields get a code, which the UI names; values are data. Nothing
// here makes a sentence (ADR 0030).
//
// The place a file gives is Place (place.go, ADR 0067): the position from
// EXIF or XMP, the altitude, the names from XMP or IPTC.
package metadata

import (
	"slices"
	"strings"
	"time"
)

// Where a field was read from, as the probe's key prefix says.
const (
	FromEXIF = "exif"
	FromXMP  = "xmp"
	FromIPTC = "iptc"
	FromPNG  = "png"
)

// Codes of the parts.
const (
	PartCamera = "camera" // EXIF
	PartText   = "text"   // PNG text chunks
	PartRights = "rights" // description and rights: XMP, then IPTC and EXIF where XMP has none
)

// Codes of the well-known fields.
const (
	Camera      = "camera"      // Text: make and model
	Lens        = "lens"        // Text
	Taken       = "taken"       // Text as written; At when it reads as a date
	Edited      = "edited"      // the same, for the date the file was last changed
	Exposure    = "exposure"    // Exposure; Text empty
	Software    = "software"    // Text
	Location    = "location"    // Lat and Lon; Text empty
	Title       = "title"       // Text
	Creator     = "creator"     // Text; several creators joined by ", "
	Rights      = "rights"      // Text
	Description = "description" // Text
	Comment     = "comment"     // Text
)

// Field is one value. Code is empty for a field without a well-known
// meaning; Name is always its name as the file has it.
type Field struct {
	Code     string
	Origin   string // a From constant
	Name     string
	Text     string
	Names    []string  // Creator: each name the source lists, as Text joins them; EXIF gives one text
	At       time.Time // Taken and Edited; zero when the text is no date
	Exposure ExposureParts
	Lat, Lon float64 // Location, in degrees; south and west are negative
}

// ExposureParts are the parts of an exposure the file gives; zero when it
// does not give one.
type ExposureParts struct {
	Seconds float64
	FNumber float64
	ISO     int
	FocalMm float64
}

// Part is a group of fields under one code.
type Part struct {
	Code   string
	Fields []Field
}

// Metadata is what a file carries, sorted for the panel. A part without a
// field is left out.
type Metadata struct {
	Parts    []Part
	Keywords []string // IPTC keywords, then XMP subjects, each once
	Other    []Field
	// Place is where the picture was taken; its fields stay in the parts
	// and among the other fields under their own names as well.
	Place Place
}

// Empty says the file carries nothing the panel can show.
func (m Metadata) Empty() bool {
	return len(m.Parts) == 0 && len(m.Keywords) == 0 && len(m.Other) == 0
}

// Read sorts the probe's map into parts. A date without an offset in the
// file is read in loc, so its clock shows as the camera wrote it. Its lists
// are never nil, so they reach the UI as lists.
func Read(raw map[string]string, loc *time.Location) Metadata {
	byOrigin := split(raw)
	x := readXMP(byOrigin[FromXMP]["packet"])
	i := readIPTC(byOrigin[FromIPTC]["data"])
	exif := byOrigin[FromEXIF]
	camera, used := cameraFields(exif, loc)
	rights, rest := rightsFields(x.fields, i.fields, exifRights(exif, used))
	m := Metadata{Keywords: unique(append(i.keywords, x.keywords...)), Other: []Field{}, Place: readPlace(exif, x, i)}
	m.Parts = parts(Part{PartCamera, camera}, Part{PartText, pngFields(byOrigin[FromPNG])}, Part{PartRights, rights})
	m.Other = append(m.Other, exifOther(exif, used)...)
	m.Other = append(m.Other, rest...)
	m.Other = append(m.Other, x.other...)
	m.Other = append(m.Other, i.other...)
	m.Other = append(m.Other, unknownOrigins(byOrigin)...)
	return m
}

// split groups the probe's keys by their prefix: "exif.Make" is "Make"
// under "exif". Empty values are dropped.
func split(raw map[string]string) map[string]map[string]string {
	out := map[string]map[string]string{}
	for k, v := range raw {
		origin, name, ok := strings.Cut(k, ".")
		if !ok || strings.TrimSpace(v) == "" {
			continue
		}
		if out[origin] == nil {
			out[origin] = map[string]string{}
		}
		out[origin][name] = v
	}
	return out
}

// parts keeps the parts that have a field.
func parts(all ...Part) []Part {
	out := []Part{}
	for _, p := range all {
		if len(p.Fields) > 0 {
			out = append(out, p)
		}
	}
	return out
}

// unique keeps each text once, the first spelling, ignoring case.
func unique(texts []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, t := range texts {
		k := strings.ToLower(t)
		if !seen[k] {
			seen[k] = true
			out = append(out, t)
		}
	}
	return out
}

// sortedKeys is the names of m in the order a person reads them.
func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b string) int {
		if c := strings.Compare(strings.ToLower(a), strings.ToLower(b)); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	})
	return keys
}

// unknownOrigins lists the fields of a prefix this package does not know,
// for a worker newer than the app.
func unknownOrigins(byOrigin map[string]map[string]string) []Field {
	known := []string{FromEXIF, FromXMP, FromIPTC, FromPNG}
	origins := make(map[string]string, len(byOrigin))
	for o := range byOrigin {
		if !slices.Contains(known, o) {
			origins[o] = ""
		}
	}
	var out []Field
	for _, o := range sortedKeys(origins) {
		for _, name := range sortedKeys(byOrigin[o]) {
			out = append(out, Field{Origin: o, Name: name, Text: byOrigin[o][name]})
		}
	}
	return out
}
