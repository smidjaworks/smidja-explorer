package filegroups

import (
	"slices"

	"reflib/internal/standin"

	c "reflib/internal/contracts"
)

// RawPair finds the camera raw of a JPEG: DSC_0142.nef of DSC_0142.jpg. It
// is off until the owner turns it on: some sort the two apart on purpose.
type RawPair struct{}

func (RawPair) Name() string { return "rawpair" }

func (RawPair) Version() int { return 1 }

func (RawPair) Group(files []c.GroupInput) []c.FoundGroup {
	jpegs := map[string][]string{}
	for _, f := range files {
		if ext := c.FileExt(f.Name); ext == "jpg" || ext == "jpeg" {
			key := c.NameKey(stem(f.Name))
			jpegs[key] = append(jpegs[key], f.Name)
		}
	}
	byLead := map[string][]c.FoundPart{}
	raws := standin.Raw{}.Extensions()
	for _, f := range files {
		if !slices.Contains(raws, c.FileExt(f.Name)) {
			continue
		}
		if of := jpegs[c.NameKey(stem(f.Name))]; len(of) == 1 {
			byLead[of[0]] = append(byLead[of[0]], c.FoundPart{Name: f.Name, Role: c.PartRaw})
		}
	}
	return sorted(byLead)
}
