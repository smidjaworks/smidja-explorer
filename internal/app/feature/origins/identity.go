package origins

import (
	"cmp"
	"context"
	"errors"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/conv"
	"reflib/internal/index"

	c "reflib/internal/contracts"
)

// matchNew gives a new file, once its probe is stored, the row it had
// before it was moved or renamed outside the app (ADR 0043). When it takes
// one, its folder is named as changed: the file shows with its tags, and
// the missing-files list reads itself again. A tie left to the owner is
// listed with its candidates under the missing files (board 36); its
// folder is named too, so that list reads its choices again.
func (k *Origins) matchNew(ctx context.Context, id c.FileID) {
	defer k.claiming()()
	got, err := index.Identity{Store: k.Lib}.Match(ctx, id)
	if err != nil {
		logger.Error("identity of a file", "file", id, "err", err)
		return
	}
	if got.Kept != 0 {
		k.movedHere(ctx, got.Kept)
		k.sawMoved(ctx, got)
		k.reclaimed(got.Dir)
	}
	if len(got.Choices) == 0 {
		k.claimSettled(ctx, id, cmp.Or(got.Kept, id))
	}
	if (got.Kept != 0 || len(got.Choices) > 0) && k.Scans != nil {
		k.Scans.Changed([]c.DirID{got.Dir}, false)
	}
}

// sawMoved has the file log record a file moved outside the app, known
// by its content (ADR 0050 §12), with what its row kept: the tags
// confirmed, the note and the sources.
func (k *Origins) sawMoved(ctx context.Context, got index.Matched) {
	seen := c.Seen{Op: c.SeenMoved, Path: got.To, From: got.From, Kept: map[string]int{}}
	if files, err := k.Lib.Files(ctx, []c.FileID{got.Kept}); err == nil && len(files) == 1 {
		seen.Size = files[0].Size
		if files[0].Note != "" {
			seen.Kept["notes"] = 1
		}
	}
	if tags, err := k.Lib.Assignments(ctx, got.Kept); err == nil {
		for _, a := range tags {
			if a.State == c.TagConfirmed {
				seen.Kept["tags"]++
			}
		}
	}
	if sources, err := k.Lib.SourcesOf(ctx, got.Kept); err == nil && len(sources) > 0 {
		seen.Kept["sources"] = len(sources)
	}
	k.Saw(c.SeeingBy(ctx, c.SeenByContent), []c.Seen{seen})
}

// IdentityChoices are the files that came back matching several missing
// files, each with its candidates (board 36). A candidate hidden now is
// left out, and so is a choice with none left or whose file is hidden.
func (k *Origins) IdentityChoices(ctx context.Context) ([]api.IdentityChoice, error) {
	choices, err := k.Lib.IdentityChoices(ctx)
	if err != nil {
		return nil, apierr.Store(err, apierr.FileUnknown())
	}
	folders := map[c.DirID]string{}
	out := make([]api.IdentityChoice, 0, len(choices))
	for _, ch := range choices {
		shown, err := k.ShownFiles(ctx, append([]c.FileID{ch.File}, ch.Candidates...))
		if err != nil {
			return nil, apierr.Store(err, apierr.FileUnknown())
		}
		files, err := k.Lib.Files(ctx, shown)
		if err != nil {
			return nil, apierr.Store(err, apierr.FileUnknown())
		}
		if len(files) < 2 || files[0].ID != ch.File {
			continue // the file went meanwhile
		}
		dto := api.IdentityChoice{File: k.missingFile(ctx, files[0], folders)}
		dto.File.SeenMs, dto.File.MissingMs = 0, 0
		dto.Candidates = conv.Map(files[1:], func(f c.File) api.MissingFile { return k.missingFile(ctx, f, folders) })
		out = append(out, dto)
	}
	return out, nil
}

// ResolveIdentityChoice gives the file the row chosen, or none. A row
// taken is shown at the file's folder and its sources are read again
// there, as when the match finds one candidate.
func (k *Origins) ResolveIdentityChoice(ctx context.Context, file, chosen int64) error {
	files, err := k.Lib.Files(ctx, []c.FileID{c.FileID(file)})
	if err != nil || len(files) == 0 {
		return apierr.Store(cmp.Or(err, c.ErrNoRow), errChoiceUnknown())
	}
	defer k.claiming()()
	err = k.Lib.ResolveIdentityChoice(ctx, c.FileID(file), c.FileID(chosen))
	if errors.Is(err, c.ErrNotMissing) {
		return apierr.New(api.APINotFound, api.ReasonNotMissing, "That file is no longer missing", nil)
	}
	if err != nil {
		return apierr.Store(err, errChoiceUnknown())
	}
	if chosen != 0 {
		k.movedHere(ctx, c.FileID(chosen))
		k.reclaimed(files[0].Dir)
	}
	k.claimSettled(ctx, c.FileID(file), cmp.Or(c.FileID(chosen), c.FileID(file)))
	if k.Scans != nil {
		k.Scans.Changed([]c.DirID{files[0].Dir}, false)
	}
	return nil
}

// reclaimed tells the folder of a file that took back its row (Reclaimed).
func (k *Origins) reclaimed(dir c.DirID) {
	if k.Reclaimed != nil {
		k.Reclaimed(dir)
	}
}

// claiming says a claim is about to settle (Claiming).
func (k *Origins) claiming() func() {
	if k.Claiming == nil {
		return func() {}
	}
	return k.Claiming()
}

// claimSettled has the describe jobs of the file given (ClaimSettled).
func (k *Origins) claimSettled(ctx context.Context, found, now c.FileID) {
	if k.ClaimSettled != nil {
		k.ClaimSettled(ctx, found, now)
	}
}

func errChoiceUnknown() error {
	return apierr.New(api.APINotFound, api.ReasonChoiceUnknown, "This choice is no longer open", nil)
}
