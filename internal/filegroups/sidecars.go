package filegroups

import (
	c "reflib/internal/contracts"
)

// Sidecars finds the files that describe another and have its whole name:
// picture.png.xmp and picture.png.reflib.json (contracts.Companions).
type Sidecars struct{}

func (Sidecars) Name() string { return "sidecars" }

func (Sidecars) Version() int { return 1 }

func (Sidecars) Group(files []c.GroupInput) []c.FoundGroup {
	names := map[string]string{}
	for _, f := range files {
		names[c.NameKey(f.Name)] = f.Name
	}
	byLead := map[string][]c.FoundPart{}
	for _, f := range files {
		of, _, ok := c.CompanionOf(f.Name)
		if !ok || c.IsCompanionName(of) {
			continue
		}
		if lead, there := names[c.NameKey(of)]; there {
			byLead[lead] = append(byLead[lead], c.FoundPart{Name: f.Name, Role: c.PartSidecar})
		}
	}
	return sorted(byLead)
}
