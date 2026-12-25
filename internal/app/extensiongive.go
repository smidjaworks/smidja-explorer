package app

import (
	"context"
	"encoding/json"
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/conv"
	"reflib/internal/exchange/facts"
	"reflib/internal/extensions"
	"reflib/internal/sources"

	c "reflib/internal/contracts"
)

// What an extension is given (profiles/explorer.md §2, step 3.1): the
// files of its scope (its library folders, none for all), each as the
// public file with the parts its grant names; a file the never-send rules
// hold back as its ref and kind with held; a file outside the scope never
// named. Metadata, location, thumbnail and preview are made only when
// granted (extensiongiveparts.go, step 2.3), each within the schema's
// limits (extensiongivelimits.go).

// giveExtension builds the given files of ids for an extension of scope
// and grant, in the order of ids.
func (k *Core) giveExtension(ctx context.Context, scope []c.DirID, grant extensions.Grant, ids []c.FileID) ([]extensions.GivenFile, error) {
	s, err := k.extensionScope(ctx)
	if err != nil {
		return nil, err
	}
	dirs, some := extensionDirs(s, scope)
	if !some {
		return []extensions.GivenFile{}, nil // none of its folders is a library folder now
	}
	inScope, err := k.Lib.QueryIDs(ctx, c.Query{Dirs: dirs, Recursive: true, InLibrary: true, Only: ids})
	if err != nil || len(inScope) == 0 {
		return []extensions.GivenFile{}, err
	}
	free, err := k.Lib.QueryIDs(ctx, withOnly(s.limited(c.Query{Dirs: dirs, Recursive: true}), inScope))
	if err != nil {
		return nil, err
	}
	g := &giving{k: k, s: s, grant: grant, free: conv.Set(free), pass: sources.Reader{Lib: k.Lib, Files: k.Files, Language: k.ShownLanguage}.NewPass()}
	return g.files(ctx, ids, conv.Set(inScope))
}

// extensionScope is what extensions see: the assistants' scope, and, as
// for them, nothing the window does not show marked NSFW, whatever the
// never-send rules say (ADR 0072).
func (k *Core) extensionScope(ctx context.Context) (*assistantScope, error) {
	s, err := k.scope(ctx, false)
	if err != nil || !k.HidesNsfw() {
		return s, err
	}
	return s, s.withoutNsfw(ctx)
}

// extensionMayGive answers which of ids an extension of scope may be given
// now (extensions.MayGive): giveExtension's files not held back, with
// nothing made of them.
func (k *Core) extensionMayGive(ctx context.Context, scope []c.DirID, ids []c.FileID) (map[c.FileID]bool, error) {
	s, err := k.extensionScope(ctx)
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	dirs, some := extensionDirs(s, scope)
	if !some {
		return nil, nil // none of its folders is a library folder now
	}
	free, err := k.Lib.QueryIDs(ctx, withOnly(s.limited(c.Query{Dirs: dirs, Recursive: true}), ids))
	return conv.Set(free), err
}

// extensionHeldBack answers which of ids no extension is told of
// (extensions.HeldBack), whatever its folders, and the tags never named. A
// file missing on disk is judged as it was before it went.
func (k *Core) extensionHeldBack(ctx context.Context, ids []c.FileID) (map[c.FileID]bool, map[c.TagID]bool, error) {
	s, err := k.extensionScope(ctx)
	if err != nil {
		return nil, nil, err
	}
	if len(ids) == 0 {
		return nil, s.tags, nil
	}
	held := conv.Set(ids)
	for _, missing := range []bool{false, true} {
		q := withOnly(s.limited(c.Query{}), ids)
		q.Missing = missing
		free, err := k.Lib.QueryIDs(ctx, q)
		if err != nil {
			return nil, nil, err
		}
		for _, id := range free {
			delete(held, id)
		}
	}
	return held, s.tags, nil
}

