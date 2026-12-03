package app

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"reflib/internal/api"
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
// tabFolder is the kind of a folder's tab in the UI's record of the tabs.
const tabFolder = "folder"

func (k *Core) Prune(ctx context.Context, now time.Time) (int, error) {
	open := append(k.tabFolders(ctx), k.Walks.Paths()...)
	removed, err := k.Lib.PruneVisited(ctx, now.Add(-pruneAfter), open)
	k.dropStored(context.WithoutCancel(ctx), removed) // what went, also when it stopped early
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
func (k *Core) tabFolders(ctx context.Context) []string {
	saved, err := readSetting[string](ctx, k.Lib, keyTabs)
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
	core  *Core
	first time.Duration
	every time.Duration
	runs  periodic
}

func NewPruner(core *Core) *Pruner {
	return &Pruner{core: core, first: pruneFirst, every: pruneEvery}
}

// Start begins the schedule, once.
func (p *Pruner) Start() {
	nextIn(p.line(), p.first)
	p.runs.Start(p.first, p.every, nil, p.run)
}

// line is the line of the clearing out of deleted files' records.
func (p *Pruner) line() *JobLine { return p.core.Jobs.Line(api.JobPrune, "") }

// Stop ends the schedule: a pass under way stops between two parts, and
// Stop waits for it. Start does nothing after it.
func (p *Pruner) Stop() { p.runs.Stop() }

// Halt ends a pass running without waiting for it; Stop waits.
func (p *Pruner) Halt() { p.runs.Halt() }

// run prunes once and says what went.
func (p *Pruner) run(ctx context.Context) {
	p.line().Start(0)
	n, err := p.core.Prune(ctx, time.Now())
	p.line().Add(n)
	p.line().End(err)
	nextIn(p.line(), p.every)
	switch {
	case ctx.Err() != nil:
		log.Printf("prune: stopped after %d files", n)
	case err != nil:
		log.Printf("prune: %v", err)
	default:
		log.Printf("prune: %d files of folders not opened for %d days removed from the library", n, int(pruneAfter.Hours()/24))
	}
}
