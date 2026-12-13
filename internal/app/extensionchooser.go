package app

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/feature/extensions"
	"reflib/internal/conv"
	"reflib/internal/search"

	c "reflib/internal/contracts"
)

// The rows of an extension's chooser (board 205; ADR 0072): the library
// as the extension may see it, a folder at a time. The top is its library
// folders (every one when it was given all); below, the folders the
// browser lists (ShownChildren) and, for a file field, the folder's files
// by name. A folder not in the library, missing, hidden, under a
// never-send folder or, while that is not seen, marked NSFW is never
// listed, opened or found; a file is listed through the one query of the
// assistants' scope (assistantscope.go), so one the never-send rules hold
// back or the window hides is not listed, counted or found. Rows come a
// page at a time (api.ChooserPageRows).

// chooserWalkMost is how many folders a find of folders opens at most: it
// walks the folders below the open one, breadth first.
const chooserWalkMost = 2000

// chooserFileKey is a file's key among a chooser's rows: its ID after a
// colon, which no folder's name holds.
func chooserFileKey(id c.FileID) string { return ":" + strconv.FormatInt(int64(id), 10) }

// chooser is one read of a chooser's rows.
type chooser struct {
	k    *Core
	s    *assistantScope
	dirs []c.DirID // the library folders of the extension's scope; none when it sees nothing
	ask  extensions.ChooserAsk
	page api.ExtensionChooserPage
}

// extensionChooser answers a chooser's rows for an extension of scope.
func (k *Core) extensionChooser(ctx context.Context, scope []c.DirID, ask extensions.ChooserAsk) (api.ExtensionChooserPage, error) {
	s, err := k.scope(ctx, false)
	if err != nil {
		return api.ExtensionChooserPage{}, err
	}
	held := len(s.never) > 0 || len(s.tags) > 0
	if k.HidesNsfw() { // the chooser is drawn in the window
		if err := s.withoutNsfw(ctx); err != nil {
			return api.ExtensionChooserPage{}, err
		}
	}
	ch := &chooser{k: k, s: s, ask: ask, page: api.ExtensionChooserPage{
		Pick: ask.Pick, Scoped: len(scope) > 0, Held: held, Crumbs: []string{}, Items: []api.ExtensionChooserItem{},
	}}
	ch.dirs, _ = extensionDirs(s, scope)
	if ask.Open {
		if err := ch.open(ctx); err != nil {
			return api.ExtensionChooserPage{}, err
		}
	}
	err = ch.list(ctx)
	return ch.page, err
}

// open turns the first read into a listing: the folder the field's value
// lies in, the value picked; the top when it has none the extension may
// see.
func (ch *chooser) open(ctx context.Context) error {
	ch.ask.Query, ch.ask.After = "", 0
	value, err := ch.valueFolder(ctx)
	if err != nil || value == "" {
		ch.ask.Folder = ""
		return err
	}
	if ch.ask.Pick == api.ChooserFile {
		ch.ask.Folder, ch.page.Value = value, chooserFileKey(ch.ask.File)
		return nil
	}
	ch.ask.Folder, ch.page.Value = value[:max(strings.LastIndex(value, "/"), 0)], value
	return nil
}

// valueFolder is the folder the field's value names, as the chooser
// names folders: a folder field's folder, a file field's file's folder;
// "" when the extension may not see it.
func (ch *chooser) valueFolder(ctx context.Context) (string, error) {
	if ch.ask.Pick == api.ChooserFolder {
		d, ok, err := ch.folder(ctx, ch.ask.Folder)
		if err != nil || !ok {
			return "", err
		}
		return ch.s.shown(d.Path), nil
	}
	if ch.ask.File == 0 || len(ch.dirs) == 0 {
		return "", nil
	}
	seen, err := ch.k.Lib.QueryIDs(ctx, withOnly(ch.s.limited(c.Query{Dirs: ch.dirs, Recursive: true}), []c.FileID{ch.ask.File}))
	if err != nil || len(seen) == 0 {
		return "", err
	}
	files, err := ch.k.Lib.Files(ctx, seen)
	if err != nil || len(files) == 0 {
		return "", err
	}
	d, err := ch.k.Lib.Dir(ctx, files[0].Dir)
	if err != nil {
		return "", noRowIsNone(err)
	}
	ok, err := ch.sees(ctx, d)
	if err != nil || !ok {
		return "", err
	}
	return ch.s.shown(d.Path), nil
}

// noRowIsNone is nil for a row the library lacks, the error otherwise.
func noRowIsNone(err error) error {
	if errors.Is(err, c.ErrNoRow) {
		return nil
	}
	return err
}

// isRoot says whether a folder is a library folder.
func (ch *chooser) isRoot(id c.DirID) bool {
	return slices.ContainsFunc(ch.s.roots, func(r c.Dir) bool { return r.ID == id })
}

