package duplicates

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/dupes"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// The list of duplicate groups, found, filtered and sorted (board 50). The
// groups are kept between calls (Groups): the pairs are found
// again only when the hashes changed (a quarter of a second at 150,000
// files), and an answer groups again only its own part; what the query needs of their files is read in one call for all
// of them, and only when the query asks for it.

// listedGroup is a group with what the list sorts and finds it by.
type listedGroup struct {
	group dupes.Group
	name  string   // the name of the copy suggested to keep
	keep  c.FileID // the copy suggested to keep
	size  int64    // the largest copy's size
	names []string
	dirs  []c.DirID
}

// queryGroups is the groups the query keeps, in its order: exact ones
// first, each kind sorted.
func (k *Duplicates) queryGroups(ctx context.Context, q api.DuplicateQuery) ([]dupes.Group, error) {
	groups, err := k.ShownGroups(ctx)
	if err != nil {
		return nil, err
	}
	groups = slices.DeleteFunc(groups, func(g dupes.Group) bool { return !kindKept(q.Kind, g) })
	if q.Find == "" && q.Folder == "" && q.Sort == "" {
		return groups, nil
	}
	listed, err := k.listedGroups(ctx, groups)
	if err != nil {
		return nil, err
	}
	listed = k.filterListed(ctx, listed, q)
	if q.Sort != "" {
		sortListed(listed, q)
	}
	return conv.Map(listed, func(l listedGroup) dupes.Group { return l.group }), nil
}

// kindKept says whether a group is of the kind asked for.
func kindKept(kind string, g dupes.Group) bool {
	switch kind {
	case api.DuplicatesExact:
		return g.Exact
	case api.DuplicatesNear:
		return !g.Exact
	}
	return true
}

// listedGroups reads, in one call each, the rows and the confirmed tags of
// every file of the groups, and makes each group's names, size and name
// to keep.
func (k *Duplicates) listedGroups(ctx context.Context, groups []dupes.Group) ([]listedGroup, error) {
	var all []c.FileID
	for _, g := range groups {
		all = append(all, g.Files...)
	}
	files, err := k.Lib.Files(ctx, all)
	if err != nil {
		return nil, err
	}
	tags, err := k.Lib.TagsOf(ctx, all)
	if err != nil {
		return nil, err
	}
	byID := conv.Keyed(files, func(f c.File) c.FileID { return f.ID })
	return conv.Map(groups, func(g dupes.Group) listedGroup { return listedOf(g, byID, tags) }), nil
}

// listedOf is one group as the list sorts and finds it.
func listedOf(g dupes.Group, byID map[c.FileID]c.File, tags map[c.FileID][]c.TagID) listedGroup {
	out := listedGroup{group: g}
	choices := make([]dupes.Choice, 0, len(g.Files))
	for _, id := range g.Files {
		f := byID[id]
		out.names = append(out.names, tagkey.Fold(f.Name))
		out.dirs = append(out.dirs, f.Dir)
		out.size = max(out.size, f.Size)
		choices = append(choices, dupes.Choice{ID: id, Size: f.Size, Created: f.CreatedAt, Owned: len(tags[id]) > 0 || f.Note != ""})
	}
	keep, _ := dupes.SuggestKeep(choices)
	out.name, out.keep = byID[keep].Name, keep
	return out
}

// filterListed keeps the groups with a copy whose name holds the find
// text and, with a folder, a copy in it or below it.
func (k *Duplicates) filterListed(ctx context.Context, list []listedGroup, q api.DuplicateQuery) []listedGroup {
	find := tagkey.Fold(strings.TrimSpace(q.Find))
	if find != "" {
		list = slices.DeleteFunc(list, func(l listedGroup) bool {
			return !slices.ContainsFunc(l.names, func(n string) bool { return strings.Contains(n, find) })
		})
	}
	if q.Folder == "" {
		return list
	}
	where := k.NewPlaces(ctx)
	inside := func(dir c.DirID) bool { return c.Within(k.PathOf(ctx, where, dir), q.Folder) }
	return slices.DeleteFunc(list, func(l listedGroup) bool { return !slices.ContainsFunc(l.dirs, inside) })
}

// sortListed orders each kind by the query's key, ties by the name to
// keep, then by the order found; exact groups stay first.
func sortListed(list []listedGroup, q api.DuplicateQuery) {
	by := func(a, b listedGroup) int {
		switch q.Sort {
		case api.DuplicateSortCopies:
			return cmp.Compare(len(a.group.Files), len(b.group.Files))
		case api.DuplicateSortSize:
			return cmp.Compare(a.size, b.size)
		case api.DuplicateSortName:
			return base.CompareNames(a.name, b.name)
		}
		return 0
	}
	slices.SortStableFunc(list, func(a, b listedGroup) int {
		if a.group.Exact != b.group.Exact {
			return exactFirst(a.group.Exact)
		}
		d := by(a, b)
		if q.Desc {
			d = -d
		}
		if d != 0 {
			return d
		}
		return base.CompareNames(a.name, b.name)
	})
}

// exactFirst orders two groups of different kinds, a's kind given: the
// exact one first.
func exactFirst(aExact bool) int {
	if aExact {
		return -1
	}
	return 1
}
