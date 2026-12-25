package browse

import (
	"context"
	"errors"
	"path/filepath"
	"slices"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// What follows a file or a folder the app renamed or moved. A rename, a
// move on one drive, one to another drive, a merge into a folder that was
// there and the undo of each come through here: dirFollows and fileFollows
// for what one rename took, CarryDir for a folder taken file by file.

// Went is a folder the app renamed or moved, as the lists of folders kept
// by their path are told of it (Browser.RulesFollow).
type Went struct {
	From string
	To   string // "" when the folder at From is gone, and To was told before
	// Below says all that lay below went with it in one rename. Without it
	// the folder went alone: a move file by file tells of each folder.
	Below bool
	// Keep leaves From in the list beside To: the library does not know of
	// the move yet, or files may still be left there.
	Keep bool
	// Merged says To was there, with files of its own.
	Merged bool
}

// Paths is a list of folders after the move, and whether it changed.
func (w Went) Paths(paths []string) ([]string, bool) {
	out := make([]string, 0, len(paths)+1)
	seen := map[string]bool{}
	add := func(path string) {
		if key := c.PathKey(path); !seen[key] {
			seen[key] = true
			out = append(out, path)
		}
	}
	for _, p := range paths {
		to, went := w.placeOf(p)
		if !went || w.Keep {
			add(p)
		}
		if to != "" {
			add(to)
		}
	}
	return out, !slices.Equal(out, paths)
}

// placeOf is where the folder at path went, when it went at all.
func (w Went) placeOf(path string) (to string, went bool) {
	if c.PathKey(path) == c.PathKey(w.From) {
		return w.To, true
	}
	if !w.Below || !c.Within(path, w.From) {
		return "", false
	}
	rest, err := filepath.Rel(w.From, path)
	if err != nil || !filepath.IsLocal(rest) {
		return "", false
	}
	return filepath.Join(w.To, rest), true
}

// rulesFollow tells the lists of folders kept by their path.
func (k *Browser) rulesFollow(ctx context.Context, w Went) {
	if k.RulesFollow != nil {
		k.RulesFollow(ctx, w)
	}
}

// dirFollows has the library follow a folder one rename took from from to
// to: move moves its rows. The rules hold at both places until the rows are
// at the new one, and stay at both when the rows did not follow, so no file
// is without its rule in between.
func (k *Browser) dirFollows(ctx context.Context, from, to string, move func() error) error {
	k.rulesFollow(ctx, Went{From: from, To: to, Below: true, Keep: true})
	k.writtenFollow(ctx, from, to)
	if err := move(); err != nil {
		return err
	}
	k.rulesFollow(ctx, Went{From: from, To: to, Below: true})
	k.pinsFollow(ctx)
	return nil
}

// fileFollows has the library follow a file that went from from to to: move
// moves its row, nil when it has none.
func (k *Browser) fileFollows(ctx context.Context, from, to string, move func() error) error {
	k.writtenFollow(ctx, from, to)
	if move == nil {
		return nil
	}
	if err := move(); err != nil {
		return err
	}
	k.pinsFollow(ctx)
	return nil
}

// writtenFollow moves the app's records of the metadata files it wrote at
// from, a file or a folder, to to, so an undo finds them there.
func (k *Browser) writtenFollow(ctx context.Context, from, to string) {
	if err := k.Lib.RepathWritten(ctx, from, to); err != nil {
		logger.Error("records of the metadata files did not follow", "from", from, "to", to, "err", err)
	}
}

// CarryDir gives the folder at to what the one at from has, whose files go
// there one by one. The rules of from hold at to as well. A folder made for
// them (made) takes the mark NSFW, the order and the kind filter; one that
// was there keeps its own. lost says the mark of a folder above from is lost
// on the way; the answer is whether this one's is, so that its files are to
// be marked themselves (ADR 0079).
func (k *Browser) CarryDir(ctx context.Context, from, to string, made, lost bool) bool {
	k.rulesFollow(ctx, Went{From: from, To: to, Keep: true, Merged: !made})
	was, err := k.Lib.DirByPath(ctx, from)
	if err != nil && !errors.Is(err, c.ErrNoRow) {
		logger.Error("the settings of a folder moved", "folder", from, "err", err)
	}
	marked := was.Nsfw || lost
	if !marked && (!made || (len(was.Order) == 0 && was.Shows == "")) {
		return false // nothing to take along
	}
	at, err := k.Lib.EnsureDir(ctx, to)
	if err != nil {
		logger.Error("the row of a folder moved to", "folder", to, "err", err)
		return marked
	}
	if !made {
		return marked && at.NsfwBy == 0
	}
	return k.dressDir(ctx, was, at.ID, marked)
}

// CarryBack is CarryDir for a move undone or done again. A folder the
// library still knows from before the move has its settings on its row and
// keeps them; of the rules it takes, left out it is only if it was.
func (k *Browser) CarryBack(ctx context.Context, from, to string, made bool) {
	d, err := k.Lib.DirByPath(ctx, to)
	if err != nil {
		k.CarryDir(ctx, from, to, made, false)
		return
	}
	k.rulesFollow(ctx, Went{From: from, To: to, Keep: true, Merged: !made || d.Excluded != c.ExcludedBySetting})
}

// dressDir gives a folder just made the order, the kind filter and the mark
// NSFW of the one it stands for; true when the mark could not be written.
func (k *Browser) dressDir(ctx context.Context, was c.Dir, to c.DirID, marked bool) (lost bool) {
	var errs []error
	if len(was.Order) > 0 {
		errs = append(errs, k.Lib.SetDirOrder(ctx, to, was.Order))
	}
	if was.Shows != "" {
		errs = append(errs, k.Lib.SetDirShows(ctx, to, was.Shows))
	}
	if marked {
		err := k.Lib.SetDirsNsfw(ctx, 0, []c.DirID{to}, true)
		lost = err != nil
		errs = append(errs, err)
		k.NsfwChanged.Send()
	}
	if err := errors.Join(errs...); err != nil {
		logger.Error("a folder moved did not keep its settings", "folder", was.Path, "err", err)
	}
	return lost
}

// markNsfw puts the tag NSFW on files whose folder's mark they lost by a
// move into a folder that was there.
func (k *Browser) markNsfw(ctx context.Context, files []c.FileID) {
	if len(files) == 0 {
		return
	}
	tag, err := k.Lib.NsfwTag(ctx)
	if err == nil {
		err = k.Lib.SetState(ctx, 0, files, tag, c.TagConfirmed)
	}
	if err != nil {
		logger.Error("files moved out of a folder marked NSFW were not marked", "n", len(files), "err", err)
	}
}

// merging is what a move file by file has met so far, by the keys of the
// source folders: those merged with a folder that was there, and those of
// them whose mark NSFW their files take along.
type merging struct {
	merged map[string]bool
	lost   map[string]bool
	marked []c.FileID // the files marked
	unread []string   // where files went that have no row to mark yet
}

func (f *follower) DirMade(ctx context.Context, from, to string, made bool) {
	if f.moving.merged == nil {
		f.moving.merged, f.moving.lost = map[string]bool{}, map[string]bool{}
	}
	key := c.PathKey(from)
	f.moving.merged[key] = !made
	f.moving.lost[key] = f.k.CarryDir(ctx, from, to, made, f.moving.lost[c.PathKey(filepath.Dir(from))])
}

// marksFile marks a file that goes from from to to when the mark of its
// folder is lost there: at once by its row, or once it is listed.
func (f *follower) marksFile(ctx context.Context, id c.FileID, from, to string) {
	if !f.moving.lost[c.PathKey(filepath.Dir(from))] || c.IsAppMetaFile(from) {
		return
	}
	if id == 0 {
		f.moving.unread = append(f.moving.unread, to)
		return
	}
	f.k.markNsfw(ctx, []c.FileID{id})
	f.moving.marked = append(f.moving.marked, id)
}

// CopyStayed marks the copy a move left at to, as the file itself would have
// been, once it is listed.
func (f *follower) CopyStayed(ctx context.Context, from, to string) { f.marksFile(ctx, 0, from, to) }

// marksDir marks a folder that goes by one rename out of one whose mark is
// lost on the way: one tried again, after the folders above it were merged.
func (f *follower) marksDir(ctx context.Context, d c.Dir) {
	if !f.moving.lost[c.PathKey(filepath.Dir(d.Path))] {
		return
	}
	if err := f.k.Lib.SetDirsNsfw(ctx, 0, []c.DirID{d.ID}, true); err != nil {
		logger.Error("a folder moved out of one marked NSFW was not marked", "folder", d.Path, "err", err)
	}
	f.k.NsfwChanged.Send()
}

// marksListed marks the files that had no row before the listing, and tells
// the views of all that were marked.
func (f *follower) marksListed(ctx context.Context) {
	if len(f.moving.unread) > 0 {
		rows, err := f.k.Lib.FilesAt(ctx, f.moving.unread)
		if err != nil {
			logger.Error("the files moved out of a folder marked NSFW", "err", err)
		}
		ids := conv.Map(rows, func(r c.FileAt) c.FileID { return r.ID })
		f.k.markNsfw(ctx, ids)
		f.moving.marked = append(f.moving.marked, ids...)
	}
	if len(f.moving.marked) > 0 {
		f.k.TagsChanged.Add(conv.Plain(f.moving.marked)...)
		f.k.NsfwChanged.Send()
	}
}