// neverUnder says whether a folder is a never-send folder or lies below
// one.
func (s *assistantScope) neverUnder(ctx context.Context, d c.Dir) (bool, error) {
	for up := d; len(s.never) > 0; {
		if slices.Contains(s.never, up.ID) {
			return true, nil
		}
		if up.Parent == 0 {
			return false, nil
		}
		var err error
		if up, err = s.k.Lib.Dir(ctx, up.Parent); err != nil {
			return false, noRowIsNone(err)
		}
	}
	return false, nil
}

// withOnly is q kept to ids.
func withOnly(q c.Query, ids []c.FileID) c.Query {
	q.Only = ids
	return q
}

// extensionDirs are the library folders of a scope: those named that the
// library has, or every one for none; false when it names folders and
// none of them is a library folder now, so nothing is in scope.
func extensionDirs(s *assistantScope, scope []c.DirID) ([]c.DirID, bool) {
	roots := conv.Map(s.roots, func(d c.Dir) c.DirID { return d.ID })
	if len(scope) == 0 {
		return roots, true
	}
	out := slices.DeleteFunc(slices.Clone(scope), func(d c.DirID) bool { return !slices.Contains(roots, d) })
	return out, len(out) > 0
}

// giving is one call's files being given.
type giving struct {
	k     *Core
	s     *assistantScope
	grant extensions.Grant
	free  map[c.FileID]bool // in scope, not held back
	pass  *sources.Pass
}

