package app

import (
	"context"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/mcp"
	"reflib/internal/shape"

	c "reflib/internal/contracts"
)

// favouritesName is Favourites' name to an assistant and at a terminal:
// the built-in collection has none of its own, the window words it.
const favouritesName = "Favourites"

// Status is the library and its background work, as the Queue shows it.
func (a *Assistant) Status(ctx context.Context) (shape.Status, error) {
	info, err := a.Info(ctx)
	if err != nil {
		return shape.Status{}, err
	}
	jobs, err := a.k.JobStatus(ctx)
	if err != nil {
		return shape.Status{}, err
	}
	return shapeStatus(info.Library, a.k.Background(), jobs), nil
}

// Collections are the owner's collections, each with how many of its files
// the assistant may see.
func (a *Assistant) Collections(ctx context.Context) (shape.Collections, error) {
	s, err := a.scope(ctx)
	if err != nil {
		return shape.Collections{}, err
	}
	all, err := a.k.Lib.Collections(ctx, a.k.Nsfw())
	if err != nil {
		return shape.Collections{}, err
	}
	out := shape.Collections{Collections: []shape.Collection{}}
	for _, col := range all {
		files, err := a.collectionFiles(ctx, s, col.ID)
		if err != nil {
			return shape.Collections{}, err
		}
		out.Collections = append(out.Collections, shape.Collection{
			Name: collectionName(col), Favourites: col.Builtin == c.BuiltinFavourites, Files: len(files),
		})
	}
	return out, nil
}

// collectionFiles are the files of a collection the assistant may see, in
// the owner's order.
func (a *Assistant) collectionFiles(ctx context.Context, s *assistantScope, id c.CollectionID) ([]c.FileID, error) {
	ids, err := a.k.Lib.CollectionFiles(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.visible(ctx, ids)
}

// collectionName is a collection's name as an assistant reads it.
func collectionName(col c.Collection) string {
	if col.Builtin == c.BuiltinFavourites {
		return favouritesName
	}
	return col.Name
}

// collectionNamed is the collection of a name, Favourites by its name;
// another is refused, with the names there are.
func (a *Assistant) collectionNamed(ctx context.Context, name string) (c.Collection, error) {
	all, err := a.k.Lib.Collections(ctx, a.k.Nsfw())
	if err != nil {
		return c.Collection{}, err
	}
	for _, col := range all {
		if strings.EqualFold(collectionName(col), strings.TrimSpace(name)) {
			return col, nil
		}
	}
	return c.Collection{}, &mcp.Error{
		Code: mcp.CodeNotFound, Message: "no collection of that name", Name: name, Closest: conv.Map(all, collectionName),
	}
}

// inCollection keeps a search to the files of a collection, when one is
// named: those of them in the scope, by the query's own order.
func (a *Assistant) inCollection(ctx context.Context, s *assistantScope, q c.Query, name string) (c.Query, error) {
	if name == "" {
		return q, nil
	}
	col, err := a.collectionNamed(ctx, name)
	if err != nil {
		return q, err
	}
	ids, err := a.k.Lib.CollectionFiles(ctx, col.ID)
	if err != nil {
		return q, err
	}
	if len(ids) == 0 {
		ids = []c.FileID{-1} // an empty collection: nothing
	}
	if len(q.Only) > 0 {
		in := conv.Set(ids)
		ids = slices.DeleteFunc(slices.Clone(q.Only), func(id c.FileID) bool { return !in[id] })
	}
	q.Only = ids
	return s.limited(q), nil
}

// AddToCollection puts files in a collection the owner made, as one step
// naming the client.
func (a *Assistant) AddToCollection(ctx context.Context, args mcp.CollectionArgs) (shape.CollectionWrite, error) {
	if !a.owner && len(args.Files) > writeMax {
		return shape.CollectionWrite{}, mcp.Fail(mcp.CodeInvalid, "at most 100 files at a time")
	}
	s, err := a.scope(ctx)
	if err != nil {
		return shape.CollectionWrite{}, err
	}
	files, err := s.filesNamed(ctx, args.Files)
	if err != nil {
		return shape.CollectionWrite{}, err
	}
	col, err := a.collectionNamed(ctx, args.Collection)
	if err != nil {
		return shape.CollectionWrite{}, err
	}
	res, err := a.k.AddToCollection(ctx, int64(col.ID), files)
	if err != nil {
		return shape.CollectionWrite{}, err
	}
	return shape.CollectionWrite{Files: len(files), Collection: collectionName(col), Changed: res.Added}, nil
}

// groupOf is the file group a file is in, naming only the files the
// assistant may see, and those files; nil for none.
func (a *Assistant) groupOf(ctx context.Context, s *assistantScope, id c.FileID) (*shape.Group, []c.FileID, error) {
	groups, err := a.k.Lib.FileGroups(ctx, []c.FileID{id})
	if err != nil {
		return nil, nil, err
	}
	g, ok := groups[id]
	if !ok {
		return nil, nil, nil
	}
	roles := map[c.FileID]c.GroupPart{}
	ids := []c.FileID{g.Lead}
	for _, p := range g.Parts {
		roles[p.File], ids = p, append(ids, p.File)
	}
	seen, err := s.visible(ctx, ids)
	if err != nil || len(seen) < 2 {
		return nil, nil, err
	}
	refs, err := s.refs(ctx, seen)
	if err != nil {
		return nil, nil, err
	}
	out := &shape.Group{Files: []shape.GroupFile{}}
	for _, r := range refs {
		gf := shape.GroupFile{Path: r.Path, Role: api.GroupLead}
		if p, ok := roles[c.FileID(r.Ref)]; ok {
			gf.Role, gf.Label = string(p.Role), p.Label
		} else {
			out.Lead = r.Path
		}
		out.Files = append(out.Files, gf)
	}
	return out, conv.Map(refs, func(r mcp.FileRef) c.FileID { return c.FileID(r.Ref) }), nil
}