// listed says whether a folder, by its own row, may be a chooser's row:
// in the library, on disk, not hidden, not a never-send folder, not
// marked NSFW while that is not seen, and, a library folder, one of the
// extension's.
func (ch *chooser) listed(d c.Dir) bool {
	if !d.Library || d.Missing || d.Hidden || slices.Contains(ch.s.never, d.ID) || ch.s.noNsfw && d.NsfwBy != 0 {
		return false
	}
	return !ch.isRoot(d.ID) || slices.Contains(ch.dirs, d.ID)
}

// sees says whether the extension may see a folder: it and every folder
// up to its library folder may be listed, that library folder is one of
// the extension's, and no folder above it is a never-send folder.
func (ch *chooser) sees(ctx context.Context, d c.Dir) (bool, error) {
	rooted := false
	for up := d; ; {
		if slices.Contains(ch.s.never, up.ID) || !rooted && !ch.listed(up) {
			return false, nil
		}
		rooted = rooted || ch.isRoot(up.ID)
		if up.Parent == 0 {
			return rooted, nil
		}
		var err error
		if up, err = ch.k.Lib.Dir(ctx, up.Parent); err != nil {
			return false, noRowIsNone(err)
		}
	}
}

// folder is the folder a path names (its library folder's name, then the
// folders below it); false when the library has none or the extension may
// not see it.
func (ch *chooser) folder(ctx context.Context, path string) (c.Dir, bool, error) {
	d, err := ch.s.folderAt(ctx, path)
	if err != nil {
		return c.Dir{}, false, noRowIsNone(err)
	}
	ok, err := ch.sees(ctx, d)
	return d, ok, err
}

// top are the library folders the extension may see, as the library has
// them in order: the first level of its chooser. One whose name an
// earlier one has is left out, as a path would name the earlier one.
func (ch *chooser) top(ctx context.Context) ([]c.Dir, error) {
	var out []c.Dir
	for _, r := range ch.s.roots {
		if ch.s.byName[strings.ToLower(r.Name)].ID != r.ID {
			continue
		}
		ok, err := ch.sees(ctx, r)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, r)
		}
	}
	return out, nil
}

// children are the folders of d the extension may see, by name: the
// browser's own listing of it, less what the extension is not shown.
func (ch *chooser) children(ctx context.Context, d c.Dir) ([]c.Dir, error) {
	kids, err := ch.k.ShownChildren(ctx, d.ID)
	if err != nil {
		return nil, err
	}
	kids = slices.DeleteFunc(kids, func(kid c.Dir) bool { return !ch.listed(kid) })
	sortDirs(kids)
	return kids, nil
}

// sortDirs puts folders in order of name, then of path.
func sortDirs(dirs []c.Dir) {
	slices.SortFunc(dirs, func(a, b c.Dir) int {
		if by := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); by != 0 {
			return by
		}
		return strings.Compare(a.Path, b.Path)
	})
}

// list fills the page with the rows asked: the top's, a folder's, or
// those found below it.
func (ch *chooser) list(ctx context.Context) error {
	var open *c.Dir
	if ch.ask.Folder != "" {
		d, ok, err := ch.folder(ctx, ch.ask.Folder)
		if err != nil {
			return err
		}
		if !ok {
			return apierr.FolderUnknown()
		}
		open = &d
		ch.page.Folder = ch.s.shown(d.Path)
		ch.page.Crumbs = strings.Split(ch.page.Folder, "/")
	}
	dirs, files, err := ch.rows(ctx, open)
	if err != nil {
		return err
	}
	return ch.fill(ctx, open, dirs, files)
}

// rows are every row asked, before the page is cut: the folders, and the
// files by ID.
func (ch *chooser) rows(ctx context.Context, open *c.Dir) ([]c.Dir, []c.FileID, error) {
	if words := chooserWords(ch.ask.Query); strings.TrimSpace(ch.ask.Query) != "" {
		return ch.found(ctx, open, words)
	}
	if open == nil {
		dirs, err := ch.top(ctx)
		return dirs, nil, err
	}
	dirs, err := ch.children(ctx, *open)
	if err != nil || ch.ask.Pick != api.ChooserFile {
		return dirs, nil, err
	}
	files, err := ch.k.Lib.QueryIDs(ctx, ch.filesIn(open.ID))
	return dirs, files, err
}

// filesIn lists the files directly in a folder the extension may see, by
// name.
func (ch *chooser) filesIn(dir c.DirID) c.Query {
	q := ch.s.limited(c.Query{Dirs: []c.DirID{dir}, Recursive: true})
	q.Recursive = false
	q.Order = []c.SortBy{{Key: c.SortName, Ascending: true}}
	return q
}

// chooserWords are the words of a find field as the library's search
// takes them; a word without a letter or digit finds nothing to search
// for and is left out.
func chooserWords(query string) []c.SearchWord {
	var out []c.SearchWord
	for _, w := range strings.Fields(search.Fold(query)) {
		if word := (c.SearchWord{Text: w}); word.Indexed() {
			out = append(out, word)
		}
	}
	return out
}

