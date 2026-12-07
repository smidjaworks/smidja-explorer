package folderimport

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"path/filepath"
	"strconv"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/app/setting"
	"reflib/internal/conv"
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
// 1), with the kinds chosen last for it. The walk ends when the call is
// cancelled.
func (s *FolderImportService) Levels(ctx context.Context, from string) (api.FolderImportLevels, error) {
	k := s.f
	ctx = k.Run.Acting(ctx, c.ByImport, "")
	from = c.CleanDirPath(from)
	if !filepath.IsAbs(from) {
		return api.FolderImportLevels{}, apierr.PathNotFull()
	}
	levels, err := k.subfolderLevels(ctx, from)
	if err != nil {
		return api.FolderImportLevels{}, apierr.Disk(from, err)
	}
	return levelsOut(from, levels, k.kindsFor(ctx, from)), nil
}

// subfolderLevels are the names of the subfolders below from by level,
// the first level first, each name once a level as it is first met; the
// hidden ones only while they are shown.
func (k *Importing) subfolderLevels(ctx context.Context, from string) ([][]string, error) {
	var levels [][]string
	seen := map[string]bool{}
	hidden := k.ShowsHidden()
	err := k.Files.Walk(ctx, from, func(e c.Entry) error {
		if !e.Dir || e.Link || (e.Hidden && !hidden) {
			return skipOf(e)
		}
		rel, _ := filepath.Rel(from, e.Path)
		level := depth(rel)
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
	return levels, err
}

// levelsOut is the levels as the dialog shows them, with the kinds chosen
// last.
func levelsOut(from string, levels [][]string, last importKinds) api.FolderImportLevels {
	out := api.FolderImportLevels{From: from, Levels: make([]api.FolderLevel, len(levels)), ByNames: last.ByNames}
	for i, names := range levels {
		out.Levels[i] = api.FolderLevel{Names: names}
		if i < len(last.Kinds) {
			out.Levels[i].Kind = last.Kinds[i]
		}
	}
	return out
}

// kindsFor is what was chosen last for From: nothing at first (Q6).
func (k *Importing) kindsFor(ctx context.Context, from string) importKinds {
	all, err := setting.ReadOr(ctx, k.Lib, keyImportKinds, map[string]importKinds{})
	if err != nil {
		log.Printf("import: the kinds chosen last: %v", err)
	}
	return all[c.PathKey(from)]
}

// rememberKinds keeps the kinds chosen for From, for the next import from it.
func (k *Importing) rememberKinds(ctx context.Context, opts api.FolderImportOptions) {
	all, err := setting.ReadOr(ctx, k.Lib, keyImportKinds, map[string]importKinds{})
	if err == nil {
		if all == nil {
			all = map[string]importKinds{}
		}
		all[c.PathKey(opts.From)] = importKinds{ByNames: opts.ByNames, Kinds: opts.Kinds}
		err = setting.Write(ctx, k.Lib, keyImportKinds, all)
	}
	if err != nil {
		log.Printf("import: keeping the kinds chosen: %v", err)
	}
}

// skipped is the last import's run and the files it skipped as already
// there; an error when there is none.
func (k *Importing) skipped() (*folderRun, []api.SameFile, error) {
	x := &k.imports
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.run == nil || x.state.Get().Phase != api.FolderImportDone {
		return nil, nil, errPlanGone()
	}
	return x.run, x.run.plan.Same, nil
}

// TagSkipped puts the import's tags on the files it skipped as already in
// the library folder, as one step of undo (Q5).
func (s *FolderImportService) TagSkipped() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := s.f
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
	ctx := k.Owner(c.ByImport)
	info := base.StepOf("import.tagSkipped", len(same), "from", run.plan.FromName, "count", strconv.Itoa(len(same)))
	err = k.InStep(ctx, info, func(step c.StepID) error {
		for tag, ids := range byTag {
			if err := k.Lib.SetState(ctx, step, ids, tag, c.TagConfirmed); err != nil {
				return apierr.Store(err, apierr.TagUnknown())
			}
			k.TagsChanged.Add(conv.Plain(ids)...)
		}
		return nil
	})
	if err == nil {
		k.imports.set(true, func(f *api.FolderImport) {
			if f.Result != nil {
				f.Result.TaggedSkipped = true
			}
		})
		k.imports.keepAgain(ctx, k)
	}
	return err
}

// SaveSkipped writes the list of the files skipped as already there, as
// text, where the owner picks, through Files.CreateNew (ADR 0050).
func (s *FolderImportService) SaveSkipped(title, name string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := s.f
	run, same, err := k.skipped()
	if err != nil {
		return "", err
	}
	path, err := k.ChooseFile(base.FileDialog{Title: title, Save: true, Name: name}, base.DialogList)
	if err != nil || path == "" {
		return "", err
	}
	out, err := k.Files.CreateNew(k.Owner(c.BySaveList), path)
	if err != nil {
		return "", k.ListUnwritten(path, err)
	}
	if err := writeSkipped(out, run.plan, same); err != nil {
		out.Abandon()
		return "", k.ListUnwritten(path, err)
	}
	if err := out.Commit(); err != nil {
		return "", k.ListUnwritten(path, err)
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
