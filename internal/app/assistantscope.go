package app

import (
	"context"
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"reflib/internal/conv"
	"reflib/internal/mcp"

	c "reflib/internal/contracts"
)

// What an assistant may see (ADR 0028): the files of the library folders
// on disk, not hidden, not below a hidden or excluded folder, not under a
// never-send folder and not carrying a never-send tag. The rule is one
// query, so pages and counts are right, and each answer is checked
// against it again before it leaves.

// The settings' keys.
const (
	keyAssistantAccess = "assistant.access" // mcp.Access
	keyNeverSend       = "privacy.neverSend"
)

// neverSend is the never-send rules as stored: folders by path (a folder
// and everything below it), tags by ID (with every other name they have).
type neverSend struct {
	Folders []string  `json:"folders"`
	Tags    []c.TagID `json:"tags"`
	// NsfwSent says the owner took NSFW off the list; until then it is on
	// it, so a marked file, and one in a marked folder, is never sent (ADR
	// 0079).
	NsfwSent bool `json:"nsfwSent,omitempty"`
}

// assistantAccess is the stored access, Off until the owner chooses.
func (k *Core) assistantAccess(ctx context.Context) (mcp.Access, error) {
	a, err := readSettingOr(ctx, k.Lib, keyAssistantAccess, mcp.Access{Level: mcp.AccessOff})
	if a.Level != mcp.AccessRead && a.Level != mcp.AccessTag {
		a.Level = mcp.AccessOff
	}
	if a.Off == nil {
		a.Off = []string{}
	}
	return a, err
}

// neverSendRules are the stored never-send rules.
func (k *Core) neverSendRules(ctx context.Context) (neverSend, error) {
	r, err := readSetting[neverSend](ctx, k.Lib, keyNeverSend)
	if err != nil {
		return r, err
	}
	nsfw, err := k.Lib.NsfwTag(ctx)
	r.Tags = slices.DeleteFunc(r.Tags, func(t c.TagID) bool { return t == nsfw })
	if err == nil && !r.NsfwSent {
		r.Tags = append([]c.TagID{nsfw}, r.Tags...)
	}
	return r, err
}

// assistantScope is what an assistant sees, worked out for one call.
type assistantScope struct {
	k      *Core
	roots  []c.Dir   // the library folders
	never  []c.DirID // the never-send folders the library has
	tags   map[c.TagID]bool
	base   c.Query // every file the assistant may see
	byName map[string]c.Dir
	// owner is the command line's scope (ADR 0028): no never-send rule,
	// hidden files as the browser shows them, and full paths too.
	owner bool
	// noNsfw says no file that counts as NSFW is seen, nor a folder marked so.
	noNsfw bool
	// dirs are the folders' full paths, read once in a call.
	dirs map[c.DirID]string
}

// scope is the scope of the assistant's calls, or of the owner's. What the
// window does not show marked NSFW an assistant does not see either,
// whatever the never-send rules say; the owner's own calls hide nothing.
func (a *Assistant) scope(ctx context.Context) (*assistantScope, error) {
	s, err := a.k.scope(ctx, a.owner)
	if err == nil && a.extension {
		s.keepTo(a.within)
	}
	if err != nil || a.owner || !a.k.HidesNsfw() {
		return s, err
	}
	return s, s.withoutNsfw(ctx)
}

// keepTo keeps the scope to an extension's library folders (none for
// all): the other library folders are no longer its roots, so no search,
// name or path reaches them. With folders named of which none is a
// library folder now, nothing is in scope.
func (s *assistantScope) keepTo(scope []c.DirID) {
	dirs, _ := extensionDirs(s, scope)
	s.roots = slices.DeleteFunc(slices.Clone(s.roots), func(d c.Dir) bool { return !slices.Contains(dirs, d.ID) })
	s.byName = map[string]c.Dir{}
	for _, r := range s.roots {
		if s.noNsfw && r.NsfwBy != 0 {
			continue
		}
		if _, taken := s.byName[strings.ToLower(r.Name)]; !taken {
			s.byName[strings.ToLower(r.Name)] = r
		}
	}
	s.base = s.limited(c.Query{})
}