// found are the rows whose names hold every word, below the open folder
// (the top: below every folder the extension may see): files for a file
// field, through the library's search; folders for a folder field.
func (ch *chooser) found(ctx context.Context, open *c.Dir, words []c.SearchWord) ([]c.Dir, []c.FileID, error) {
	if len(words) == 0 {
		return nil, nil, nil
	}
	from := []c.Dir{}
	if open != nil {
		from = append(from, *open)
	} else {
		top, err := ch.top(ctx)
		if err != nil {
			return nil, nil, err
		}
		from = top
	}
	if len(from) == 0 {
		return nil, nil, nil
	}
	if ch.ask.Pick != api.ChooserFile {
		dirs, err := ch.foundFolders(ctx, from, open == nil, words)
		return dirs, nil, err
	}
	q := ch.s.limited(c.Query{Dirs: conv.Map(from, func(d c.Dir) c.DirID { return d.ID }), Recursive: true})
	q.Words = words
	q.Order = []c.SortBy{{Key: c.SortName, Ascending: true}}
	files, err := ch.k.Lib.QueryIDs(ctx, q)
	return nil, files, err
}

// foundFolders are the folders below from whose names hold every word,
// from themselves too when they are the top's; at most chooserWalkMost
// folders are opened.
func (ch *chooser) foundFolders(ctx context.Context, from []c.Dir, withFrom bool, words []c.SearchWord) ([]c.Dir, error) {
	var out []c.Dir
	if withFrom {
		out = slices.DeleteFunc(slices.Clone(from), func(d c.Dir) bool { return !nameHolds(d.Name, words) })
	}
	queue := slices.Clone(from)
	for opened := 0; len(queue) > 0 && opened < chooserWalkMost; opened++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		kids, err := ch.children(ctx, queue[0])
		if err != nil {
			return nil, err
		}
		queue = append(queue[1:], kids...)
		for _, kid := range kids {
			if nameHolds(kid.Name, words) {
				out = append(out, kid)
			}
		}
	}
	sortDirs(out)
	return out, nil
}

// nameHolds says whether a name holds every word, as any part of it.
func nameHolds(name string, words []c.SearchWord) bool {
	folded := search.Fold(name)
	return !slices.ContainsFunc(words, func(w c.SearchWord) bool { return !strings.Contains(folded, w.Text) })
}

// fill cuts the page asked out of the rows and writes its items: the
// folders first, then the files.
func (ch *chooser) fill(ctx context.Context, open *c.Dir, dirs []c.Dir, files []c.FileID) error {
	ch.page.Folders, ch.page.Files = len(dirs), len(files)
	n := len(dirs) + len(files)
	from := min(max(ch.ask.After, 0), n)
	to := min(from+api.ChooserPageRows, n)
	if to < n {
		ch.page.After = to
	}
	if from < len(dirs) {
		if err := ch.folderItems(ctx, open, dirs[from:min(to, len(dirs))]); err != nil {
			return err
		}
	}
	return ch.fileItems(ctx, open, files[max(from-len(dirs), 0):max(to-len(dirs), 0)])
}

// detail is where a found row lies below the open folder: its folder's
// path from there, "" directly in it, and for a listing.
func (ch *chooser) detail(open *c.Dir, shownDir string) string {
	if strings.TrimSpace(ch.ask.Query) == "" {
		return ""
	}
	if open == nil {
		return shownDir
	}
	return strings.TrimPrefix(strings.TrimPrefix(shownDir, ch.page.Folder), "/")
}

// folderItems adds the folders as rows, each with the files directly in
// it that the extension may see.
func (ch *chooser) folderItems(ctx context.Context, open *c.Dir, dirs []c.Dir) error {
	for _, d := range dirs {
		q := ch.filesIn(d.ID)
		q.Order = nil
		count, err := ch.k.Lib.CountQuery(ctx, q)
		if err != nil {
			return err
		}
		path := ch.s.shown(d.Path)
		ch.page.Items = append(ch.page.Items, api.ExtensionChooserItem{
			Key: path, Name: d.Name, Kind: api.ChooserFolder, Count: count, Path: path,
			Detail: ch.detail(open, path[:max(strings.LastIndex(path, "/"), 0)]),
		})
	}
	return nil
}

// fileItems adds the files as rows, in the order of ids.
func (ch *chooser) fileItems(ctx context.Context, open *c.Dir, ids []c.FileID) error {
	if len(ids) == 0 {
		return nil
	}
	rows, err := ch.k.Lib.Files(ctx, ids)
	if err != nil {
		return err
	}
	byID := conv.Keyed(rows, func(f c.File) c.FileID { return f.ID })
	for _, id := range ids {
		f, ok := byID[id]
		if !ok {
			continue
		}
		path, err := ch.s.pathOf(ctx, f)
		if err != nil {
			return err
		}
		shown := ch.s.shown(path)
		ch.page.Items = append(ch.page.Items, api.ExtensionChooserItem{
			Key: chooserFileKey(id), Name: f.Name, Kind: api.ChooserFile, File: int64(id), ThumbV: ch.k.FileRow(f).ThumbV,
			Path: shown, Detail: ch.detail(open, shown[:max(strings.LastIndex(shown, "/"), 0)]),
		})
	}
	return nil
}
