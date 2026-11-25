package app

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"sync/atomic"
	"time"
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
func (k *Core) Prune(ctx context.Context, now time.Time) (int, error) {
	open := append(k.tabFolders(ctx), k.Walks.Paths()...)
	removed, err := k.Lib.PruneVisited(ctx, now.Add(-pruneAfter), open)
	if err != nil {
		return 0, err
	}
	if k.Thumbs != nil && len(removed) > 0 {
		if err := k.Thumbs.Store.Delete(ctx, removed); err != nil {
			log.Printf("prune: thumbnails of removed files: %v", err)
		}
	}
	return len(removed), nil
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
		if t.Kind == "folder" && t.Path != "" {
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

	once    sync.Once
	started atomic.Bool
	quit    chan struct{}
	done    chan struct{}
}

func NewPruner(core *Core) *Pruner {
	return &Pruner{core: core, first: pruneFirst, every: pruneEvery, quit: make(chan struct{}), done: make(chan struct{})}
}

// Start begins the schedule, once.
func (p *Pruner) Start() {
	if p.started.Swap(true) {
		return
	}
	go func() {
		defer close(p.done)
		wait := time.NewTimer(p.first)
		defer wait.Stop()
		for {
			select {
			case <-p.quit:
				return
			case <-wait.C:
			}
			p.run()
			wait.Reset(p.every)
		}
	}()
}

// Stop ends the schedule, waiting for a pass under way. Start does
// nothing after it.
func (p *Pruner) Stop() {
	p.once.Do(func() { close(p.quit) })
	if !p.started.Swap(true) {
		return // never started, and now never will
	}
	<-p.done
}

// run prunes once and says what went.
func (p *Pruner) run() {
	n, err := p.core.Prune(context.Background(), time.Now())
	if err != nil {
		log.Printf("prune: %v", err)
		return
	}
	log.Printf("prune: %d files of folders not opened for %d days removed from the library", n, int(pruneAfter.Hours()/24))
}