// files are the given files of ids in scope, in order.
func (g *giving) files(ctx context.Context, ids []c.FileID, inScope map[c.FileID]bool) ([]extensions.GivenFile, error) {
	ids = slices.DeleteFunc(slices.Clone(ids), func(id c.FileID) bool { return !inScope[id] })
	rows, err := g.k.Lib.Files(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := conv.Keyed(rows, func(f c.File) c.FileID { return f.ID })
	fs, err := g.k.factsOf(ctx, slices.DeleteFunc(slices.Clone(ids), func(id c.FileID) bool { return !g.free[id] }),
		factsWant{names: true, modelDescription: extensions.Allowed(g.grant, extensions.PermDescription)})
	if err != nil {
		return nil, err
	}
	factsOf := conv.Keyed(fs, func(f facts.File) c.FileID { return f.ID })
	out := make([]extensions.GivenFile, 0, len(ids))
	for _, id := range ids {
		f, ok := byID[id]
		if !ok {
			continue
		}
		if !g.free[id] {
			out = append(out, extensions.GivenFile{Ref: int64(id), Kind: string(f.Kind), Held: true})
			continue
		}
		file, err := g.one(ctx, f, factsOf[id])
		if err != nil {
			return nil, err
		}
		out = append(out, extensions.Give(file, g.grant))
	}
	return out, nil
}

// one is a file with every part the app knows of it; Give keeps those
// granted.
func (g *giving) one(ctx context.Context, f c.File, fa facts.File) (extensions.GivenFile, error) {
	path, err := g.s.pathOf(ctx, f)
	if err != nil {
		return extensions.GivenFile{}, err
	}
	shown := g.s.shown(path)
	out := extensions.GivenFile{
		Ref: int64(f.ID), Path: shown, Name: f.Name, Folder: shown[:max(strings.LastIndex(shown, "/"), 0)],
		Kind: string(f.Kind), Size: f.Size, Added: f.CreatedAt.UTC(), Modified: f.ModifiedAt.UTC(),
		Width: f.Width, Height: f.Height, Tags: g.tagNames(fa), MD5: givenMD5(fa.MD5), Note: cutGiven(fa.Note, givenText),
		FullPath: path, FileURL: fileURL(path),
	}
	if d := fa.Description; d != nil && d.Text != "" {
		out.Description = &extensions.Description{Text: cutGiven(d.Text, givenText), Model: cutGiven(d.Model, givenModel)}
	}
	if extensions.Allowed(g.grant, extensions.PermSources) {
		g.sourcesOf(ctx, &out, fa, path)
	}
	g.moreParts(ctx, &out, f, path)
	return out, nil
}

// tagNames are a file's confirmed tags that may be named, sorted.
func (g *giving) tagNames(fa facts.File) []string {
	out := []string{}
	for _, t := range fa.Confirmed() {
		if g.s.tagShown(t.ID) {
			out = append(out, cutGiven(t.Name, givenName))
		}
	}
	slices.SortFunc(out, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
	return conv.First(out, givenTags)
}

// sourcesOf puts into out where the file came from: the origin, the
// settled sources, and its sidecars read now.
func (g *giving) sourcesOf(ctx context.Context, out *extensions.GivenFile, fa facts.File, path string) {
	if o := fa.Origin; o != nil {
		out.Origin = givenOrigin(o.HostURL, o.ReferrerURL)
	}
	if b, err := json.Marshal(facts.ShapeSources(fa, "")); err == nil {
		out.Sources = b
	}
	for _, sc := range conv.First(g.pass.Sidecars(ctx, path), givenSidecars) {
		names := conv.Map(conv.First(sc.Names, givenNames), func(t c.RawTag) string { return cutGiven(t.Text, givenName) })
		out.Sidecars = append(out.Sidecars, extensions.Sidecar{
			Name: cutGiven(sc.Name, givenFileName), Site: cutGiven(sc.Site, givenSite),
			PostURL: givenAddress(sc.PostURL, givenLink), Artist: cutGiven(sc.Artist, givenArtist), Names: names,
		})
	}
}

// fileURL is a path's file:/// address.
func fileURL(path string) string {
	return (&url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(path)}).String()
}

// extensionFolder is a folder as a folder command gives it, and the files
// under it within the scope, in path order. A never-send folder, or one
// below it, is not named.
func (k *Core) extensionFolder(ctx context.Context, scope []c.DirID, dir c.DirID) (extensions.Folder, []c.FileID, error) {
	s, err := k.extensionScope(ctx)
	if err != nil {
		return extensions.Folder{}, nil, err
	}
	d, err := k.Lib.Dir(ctx, dir)
	if err != nil {
		return extensions.Folder{}, nil, apierr.Store(err, apierr.FolderUnknown())
	}
	root, ok := s.rootOf(d.Path)
	dirs, _ := extensionDirs(s, scope) // none when nothing is in scope
	never, err := s.neverUnder(ctx, d)
	if err != nil {
		return extensions.Folder{}, nil, err
	}
	if !ok || never || !slices.Contains(dirs, root.ID) || s.noNsfw && d.NsfwBy != 0 {
		return extensions.Folder{}, nil, errOutsideScope(d.Path)
	}
	under, err := k.Lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{dir}, Recursive: true, InLibrary: true})
	if err != nil {
		return extensions.Folder{}, nil, err
	}
	ids, err := k.inPathOrder(ctx, s, under)
	folder := extensions.Folder{Path: s.shown(d.Path), Name: d.Name, Files: len(ids)}
	return folder, ids, err
}

// inPathOrder are ids by their full paths.
func (k *Core) inPathOrder(ctx context.Context, s *assistantScope, ids []c.FileID) ([]c.FileID, error) {
	type placed struct {
		id   c.FileID
		path string
	}
	all := make([]placed, 0, len(ids))
	for chunk := range slices.Chunk(ids, refsChunk) {
		rows, err := k.Lib.Files(ctx, chunk)
		if err != nil {
			return nil, err
		}
		for _, f := range rows {
			path, err := s.pathOf(ctx, f)
			if err != nil {
				return nil, err
			}
			all = append(all, placed{f.ID, strings.ToLower(path)})
		}
	}
	slices.SortFunc(all, func(a, b placed) int { return strings.Compare(a.path, b.path) })
	return conv.Map(all, func(p placed) c.FileID { return p.id }), nil
}

// errOutsideScope refuses a folder an extension may not see.
func errOutsideScope(path string) error {
	return apierr.New(api.APIInvalid, api.ReasonExtensionScope, "The folder is outside the extension's scope: "+path,
		map[string]string{"path": path})
}