// withoutNsfw leaves everything that counts as NSFW out of the scope: the
// files, the folders and the tag's name.
func (s *assistantScope) withoutNsfw(ctx context.Context) error {
	tag, err := s.k.Lib.NsfwTag(ctx)
	if err != nil {
		return err
	}
	s.noNsfw, s.tags[tag] = true, true
	s.roots = slices.DeleteFunc(s.roots, func(d c.Dir) bool { return d.NsfwBy != 0 })
	maps.DeleteFunc(s.byName, func(_ string, d c.Dir) bool { return d.NsfwBy != 0 })
	s.base = s.limited(c.Query{})
	return nil
}

// scope reads the library folders and the rules once for a call; the
// owner's has no rule.
func (k *Core) scope(ctx context.Context, owner bool) (*assistantScope, error) {
	roots, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return nil, err
	}
	var rules neverSend
	if !owner {
		if rules, err = k.neverSendRules(ctx); err != nil {
			return nil, err
		}
	}
	s := &assistantScope{
		k: k, roots: roots, tags: conv.Set(rules.Tags), byName: map[string]c.Dir{},
		owner: owner, dirs: map[c.DirID]string{},
	}
	for _, path := range rules.Folders {
		if d, err := k.Lib.DirByPath(ctx, path); err == nil {
			s.never = append(s.never, d.ID)
		} else if !errors.Is(err, c.ErrNoRow) {
			return nil, err
		}
	}
	for _, r := range roots {
		if _, taken := s.byName[strings.ToLower(r.Name)]; !taken {
			s.byName[strings.ToLower(r.Name)] = r
		}
	}
	nsfw, err := k.Lib.NsfwTag(ctx)
	if err != nil {
		return nil, err
	}
	if s.tags[nsfw] { // the rule holds back the files of marked folders too
		return s, s.withoutNsfw(ctx)
	}
	s.base = s.limited(c.Query{})
	return s, nil
}

// limited is q kept to what the assistant may see: below the library
// folders (or the folder given, which must be among them), no missing,
// hidden or never-send file, whatever else q asks.
func (s *assistantScope) limited(q c.Query) c.Query {
	if len(q.Dirs) == 0 || !q.Recursive {
		q.Dirs = conv.Map(s.roots, func(d c.Dir) c.DirID { return d.ID })
	}
	if len(q.Dirs) == 0 {
		q.Dirs = []c.DirID{-1} // no library folder: nothing
	}
	q.Recursive, q.InLibrary, q.WholeLibrary = true, true, false
	q.ShowHidden, q.Missing, q.Collection = s.owner && s.k.ShowsHidden(), false, 0
	q.TagStates = nil
	q.NotUnder = append(slices.Clone(q.NotUnder), s.never...)
	for tag := range s.tags {
		q.NoTags = append(q.NoTags, tag)
	}
	if s.noNsfw && q.Nsfw == c.NsfwOnly {
		q.Dirs = []c.DirID{-1} // asked for what is never seen: nothing
	}
	if s.noNsfw {
		q.Nsfw = c.NsfwHide
	}
	return q
}

// visible are those of the files the assistant may see, in their order.
func (s *assistantScope) visible(ctx context.Context, ids []c.FileID) ([]c.FileID, error) {
	if len(ids) == 0 {
		return []c.FileID{}, nil
	}
	q := s.base
	q.Only = ids
	seen, err := s.k.Lib.QueryIDs(ctx, q)
	if err != nil {
		return nil, err
	}
	in := conv.Set(seen)
	return slices.DeleteFunc(slices.Clone(ids), func(id c.FileID) bool { return !in[id] }), nil
}

// tagShown says a tag may be named to an assistant.
func (s *assistantScope) tagShown(id c.TagID) bool { return !s.tags[id] }

// rootOf is the library folder a full path is in.
func (s *assistantScope) rootOf(path string) (c.Dir, bool) {
	best, found := c.Dir{}, false
	for _, r := range s.roots {
		if c.Within(path, r.Path) && (!found || len(r.Path) > len(best.Path)) {
			best, found = r, true
		}
	}
	return best, found
}

