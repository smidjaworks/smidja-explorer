package filegroups

import (
	"cmp"
	"maps"
	"slices"

	"reflib/internal/formats"

	c "reflib/internal/contracts"
)

// All are the groupers, in the order they are asked: a file two would take
// goes to the first.
func All() []c.FileGrouper { return []c.FileGrouper{Subtitles{}, Sidecars{}, RawPair{}} }

// Find runs the groupers over the names of one folder's files. A lead that
// is itself a part gives its parts to its own lead: the sidecar of a raw
// goes with the JPEG the raw belongs to.
func Find(names []string, groupers []c.FileGrouper) []c.FoundGroup {
	files := make([]c.GroupInput, len(names))
	for i, n := range names {
		files[i] = c.GroupInput{Name: n, Kind: formats.App().KindOf(n)}
	}
	parts := map[string]c.FoundPart{} // by the part's key
	leads := map[string]string{}      // a part's key to its lead's name
	for _, g := range groupers {
		for _, group := range g.Group(files) {
			for _, p := range group.Parts {
				key := c.NameKey(p.Name)
				if _, taken := parts[key]; taken || leadsTo(leads, group.Lead, key) {
					continue
				}
				p.FoundBy = c.GrouperRef(g)
				parts[key], leads[key] = p, group.Lead
			}
		}
	}
	byLead := map[string][]c.FoundPart{}
	for key, p := range parts {
		top := topLead(leads, leads[key])
		byLead[top] = append(byLead[top], p)
	}
	return sorted(byLead)
}

// topLead is the lead at the top of the chain a lead is in.
func topLead(leads map[string]string, lead string) string {
	for {
		up, ok := leads[c.NameKey(lead)]
		if !ok {
			return lead
		}
		lead = up
	}
}

// leadsTo says the chain of leads above lead holds key: taking it as a part
// would close a ring.
func leadsTo(leads map[string]string, lead, key string) bool {
	return c.NameKey(topLead(leads, lead)) == key
}

// sorted are the groups by their lead's name, the parts by theirs.
func sorted(byLead map[string][]c.FoundPart) []c.FoundGroup {
	out := make([]c.FoundGroup, 0, len(byLead))
	for _, lead := range slices.Sorted(maps.Keys(byLead)) {
		parts := byLead[lead]
		slices.SortFunc(parts, func(a, b c.FoundPart) int { return cmp.Compare(a.Name, b.Name) })
		out = append(out, c.FoundGroup{Lead: lead, Parts: parts})
	}
	return out
}
