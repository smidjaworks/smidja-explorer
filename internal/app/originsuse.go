package app

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/feature/origins"
	"reflib/internal/app/feature/thumbwork"

	c "reflib/internal/contracts"
)

// The origins as the assembly puts them together (ADR 0069 step 15), and
// LibraryService's calls of them: the missing files and the choices of the
// files that came back.

// UseSources has the sources read in the background: held with the
// backlog, kicked by what the scans find, and saying through
// sources.changed what a pass changed and waking the merge, whenever that
// is set up, and the extensions' background lines. Call it after
// UseExtensions, whose claims the reads weigh.
func (k *Core) UseSources(s *origins.Sources) {
	k.Origins.Sources = s
	s.Files = k.Origins.SourceFiles
	s.Fault = thumbwork.WriteFault
	s.UseLanguage(k.ShownLanguage)
	if k.Extensions != nil { // the extensions' claims weighed, their versions folded in (step 2.3)
		s.UseExtensions(k.Extensions.Extra, k.Extensions.SourceVersions)
	}
	k.Runner.Add(s)
	s.Changed.Add(func(struct{}) {
		k.SourcesChanged.Reset()
		k.Runner.Kick(api.JobMerge) // the merge, if there is one, made before or after
		if k.Extensions != nil {
			k.Extensions.WakeFinders() // files may have settled no site: due to the background lines
		}
	})
	k.Scans.OnFound(func(_ context.Context, _ string, dirs []c.DirID) { s.Found(dirs) })
}

// Missing lists the missing files, last seen first, then by name.
func (s *LibraryService) Missing() ([]api.MissingFile, error) {
	return s.core.Origins.Missing(s.core.Browse())
}

// MissingCount is how many files are missing.
func (s *LibraryService) MissingCount() (int, error) {
	n, err := s.core.Origins.MissingCount(context.Background())
	if err != nil {
		return 0, storeError(err, errFileUnknown())
	}
	return n, nil
}

// RemoveMissing deletes the rows of missing files and their thumbnails. A
// file that is at its path again is kept: only a row whose file is gone goes.
func (s *LibraryService) RemoveMissing(fileIDs []int64) (api.RemoveResult, error) {
	return s.core.Origins.RemoveMissing(s.core.Browse(), fileIDs)
}

// IdentityChoices are the files that came back matching several missing
// files, each with its candidates (board 36).
func (s *LibraryService) IdentityChoices() ([]api.IdentityChoice, error) {
	return s.core.Origins.IdentityChoices(context.Background())
}

// ResolveIdentityChoice gives the file the row chosen, or none. A row
// taken is shown at the file's folder and its sources are read again
// there, as when the match finds one candidate.
func (s *LibraryService) ResolveIdentityChoice(file, chosen int64) error {
	return s.core.Origins.ResolveIdentityChoice(context.Background(), file, chosen)
}
