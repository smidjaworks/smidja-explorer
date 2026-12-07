package thumbwork

import (
	"context"
	"log"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/job"
	"reflib/internal/app/setting"
)

// The owner's pause kept across a restart (ADR 0021): the pause of all
// background work and the kinds paused one by one are stored each time
// they change, from the status pill, the Queue or the tray, and given back
// to the backlog at the start, before any job runs.

// keyOwnerPause is the key of the owner's pause in the settings.
const keyOwnerPause = "background.ownerPause"

// OwnerPause is the owner's pause: of all work, and of each kind.
type OwnerPause struct {
	All   bool     `json:"all"`
	Kinds []string `json:"kinds"`
}

// OwnerPause is the owner's pause now.
func (b *Backlog) OwnerPause() OwnerPause {
	b.mu.Lock()
	defer b.mu.Unlock()
	return OwnerPause{All: b.paused, Kinds: b.pausedKindsLocked()}
}

// RestorePause puts back a pause kept from an earlier run, without keeping
// it again; a kind with no pause of its own is left out.
func (b *Backlog) RestorePause(p OwnerPause) {
	b.mu.Lock()
	b.paused = p.All
	b.kinds = nil
	for _, k := range p.Kinds {
		if slices.Contains(job.PausableKinds, k) {
			b.setKindLocked(k)
		}
	}
	b.mu.Unlock()
	b.changed()
}

// kept hands the owner's pause to Keep after it changed.
func (b *Backlog) kept() {
	if b.Keep != nil {
		b.Keep(b.OwnerPause())
	}
}

// KeepPause stores the owner's pause.
func (k *Thumbwork) KeepPause(p OwnerPause) {
	if err := setting.Write(context.Background(), k.Lib, keyOwnerPause, p); err != nil {
		log.Printf("backlog: keeping the owner's pause: %v", err)
	}
}

// LoadOwnerPause gives the backlog the pause kept from the last run.
func (k *Thumbwork) LoadOwnerPause(ctx context.Context) error {
	if k.Backlog == nil {
		return nil
	}
	p, err := setting.Read[OwnerPause](ctx, k.Lib, keyOwnerPause)
	if err != nil {
		return err
	}
	if p.All || len(p.Kinds) > 0 {
		log.Printf("backlog: paused by the owner before the restart: all %v, kinds %v", p.All, p.Kinds)
	}
	if slices.Contains(p.Kinds, api.JobDescribe) { // kept by an earlier version: the models' pause is the mode now
		p.Kinds = slices.DeleteFunc(slices.Clone(p.Kinds), func(k string) bool { return k == api.JobDescribe })
		if err := k.ModelsPause(ctx, true); err != nil {
			return err
		}
		k.KeepPause(p)
	}
	k.Backlog.RestorePause(p)
	return nil
}
