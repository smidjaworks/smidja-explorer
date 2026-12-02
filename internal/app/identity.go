package app

import (
	"cmp"
	"context"
	"errors"
	"log"

	"reflib/internal/api"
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
func (k *Core) matchNew(ctx context.Context, id c.FileID) {
	got, err := index.Identity{Store: k.Lib}.Match(ctx, id)
	if err != nil {
		log.Printf("identity of file %d: %v", id, err)
		return
	}
	if got.Kept != 0 {
		k.movedHere(ctx, got.Kept)
	}
	if len(got.Choices) == 0 {
		k.claimSettled(ctx, cmp.Or(got.Kept, id))
	}
	if (got.Kept != 0 || len(got.Choices) > 0) && k.Scans != nil {
		k.Scans.changed([]c.DirID{got.Dir}, false)
	}
}

// IdentityChoices are the files that came back matching several missing
// files, each with its candidates (board 36).
func (s *LibraryService) IdentityChoices() ([]api.IdentityChoice, error) {
	ctx := context.Background()
	choices, err := s.core.Lib.IdentityChoices(ctx)
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	folders := map[c.DirID]string{}
	out := make([]api.IdentityChoice, 0, len(choices))
	for _, ch := range choices {
		files, err := s.core.Lib.Files(ctx, append([]c.FileID{ch.File}, ch.Candidates...))
		if err != nil {
			return nil, storeError(err, errFileUnknown())
		}
		if len(files) < 2 || files[0].ID != ch.File {
			continue // the file went meanwhile
		}
		dto := api.IdentityChoice{File: s.core.missingFile(ctx, files[0], folders)}
		dto.File.SeenMs, dto.File.MissingMs = 0, 0
		dto.Candidates = conv.Map(files[1:], func(f c.File) api.MissingFile { return s.core.missingFile(ctx, f, folders) })
		out = append(out, dto)
	}
	return out, nil
}

// ResolveIdentityChoice gives the file the row chosen, or none. A row
// taken is shown at the file's folder and its sources are read again
// there, as when the match finds one candidate.
func (s *LibraryService) ResolveIdentityChoice(file, chosen int64) error {
	ctx := context.Background()
	files, err := s.core.Lib.Files(ctx, []c.FileID{c.FileID(file)})
	if err != nil || len(files) == 0 {
		return storeError(cmp.Or(err, c.ErrNoRow), errChoiceUnknown())
	}
	err = s.core.Lib.ResolveIdentityChoice(ctx, c.FileID(file), c.FileID(chosen))
	if errors.Is(err, c.ErrNotMissing) {
		return fail(api.APINotFound, api.ReasonNotMissing, "That file is no longer missing", nil)
	}
	if err != nil {
		return storeError(err, errChoiceUnknown())
	}
	if chosen != 0 {
		s.core.movedHere(ctx, c.FileID(chosen))
	}
	s.core.claimSettled(ctx, cmp.Or(c.FileID(chosen), c.FileID(file)))
	if s.core.Scans != nil {
		s.core.Scans.changed([]c.DirID{files[0].Dir}, false)
	}
	return nil
}

func errChoiceUnknown() error {
	return fail(api.APINotFound, api.ReasonChoiceUnknown, "This choice is no longer open", nil)
}
