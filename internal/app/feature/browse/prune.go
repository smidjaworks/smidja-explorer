package browse

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/job"
	"reflib/internal/app/setting"
)

// Pruning of visited folders (ADR 0020, amended 2026-11-25): the rows of a
// folder outside the library that has not been opened for pruneAfter go,
// with its files, their jobs and evidence, and their thumbnails. Only rows
// go; nothing on disk is touched.
const (
	pruneAfter = 30 * 24 * time.Hour
	pruneEvery = 24 * time.Hour
	pruneFirst = time.Minute // after the start, so the start's own work comes first
)

// Prune removes the rows of the folders outside the library not opened
// since pruneAfter before now, and the thumbnails of their files. It keeps
// the library folders with everything below them, the folders open in a
// tab or being walked with everything below them, and every folder that
// holds a file with tags, notes or a source. It returns how many files went.
// KeyTabs is the setting of the UI's record of its open tabs, which the
// settings save (ADR 0022) and the pruning reads the open folders of.
const KeyTabs = "tabs"

// tabFolder is the kind of a folder's tab in the UI's record of the tabs.
const tabFolder = "folder"

func (k *Browser) Prune(ctx context.Context, now time.Time) (int, error) {
	open := append(k.tabFolders(ctx), k.Walks.Paths()...)
	removed, err := k.Lib.PruneVisited(ctx, now.Add(-pruneAfter), open)
	k.ForgetStored(context.WithoutCancel(ctx), removed) // what went, also when it stopped early
	return len(removed), err
}

// tabRecord is what tabFolders reads of the UI's record of its tabs.
type tabRecord struct {
	Tabs []struct {
		Kind string `json:"kind"`
		Path string `json:"path"`
	} `json:"tabs"`
}

// tabFolders are the folders open in the tabs, as the UI last saved them.
// A record that cannot be read gives none.
func (k *Browser) tabFolders(ctx context.Context) []string {
	saved, err := setting.Read[string](ctx, k.Lib, KeyTabs)
	if err != nil || saved == "" {
		return nil
	}
	var rec tabRecord
	if err := json.Unmarshal([]byte(saved), &rec); err != nil {
		log.Printf("prune: the record of the tabs: %v", err)
		return nil
	}
	var out []string
	for _, t := range rec.Tabs {
		if t.Kind == tabFolder && t.Path != "" {
			out = append(out, t.Path)
		}
	}
	return out
}

// Pruner runs Prune pruneFirst after the start and then every pruneEvery,
// in the background, until Stop. The zero value is not usable; call
// NewPruner.
type Pruner struct {
	core *Browser
	// periodic is the schedule, with first and every: a pass under way
	// stops between two parts.
	job.Periodic
}

func NewPruner(core *Browser) *Pruner {
	p := &Pruner{core: core}
	p.Periodic = job.NewPeriodic(api.JobPrune, pruneFirst, pruneEvery, p.run)
	return p
}

// Start begins the schedule, once, and says when the first pass is.
func (p *Pruner) Start() {
	job.NextIn(p.line(), p.First)
	p.Periodic.Start()
}

// line is the line of the clearing out of deleted files' records.
func (p *Pruner) line() *job.JobLine { return p.core.Jobs.Line(api.JobPrune, "") }

// run prunes once and says what went.
func (p *Pruner) run(ctx context.Context) {
	p.line().Start(0)
	n, err := p.core.Prune(ctx, time.Now())
	p.line().Add(n)
	p.line().End(err)
	job.NextIn(p.line(), p.Every)
	switch {
	case ctx.Err() != nil:
		log.Printf("prune: stopped after %d files", n)
	case err != nil:
		log.Printf("prune: %v", err)
	default:
		log.Printf("prune: %d files of folders not opened for %d days removed from the library", n, int(pruneAfter.Hours()/24))
	}
}
