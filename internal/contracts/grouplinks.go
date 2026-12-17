package contracts

// What the stores of the file groups work out alike (ADR 0083): where the
// parts found go once the owner's own groups and what they took apart are
// counted in, and what becomes of a group's companions as a file leaves it.

// GroupLink is a part with a lead.
type GroupLink struct{ Lead, File FileID }

// OwnGroups is what the owner said of the groups of a folder.
type OwnGroups struct {
	// LeadOf are the parts grouped by hand, to their leads, both on disk in
	// the folder.
	LeadOf map[FileID]FileID
	// Held are the files in a group by hand, as lead or as part, wherever
	// the others are.
	Held map[FileID]bool
	// Apart are the parts taken out of their leads' groups.
	Apart map[GroupLink]bool
}

// PlacedPart is a found part with the lead its group has.
type PlacedPart struct {
	Lead FileID
	FoundPart
}

// PlaceParts gives each part found its lead, by the file; ids are the rows
// of the folder's files by the key of their names. A lead that is itself a
// part, found or by hand, takes its parts to its own lead. One the owner
// took out of its group is not followed there: its parts stay with it.
func PlaceParts(found []FoundGroup, ids map[string]FileID, own OwnGroups) map[FileID]PlacedPart {
	links := map[FileID]PlacedPart{}
	for _, g := range found {
		lead, ok := ids[NameKey(g.Lead)]
		if !ok {
			continue
		}
		for _, p := range g.Parts {
			id, ok := ids[NameKey(p.Name)]
			if ok && id != lead && !own.Held[id] && !own.Apart[GroupLink{lead, id}] {
				links[id] = PlacedPart{lead, p}
			}
		}
	}
	out := map[FileID]PlacedPart{}
	for id, l := range links {
		top := topOf(l.Lead, links, own.LeadOf)
		if top != id && !own.Apart[GroupLink{top, id}] {
			out[id] = PlacedPart{top, l.FoundPart}
		}
	}
	return out
}

// topOf is the lead at the top of the leads above a file. A ring, which no
// grouper makes, ends where every link was followed once.
func topOf(lead FileID, links map[FileID]PlacedPart, byHand map[FileID]FileID) FileID {
	for range len(links) + len(byHand) {
		if up, ok := byHand[lead]; ok {
			lead = up
		} else if up, ok := links[lead]; ok {
			lead = up.Lead
		} else {
			break
		}
	}
	return lead
}

// NamedPart is a part's row with its file's name.
type NamedPart struct {
	GroupLink
	Name string
}

// baseOf is the part of the same group a part is the companion of
// (CompanionOf): the raw of a raw's XMP file. 0 for none.
func baseOf(p NamedPart, parts []NamedPart) FileID {
	base, _, ok := CompanionOf(p.Name)
	if !ok {
		return 0
	}
	for _, b := range parts {
		if b.Lead == p.Lead && SameName(b.Name, base) {
			return b.File
		}
	}
	return 0
}

// TakenOut is what taking files out of their groups does to the parts of
// those groups: the links that end, remembered so that they are not found
// again, and the companions of a file taken out, which go with it: each
// with the part it had as its lead now.
func TakenOut(files map[FileID]bool, parts []NamedPart) (apart, follow []GroupLink) {
	for _, p := range parts {
		base := baseOf(p, parts)
		switch {
		case files[p.Lead] || files[p.File]:
			apart = append(apart, p.GroupLink)
			if base != 0 {
				apart = append(apart, GroupLink{base, p.File})
			}
		case files[base]:
			follow = append(follow, GroupLink{base, p.File})
		}
	}
	return apart, follow
}

// GoesAlong says which of the parts join a group by hand with the files
// put in it: those files themselves, the parts of one that led a group, and
// the companions of one that was a part.
func GoesAlong(files map[FileID]bool, parts []NamedPart) []FileID {
	var out []FileID
	for _, p := range parts {
		if files[p.Lead] || files[p.File] || files[baseOf(p, parts)] {
			out = append(out, p.File)
		}
	}
	return out
}
