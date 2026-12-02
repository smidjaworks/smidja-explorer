package app

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"path/filepath"
	"strconv"

	"reflib/internal/api"
	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// The parts of an import from a folder around the copy: the dialog's
// levels and the kinds remembered per From (Q6), and the list of the files
// skipped as already there: their tags (Q5) and the list as text.

// keyImportKinds is the kinds chosen last for each From, by its path key.
const keyImportKinds = "folderImportKinds"

// importKinds is what is remembered for a From.
type importKinds struct {
	ByNames bool     `json:"byNames"`
	Kinds   []string `json:"kinds"`
}

// Levels reads the names of From's subfolders by level (board 54, panel
// 1), with the kinds chosen last for it.
func (s *FolderImportService) Levels(from string) (api.FolderImportLevels, error) {
	k := s.core
	ctx := c.Acting(context.Background(), c.ByImport, "")
	from = c.CleanDirPath(from)
	if !filepath.IsAbs(from) {
		return api.FolderImportLevels{}, errPathNotFull()
	}
	var levels [][]string
	seen := map[string]bool{}
	hidden := k.showsHidden()
	err := k.Files.Walk(ctx, from, func(e c.Entry) error {
		if !e.Dir || e.Link || (e.Hidden && !hidden) {
			return skipOf(e)
		}
		rel, _ := filepath.Rel(from, e.Path)
		level := len(levelsOf(filepath.Join(rel, "x")))
		key := strconv.Itoa(level) + "/" + tagkey.Fold(e.Name)
		for len(levels) < level {
			levels = append(levels, []string{})
		}
		if !seen[key] {
			seen[key] = true
			levels[level-1] = append(levels[level-1], e.Name)
		}
		return nil
	})
	if err != nil {
		return api.FolderImportLevels{}, diskError(from, err)
	}
	last := k.kindsFor(ctx, from)
	out := api.FolderImportLevels{From: from, Levels: make([]api.FolderLevel, len(levels)), ByNames: last.ByNames}
	for i, names := range levels {
		out.Levels[i] = api.FolderLevel{Names: names}
		if i < len(last.Kinds) {
			out.Levels[i].Kind = last.Kinds[i]
		}
	}
	return out, nil
}

// kindsFor is what was chosen last for From: nothing at first (Q6).
func (k *Core) kindsFor(ctx context.Context, from string) importKinds {
	all, err := readSettingOr(ctx, k.Lib, keyImportKinds, map[string]importKinds{})
	if err != nil {
		log.Printf("import: the kinds chosen last: %v", err)
	}
	return all[c.PathKey(from)]
}

// rememberKinds keeps the kinds chosen for From, for the next import from it.
func (k *Core) rememberKinds(ctx context.Context, opts api.FolderImportOptions) {
	all, err := readSettingOr(ctx, k.Lib, keyImportKinds, map[string]importKinds{})
	if err == nil {
		if all == nil {
			all = map[string]importKinds{}
		}
		all[c.PathKey(opts.From)] = importKinds{ByNames: opts.ByNames, Kinds: opts.Kinds}
		err = writeSetting(ctx, k.Lib, keyImportKinds, all)
	}
	if err != nil {
		log.Printf("import: keeping the kinds chosen: %v", err)
	}
}

// skipped is the last import's run and the files it skipped as already
// there; an error when there is none.
func (k *Core) skipped() (*folderRun, []api.SameFile, error) {
	x := &k.folderImport
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.run == nil || x.state.get().Phase != api.FolderImportDone {
		return nil, nil, errPlanGone()
	}
	return x.run, x.run.plan.Same, nil
}

// TagSkipped puts the import's tags on the files it skipped as already in
// the library folder, as one step of undo (Q5).
func (s *FolderImportService) TagSkipped() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := s.core
	run, same, err := k.skipped()
	if err != nil {
		return err
	}
	byTag := map[c.TagID][]c.FileID{}
	for _, f := range same {
		for _, tag := range run.tagsOf(f.Path) {
			byTag[tag] = append(byTag[tag], c.FileID(f.ThereID))
		}
	}
	ctx := owner(c.ByImport)
	info := stepOf("import.tagSkipped", len(same), "from", run.plan.FromName, "count", strconv.Itoa(len(same)))
	err = k.inStep(ctx, info, func(step c.StepID) error {
		for tag, ids := range byTag {
			if err := k.Lib.SetState(ctx, step, ids, tag, c.TagConfirmed); err != nil {
				return tagError(err)
			}
			k.TagsChanged.Add(plainIDs(ids)...)
		}
		return nil
	})
	if err == nil {
		k.folderImport.set(true, func(f *api.FolderImport) {
			if f.Result != nil {
				f.Result.TaggedSkipped = true
			}
		})
		k.folderImport.keepAgain(ctx, k)
	}
	return err
}

// plainIDs are file IDs as the UI has them.
func plainIDs(ids []c.FileID) []int64 {
	out := make([]int64, len(ids))
	for i, id := range ids {
		out[i] = int64(id)
	}
	return out
}

// SaveSkipped writes the list of the files skipped as already there, as
// text, where the owner picks, through Files.CreateNew (ADR 0050).
func (s *FolderImportService) SaveSkipped(title, name string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := s.core
	run, same, err := k.skipped()
	if err != nil {
		return "", err
	}
	path, err := k.pickFile(FileDialog{Title: title, Save: true, Name: name}, dialogList)
	if err != nil || path == "" {
		return "", err
	}
	out, err := k.Files.CreateNew(owner(c.BySaveList), path)
	if err != nil {
		return "", listUnwritten(path, err)
	}
	if err := writeSkipped(out, run.plan, same); err != nil {
		out.Abandon()
		return "", listUnwritten(path, err)
	}
	if err := out.Commit(); err != nil {
		return "", listUnwritten(path, err)
	}
	return path, nil
}

// writeSkipped writes one line a file: where it is in From, where the
// library folder has it, and its size.
func writeSkipped(to io.Writer, p *importPlan, same []api.SameFile) error {
	w := bufio.NewWriter(to)
	for _, f := range same {
		there := filepath.Join(p.Library, f.There)
		if _, err := fmt.Fprintf(w, "%s\t%s\t%d\r\n", filepath.Join(p.From, f.Path), there, f.Size); err != nil {
			return err
		}
	}
	return w.Flush()
}
