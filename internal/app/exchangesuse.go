package app

import (
	"reflib/internal/api"
	"reflib/internal/app/feature/exchanges"
	"reflib/internal/app/feature/thumbwork"
)

// The export and the import as the assembly puts them together (ADR 0069
// step 21): what they are handed of the backlog, the health check, the
// start-up window, browse and the merge, each read at its call, since
// those are set up later.

// useExchanges makes the export and the import over the base.
func (k *Core) useExchanges() {
	x := exchanges.NewExchanges(k.Base)
	k.Exchanges = x
	k.ExportFolder = x.DefaultFolder
	x.HashLimit = thumbwork.PreHashLimit
	x.Hold = k.backlogHold
	x.Damaged = func() bool { return k.Integrity != nil && k.Integrity.Health().Damaged }
	x.TakeImport = func() string {
		if k.Integrity == nil {
			return ""
		}
		return k.Integrity.TakeImport()
	}
	x.AddLibrary = k.AddLibrary
	x.AddPins = k.ImportPins
	x.Described = k.touched
	k.Exchanging = x.Running
	x.VocabularyChanged = func() {
		if k.Merge != nil {
			k.Merge.VocabularyChanged()
			k.Merge.Kick()
		}
	}
}

// backlogHold is why the backlog holds the background work, "" while it
// runs.
func (k *Core) backlogHold() string {
	if k.Backlog == nil || !k.Backlog.Held() {
		return ""
	}
	if r := k.Backlog.Background().Reason; r != "" {
		return r
	}
	return api.ReasonUserPause
}
