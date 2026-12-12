package folderimport

import (
	"cmp"
	"context"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// Looking through a folder before copying from it (ADR 0050 §9, boards 54
// and 55): its files through Files, in a set order, and the MD5 of those
// that need one. Nothing is written.

// found is one file a look found.
type found struct {
	path string
	rel  string // from the folder looked through
	size int64
	md5  string // read only where the plan needs it
}

// walked is what a look found below a folder.
type walked struct {
	files   []found
	folders []string // relative, parents first
	leftOut int      // excluded folders, not walked
}

// walkBelow walks root through Files: every file below it, root's own only
// with own. Hidden files and folders are left out while they are not
// shown, links are not followed, and inside a library folder an excluded
// folder or name is left out as the browser leaves it out (Q10, Q17); a
// picture's companions are left out, as they go with it. The
// files come in the order of their folder's path, then their name (board
// 55, rule 5).
func (k *Importing) walkBelow(ctx context.Context, root string, own bool) (walked, error) {
	var w walked
	inLib := k.inLibraryTree(ctx, root)
	rules := k.Scan.Rules()
	hidden := k.ShowsHidden()
	var marked []c.Dir // not looked into while what is marked NSFW is hidden
	if k.HidesNsfw() {
		var err error
		if marked, err = k.Lib.NsfwDirs(ctx); err != nil {
			return w, err
		}
	}
	err := k.Files.Walk(ctx, root, func(e c.Entry) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, e.Path)
		switch {
		case e.Link, e.Hidden && !hidden, e.Dir && c.BelowAny(e.Path, marked):
			return skipOf(e)
		case e.Dir && inLib && rules.Folder(ctx, k.Files, e.Path) != "":
			w.leftOut++
			return fs.SkipDir
		case e.Dir:
			w.folders = append(w.folders, rel)
		case inLib && rules.SkipsName(e.Name), !own && filepath.Dir(rel) == ".":
			// an excluded name, or a file of root's own the look leaves out
		default:
			w.files = append(w.files, found{path: e.Path, rel: rel, size: e.Size})
		}
		return nil
	})
	away := k.HiddenPaths(ctx, conv.Map(w.files, func(f found) string { return f.path })...)
	w.files = slices.DeleteFunc(withoutCompanions(w.files), func(f found) bool { return away[f.path] })
	sortFound(w.files)
	return w, err
}

// withoutCompanions leaves out the files that describe another (ADR 0061
// §5.4): the app's own metadata files, never items of their own, and an
// XMP file beside a picture found. A picture copied takes its companions
// with it, under its name there (internal/transfer).
func withoutCompanions(files []found) []found {
	at := map[string]bool{}
	for _, f := range files {
		at[c.PathKey(f.path)] = true
	}
	return slices.DeleteFunc(files, func(f found) bool {
		if c.IsAppMetaFile(f.path) {
			return true
		}
		picture, _, ok := c.CompanionOf(f.path)
		return ok && at[c.PathKey(picture)]
	})
}

// skipOf leaves an entry out: a folder with all it holds.
func skipOf(e c.Entry) error {
	if e.Dir {
		return fs.SkipDir
	}
	return nil
}

// sortFound orders files by their folder's path, then their name, in any
// case.
func sortFound(files []found) {
	slices.SortStableFunc(files, func(a, b found) int {
		return cmp.Or(
			cmp.Compare(strings.ToLower(filepath.Dir(a.rel)), strings.ToLower(filepath.Dir(b.rel))),
			cmp.Compare(strings.ToLower(filepath.Base(a.rel)), strings.ToLower(filepath.Base(b.rel))),
		)
	})
}

// inLibraryTree says the folder is a library folder or inside one.
func (k *Importing) inLibraryTree(ctx context.Context, path string) bool {
	return k.LibraryRootOf(ctx, path) != ""
}

// LibraryRootOf is the library folder that holds path, or is it; "" for
// none.
func (k *Importing) LibraryRootOf(ctx context.Context, path string) string {
	marked, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return ""
	}
	for _, m := range marked {
		if c.Within(path, m.Path) {
			return m.Path
		}
	}
	return ""
}

// readMD5s reads the MD5 of each file at the indexes, through Files, and
// tells done after each; turn waits before each chunk and says to stop. A
// file that cannot be read keeps none and is never taken for another.
func (k *Importing) readMD5s(ctx context.Context, files []found, which []int, turn func(context.Context) bool, done func(n int)) error {
	held := func() bool { return false }
	for n, i := range which {
		if err := ctx.Err(); err != nil {
			return err
		}
		if sum, err := k.HashFile(ctx, k.Files, files[i].path, files[i].size, held, turn); err == nil {
			files[i].md5 = sum
		}
		done(n + 1)
	}
	return ctx.Err()
}

// contentKey is a file's content as the look compares it; "" while its
// MD5 is not read.
func (f found) contentKey() string {
	if f.md5 == "" {
		return ""
	}
	return f.md5 + "/" + strconv.FormatInt(f.size, 10)
}
