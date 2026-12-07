package app

import (
	"context"

	"reflib/internal/app/feature/exchanges"

	"reflib/internal/api"
	"reflib/internal/app/feature/folderimport"
	"reflib/internal/app/feature/thumbwork"

	c "reflib/internal/contracts"
)

// The import from a folder and the copy from subfolders as the assembly
// puts them together (ADR 0069 step 23): what they are handed of the
// tags, the exchanges, the thumbnails' hasher, the transfers and the
// origins, each read at the time of the call; and the File operations
// service's three calls of the copy from subfolders.

// useImporting makes the import from a folder over the base.
func (k *Core) useImporting() {
	f := folderimport.NewImporting(k.Base)
	f.Lookup = func(ctx context.Context) (folderimport.Vocab, error) {
		l, err := k.tagVocab().lookup(ctx)
		return folderimport.Vocab{Tags: l.tags, Match: l.match, Name: tagName}, err
	}
	f.NewTag = func(kind, name string) (c.Tag, error) { return k.tagVocab().newTag(kind, name) }
	f.VocabularyChanged = func(err error, tag c.TagID, keys ...string) error {
		return k.tagVocab().vocabularyChanged(err, tag, keys...)
	}
	f.WorkHeld = func() bool { return k.Exchanges.HeldReason() != "" }
	f.WaitLibrary = func(ctx context.Context, dir c.DirID, path string, turn func(context.Context) bool, show func(c.HashCount)) error {
		listed := func() bool { return k.Scans == nil || exchanges.ScanEnded(k.Scans.Status(path).State) }
		return k.Exchanges.WaitHashed(ctx, []c.DirID{dir}, listed, turn, show)
	}
	f.ListUnwritten = exchanges.ListUnwritten
	f.HashFile = thumbwork.HashFile
	f.Cancel = func(id int64) error { return transferError(k.Transfers.Cancel(id)) }
	f.LabelLater = func(ids []c.FileID, label string) {
		if k.Origins.Sources != nil {
			k.Origins.Sources.LabelLater(ids, label)
		}
	}
	k.Importing = f
}

// CopyUpPlan looks through a folder's subfolders (board 55, panel 2). The
// look ends when the call is cancelled or StopCopyUpPlan is called.
func (s *FileOpsService) CopyUpPlan(ctx context.Context, folder int64) (api.CopyUpPlan, error) {
	return s.core.Importing.CopyUpPlan(ctx, folder)
}

// StopCopyUpPlan stops the look that runs.
func (s *FileOpsService) StopCopyUpPlan() error {
	s.core.Importing.StopLook()
	return nil
}

// CopyUp starts the copy of a plan (board 55, panel 3).
func (s *FileOpsService) CopyUp(plan int64, taken string) (int64, error) {
	return s.core.Importing.CopyUp(plan, taken)
}
