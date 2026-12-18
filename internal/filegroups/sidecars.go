package filegroups

import (
	"slices"

	c "reflib/internal/contracts"
)

// Sidecars finds the files that describe another and have its whole name:
// picture.png.xmp and picture.png.reflib.json (contracts.Companions), and
// the source files of a picture or a video, picture.png.json, .txt, .yaml
// or .yml, as gallery-dl and smidja downloader write them (ADR 0084). A
// source file named without the picture's ending (picture.json) is left
// alone: picture.png and picture.jpg could both own it.
type Sidecars struct{}

// sourceExts end the names of the source files of a picture or a video,
// after its whole name.
var sourceExts = []string{"json", "txt", "yaml", "yml"}

func (Sidecars) Name() string { return "sidecars" }

func (Sidecars) Version() int { return 2 }

func (Sidecars) Group(files []c.GroupInput) []c.FoundGroup {
	byKey := map[string]c.GroupInput{}
	for _, f := range files {
		byKey[c.NameKey(f.Name)] = f
	}
	byLead := map[string][]c.FoundPart{}
	for _, f := range files {
		if lead, ok := describedBy(byKey, f.Name); ok {
			byLead[lead] = append(byLead[lead], c.FoundPart{Name: f.Name, Role: c.PartSidecar})
		}
	}
	return sorted(byLead)
}

// describedBy is the file of the folder a sidecar's name describes, if it
// is one: a companion's file, else a source file's picture or video.
func describedBy(byKey map[string]c.GroupInput, name string) (string, bool) {
	if of, _, ok := c.CompanionOf(name); ok {
		lead, there := byKey[c.NameKey(of)]
		return lead.Name, there && !c.IsCompanionName(of)
	}
	ext := c.FileExt(name)
	if !slices.Contains(sourceExts, ext) || c.IsCompanionName(name) || len(name) <= len(ext)+1 {
		return "", false
	}
	lead, there := byKey[c.NameKey(name[:len(name)-len(ext)-1])]
	if !there || lead.Kind != c.KindImage && lead.Kind != c.KindVideo || isSidecarName(lead.Name) {
		return "", false
	}
	return lead.Name, true
}

// isSidecarName says whether a name ends as a sidecar's may: a companion's
// or a source file's ending.
func isSidecarName(name string) bool {
	return c.IsCompanionName(name) || slices.Contains(sourceExts, c.FileExt(name))
}
