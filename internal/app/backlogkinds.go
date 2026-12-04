package app

import (
	"log"
	"maps"
	"slices"

	"reflib/internal/api"
)

// The owner's pause of one kind of background work (ADR 0021): the
// backlog keeps the kinds paused one by one beside the pause of all work.
// Each job asks HeldFor its kind.

// pausableKinds are the kinds with a pause of their own: those that wait
// on the backlog's hold. Scans, the library check and the pruning are not
// held by a pause; the work started elsewhere has its own controls.
var pausableKinds = []string{
	api.JobThumbnail, api.JobSources, api.JobHash, api.JobPalette, api.JobDescribe, api.JobClassify,
	api.JobCaptionMatch, api.JobMerge, api.JobCensus, api.JobLookalike, api.JobSequences, api.JobSearch, api.JobCleanup, api.JobCopy,
	api.JobCompare,
}

// errNotPausable refuses a kind without a pause of its own.
func errNotPausable(kind string) error {
	return fail(api.APIInvalid, api.ReasonKindNotPausable, "This kind of work has no pause of its own",
		map[string]string{api.ValueKind: kind})
}

// checkKind refuses a kind that is neither "" (all) nor pausable.
func checkKind(kind string) error {
	if kind == "" || slices.Contains(pausableKinds, kind) {
		return nil
	}
	return errNotPausable(kind)
}

// HeldFor says, for a job of the kind, whether it must wait: all
// background work is held, or the owner paused the kind.
func (b *Backlog) HeldFor(kind string) func() bool {
	return func() bool {
		b.mu.Lock()
		defer b.mu.Unlock()
		return b.pausedLocked() || b.kinds[kind]
	}
}

// PausedFor says whether work of a kind is held by the owner: the pause of
// all work or of the kind, a failed write that stopped the backlog, or a
// damaged library; not the governor's holds. The copies of the library
// wait only for these (board 122).
func (b *Backlog) PausedFor(kind string) func() bool {
	return func() bool {
		b.mu.Lock()
		defer b.mu.Unlock()
		return b.paused || b.stopped != "" || b.damaged || b.kinds[kind]
	}
}

// thumbsHeld says whether the thumbnails wait.
func (b *Backlog) thumbsHeld() bool { return b.HeldFor(api.JobThumbnail)() }

// PauseKind pauses one kind, or lets it go on.
func (b *Backlog) PauseKind(kind string, on bool) {
	b.mu.Lock()
	changed := b.kinds[kind] != on
	if on {
		b.setKindLocked(kind)
	} else {
		delete(b.kinds, kind)
	}
	b.mu.Unlock()
	if changed {
		log.Printf("backlog: %s paused %v by the owner", kind, on)
		b.kept()
		b.changed()
	}
}

// ResumeKind lets one kind go on. While all work is paused, that pause
// becomes a pause of every other kind, so this one alone goes on.
func (b *Backlog) ResumeKind(kind string) {
	b.mu.Lock()
	all := b.paused
	if all {
		b.paused = false
		for _, k := range pausableKinds {
			if k != kind {
				b.setKindLocked(k)
			}
		}
	}
	b.mu.Unlock()
	if all {
		b.kept()
		b.changed()
	}
	b.PauseKind(kind, false)
}

// ResumeAll ends the pause of all work and of every kind: the one Resume
// button of the status pill.
func (b *Backlog) ResumeAll() {
	b.mu.Lock()
	changed := b.paused || len(b.kinds) > 0
	b.paused, b.kinds = false, nil
	b.mu.Unlock()
	if changed {
		b.kept()
		b.changed()
	}
}

// setKindLocked pauses a kind; the caller holds mu.
func (b *Backlog) setKindLocked(kind string) {
	if b.kinds == nil {
		b.kinds = map[string]bool{}
	}
	b.kinds[kind] = true
}

// PausedKinds are the kinds paused one by one, sorted.
func (b *Backlog) PausedKinds() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.pausedKindsLocked()
}

// pausedKindsLocked is PausedKinds; the caller holds mu. Never nil.
func (b *Backlog) pausedKindsLocked() []string {
	out := slices.Sorted(maps.Keys(b.kinds))
	if out == nil {
		return []string{}
	}
	return out
}