// shown is a full path as the assistant sees it: from its library folder
// down, under the folder's name, with forward slashes.
func (s *assistantScope) shown(path string) string {
	root, ok := s.rootOf(path)
	if !ok {
		return filepath.Base(path)
	}
	rel, err := filepath.Rel(root.Path, path)
	if err != nil || rel == "." {
		return root.Name
	}
	return root.Name + "/" + filepath.ToSlash(rel)
}

// fileNamed is the file a call names: by its ref, or by its path from a
// library folder down. A file the assistant may not see is not found,
// as one that does not exist.
func (s *assistantScope) fileNamed(ctx context.Context, name string) (c.FileID, error) {
	id, err := s.lookUp(ctx, strings.TrimSpace(name))
	if err != nil || id == 0 {
		return 0, notFoundOr(err, name)
	}
	seen, err := s.visible(ctx, []c.FileID{id})
	if err != nil {
		return 0, err
	}
	if len(seen) == 0 {
		return 0, mcp.NotFound(name)
	}
	return id, nil
}

// lookUp finds a file by ref or path, seen or not; 0 for none. The
// owner's scope also takes a full path.
func (s *assistantScope) lookUp(ctx context.Context, name string) (c.FileID, error) {
	if ref, err := strconv.ParseInt(name, 10, 64); err == nil {
		return c.FileID(ref), nil
	}
	if s.owner && filepath.IsAbs(name) {
		return s.fileIn(ctx, filepath.Dir(name), filepath.Base(name))
	}
	parts := strings.Split(strings.ReplaceAll(name, `\`, "/"), "/")
	root, ok := s.byName[strings.ToLower(parts[0])]
	if !ok || len(parts) < 2 || slices.ContainsFunc(parts, badPart) {
		return 0, nil
	}
	return s.fileIn(ctx, filepath.Join(append([]string{root.Path}, parts[1:len(parts)-1]...)...), parts[len(parts)-1])
}

// badPart is a part of a path that would leave the folder it names.
func badPart(p string) bool { return p == ".." || p == "." || p == "" }

// fileIn is the file of a name in a folder, by its full path; 0 for none.
func (s *assistantScope) fileIn(ctx context.Context, dirPath, name string) (c.FileID, error) {
	dir, err := s.k.Lib.DirByPath(ctx, dirPath)
	if err != nil {
		return 0, err
	}
	names, err := s.k.Lib.FileNames(ctx, dir.ID)
	if err != nil {
		return 0, err
	}
	for _, f := range names {
		if strings.EqualFold(f.Name, name) {
			return f.ID, nil
		}
	}
	return 0, nil
}

// folderNamed is a folder a search or a listing is kept to, by its path
// from a library folder down (or, the owner's, its full path): one in the
// library, not hidden and not below a hidden one (unless the browser
// shows hidden ones, for the owner).
func (s *assistantScope) folderNamed(ctx context.Context, name string) (c.Dir, error) {
	d, err := s.folderAt(ctx, name)
	if err != nil {
		return c.Dir{}, notFoundOr(err, name)
	}
	if s.noNsfw && d.NsfwBy != 0 {
		return c.Dir{}, mcp.NotFound(name)
	}
	hiddenShown := s.owner && s.k.ShowsHidden()
	for up := d; ; {
		if !up.Library || up.Missing || (up.Hidden && !hiddenShown) {
			return c.Dir{}, mcp.NotFound(name)
		}
		if slices.ContainsFunc(s.roots, func(r c.Dir) bool { return r.ID == up.ID }) {
			return d, nil
		}
		if up, err = s.k.Lib.Dir(ctx, up.Parent); err != nil {
			return c.Dir{}, notFoundOr(err, name)
		}
	}
}

// folderAt is the folder a name means, in the library or not.
func (s *assistantScope) folderAt(ctx context.Context, name string) (c.Dir, error) {
	if s.owner && filepath.IsAbs(name) {
		return s.k.Lib.DirByPath(ctx, c.CleanDirPath(name))
	}
	parts := strings.Split(strings.Trim(strings.ReplaceAll(name, `\`, "/"), "/"), "/")
	root, ok := s.byName[strings.ToLower(parts[0])]
	if !ok || slices.ContainsFunc(parts, badPart) {
		return c.Dir{}, c.ErrNoRow
	}
	return s.k.Lib.DirByPath(ctx, filepath.Join(append([]string{root.Path}, parts[1:]...)...))
}

// notFoundOr is not_found for a missing row, the error otherwise.
func notFoundOr(err error, name string) error {
	if err == nil || errors.Is(err, c.ErrNoRow) {
		return mcp.NotFound(name)
	}
	return err
}

// filesNamed are the files a write names, each seen; the first not
// found refuses the write.
func (s *assistantScope) filesNamed(ctx context.Context, names []string) ([]int64, error) {
	if len(names) == 0 {
		return nil, mcp.Fail(mcp.CodeInvalid, "no files named")
	}
	out := make([]int64, 0, len(names))
	for _, name := range names {
		id, err := s.fileNamed(ctx, name)
		if err != nil {
			return nil, err
		}
		out = append(out, int64(id))
	}
	return conv.Distinct(out), nil
}

// refsChunk is how many files refs reads at a time: a listing of the
// command line may name every file of the library.
const refsChunk = 2000

// refs are the files as an answer names them, each checked again against
// the rules, in order: a file the rules now leave out is dropped.
func (s *assistantScope) refs(ctx context.Context, ids []c.FileID) ([]mcp.FileRef, error) {
	vocab, err := s.k.Vocabulary(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]mcp.FileRef, 0, len(ids))
	for chunk := range slices.Chunk(ids, refsChunk) {
		refs, err := s.refsOf(ctx, chunk, vocab)
		if err != nil {
			return nil, err
		}
		out = append(out, refs...)
	}
	return out, nil
}

// refsOf is refs of one chunk.
func (s *assistantScope) refsOf(ctx context.Context, ids []c.FileID, vocab map[c.TagID]c.Tag) ([]mcp.FileRef, error) {
	seen, err := s.visible(ctx, ids)
	if err != nil {
		return nil, err
	}
	files, err := s.k.Lib.Files(ctx, seen)
	if err != nil {
		return nil, err
	}
	on, err := s.k.Lib.TagsOf(ctx, seen)
	if err != nil {
		return nil, err
	}
	out := make([]mcp.FileRef, 0, len(files))
	for _, f := range files {
		ref, err := s.ref(ctx, f, s.tagNames(on[f.ID], vocab))
		if err != nil {
			return nil, err
		}
		out = append(out, ref)
	}
	return out, nil
}

// pathOf is a file's full path, its folder's read once in a call.
func (s *assistantScope) pathOf(ctx context.Context, f c.File) (string, error) {
	dir, ok := s.dirs[f.Dir]
	if !ok {
		d, err := s.k.Lib.Dir(ctx, f.Dir)
		if err != nil {
			return "", err
		}
		dir, s.dirs[f.Dir] = d.Path, d.Path
	}
	return filepath.Join(dir, f.Name), nil
}

// ref is one file as an answer names it; the owner's with its full path.
func (s *assistantScope) ref(ctx context.Context, f c.File, tags []string) (mcp.FileRef, error) {
	path, err := s.pathOf(ctx, f)
	if err != nil {
		return mcp.FileRef{}, err
	}
	shown := s.shown(path)
	folder := shown[:max(strings.LastIndex(shown, "/"), 0)]
	ref := mcp.FileRef{
		Ref: int64(f.ID), Path: shown, Name: f.Name, Folder: folder, Kind: string(f.Kind), Size: f.Size,
		Added: f.CreatedAt.UTC().Format(time.RFC3339), Modified: f.ModifiedAt.UTC().Format(time.RFC3339),
		Width: f.Width, Height: f.Height, Tags: tags,
	}
	if s.owner {
		ref.FullPath = path
	}
	return ref, nil
}

// tagNames are the names of tags that may be named, sorted.
func (s *assistantScope) tagNames(ids []c.TagID, vocab map[c.TagID]c.Tag) []string {
	out := []string{}
	for _, id := range ids {
		if t, ok := vocab[id]; ok && s.tagShown(id) {
			out = append(out, t.Name)
		}
	}
	slices.SortFunc(out, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
	return out
}
