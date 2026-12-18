// Package filegrouping is the file groups as the window has them (ADR 0083,
// board 257): which files a group holds, grouping by hand and taking apart
// (FileGroupService), and what goes with a file for the questions before a
// rename and a delete, travellers included (c.Travellers). The groups found by name are found as a folder is
// listed (internal/filegroups, run by internal/index); what moves with a
// file is asked of the base (base/parts.go).
package filegrouping

import (
	"cmp"
	"context"
	"errors"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// FileGroupService is the file groups for the UI.
type FileGroupService struct{ core *base.Base }

var _ api.FileGroupAPI = (*FileGroupService)(nil)

// NewFileGroupService is the service over the base.
func NewFileGroupService(core *base.Base) *FileGroupService { return &FileGroupService{core: core} }

// Of reads a file's group with what the window shows of it: a file hidden
// now is left out, and the app's own files when the settings hide them.
func (s *FileGroupService) Of(file int64) (*api.FileGroup, error) {
	ctx := context.Background()
	if _, err := s.core.File(ctx, c.FileID(file)); err != nil {
		return nil, err
	}
	groups, err := s.core.Lib.FileGroups(ctx, []c.FileID{c.FileID(file)})
	if err != nil {
		return nil, apierr.Store(err, apierr.FileUnknown())
	}
	g, ok := groups[c.FileID(file)]
	if !ok {
		return nil, nil
	}
	parts := conv.Keyed(g.Parts, func(p c.GroupPart) c.FileID { return p.File })
	ids := append([]c.FileID{g.Lead}, conv.Map(g.Parts, func(p c.GroupPart) c.FileID { return p.File })...)
	if ids, err = s.core.ShownFiles(ctx, ids); err != nil {
		return nil, apierr.Store(err, apierr.FileUnknown())
	}
	files, err := s.core.Lib.Files(ctx, ids)
	if err != nil {
		return nil, apierr.Store(err, apierr.FileUnknown())
	}
	out := api.FileGroup{Lead: int64(g.Lead), Files: []api.GroupFile{}}
	for _, f := range files {
		if f.ID != g.Lead && !s.core.ListsName(f.Name) {
			continue
		}
		p := parts[f.ID]
		out.Files = append(out.Files, api.GroupFile{
			ID: int64(f.ID), Name: f.Name, Kind: string(f.Kind), Size: f.Size,
			Role: cmp.Or(string(p.Role), api.GroupLead), Label: p.Label,
		})
	}
	if len(out.Files) < 2 || out.Files[0].ID != out.Lead {
		return nil, nil
	}
	return &out, nil
}

// Make groups files by hand. Only files of the library are: a folder
// outside it keeps what is found by name alone.
func (s *FileGroupService) Make(ctx context.Context, lead int64, files []int64) error {
	ids := c.GroupOf(c.FileID(lead), conv.Typed[c.FileID](files))
	rows, err := s.core.Lib.Files(ctx, ids)
	if err != nil {
		return apierr.Store(err, apierr.FileUnknown())
	}
	if len(rows) != len(ids) {
		return apierr.FileUnknown()
	}
	if err := s.inLibrary(ctx, rows[0].Dir); err != nil {
		return err
	}
	info := base.StepOf("group.make", len(ids), append(base.FilesArg(ids...), "name", rows[0].Name)...)
	return s.change(ctx, info, func(step c.StepID) error { return s.core.Lib.GroupFiles(ctx, step, c.FileID(lead), ids) })
}

// inLibrary refuses a folder outside every library folder.
func (s *FileGroupService) inLibrary(ctx context.Context, dir c.DirID) error {
	d, err := s.core.Dir(ctx, int64(dir))
	if err != nil {
		return err
	}
	roots, err := s.core.LibraryPaths(ctx)
	if err != nil {
		return apierr.Store(err, apierr.FolderUnknown())
	}
	if !slices.ContainsFunc(roots, func(r string) bool { return c.Within(d.Path, r) }) {
		return errBadGroup()
	}
	return nil
}

// Ungroup takes files out of their groups.
func (s *FileGroupService) Ungroup(ctx context.Context, files []int64) error {
	ids := conv.Typed[c.FileID](files)
	rows, err := s.core.Lib.Files(ctx, ids)
	if err != nil {
		return apierr.Store(err, apierr.FileUnknown())
	}
	if len(rows) == 0 {
		return apierr.FileUnknown()
	}
	info := base.StepOf("group.end", len(ids), append(base.FilesArg(ids...), "name", rows[0].Name)...)
	return s.change(ctx, info, func(step c.StepID) error { return s.core.Lib.Ungroup(ctx, step, ids) })
}

// change runs a change of the groups as one step of undo and has the lists
// read again, as their tiles fold.
func (s *FileGroupService) change(ctx context.Context, info c.StepInfo, do func(step c.StepID) error) error {
	_, err := base.AsStep(ctx, s.core, info, func(step c.StepID) (struct{}, error) { return struct{}{}, do(step) })
	if errors.Is(err, c.ErrBadGroup) {
		return errBadGroup()
	}
	if err != nil {
		return apierr.Store(err, apierr.FileUnknown())
	}
	s.core.Scans.Changed(nil, true)
	return nil
}

// Renamed is what else a rename of the file renames, for the question and
// the toast: the files of the group it leads, and its travellers the
// window lists (c.Travellers), each once.
func (s *FileGroupService) Renamed(file int64, name string) ([]api.NewName, error) {
	ctx := context.Background()
	f, err := s.core.File(ctx, c.FileID(file))
	if err != nil {
		return []api.NewName{}, err
	}
	names, err := s.alongNames(ctx, f)
	out := []api.NewName{}
	for _, n := range names {
		if to := c.PartName(f.Name, name, n); to != n {
			out = append(out, api.NewName{From: n, To: to})
		}
	}
	return out, err
}

// alongNames are the names of the files a rename of f takes along that
// the window lists: the group's after its lead, then the travellers'.
func (s *FileGroupService) alongNames(ctx context.Context, f c.File) ([]string, error) {
	var names []string
	g, err := s.Of(int64(f.ID))
	if err != nil {
		return nil, err
	}
	if g != nil && g.Lead == int64(f.ID) {
		names = conv.Map(g.Files[1:], func(p api.GroupFile) string { return p.Name })
	}
	travellers, err := s.core.TravellerFiles(ctx, []c.FileID{f.ID})
	if err != nil {
		return nil, apierr.Store(err, apierr.FileUnknown())
	}
	unlisted, err := s.core.Unlisted(ctx, travellers)
	if err != nil {
		return nil, apierr.Store(err, apierr.FileUnknown())
	}
	for _, t := range travellers {
		if !unlisted[t.ID] && !slices.ContainsFunc(names, func(n string) bool { return c.SameName(n, t.Name) }) {
			names = append(names, t.Name)
		}
	}
	return names, nil
}

// Count is how many files go when these do, for the question before a
// delete: those given and what goes with them (GoingWith) that the window
// lists.
func (s *FileGroupService) Count(files []int64) (int, error) {
	ctx := context.Background()
	ids := conv.Distinct(conv.Typed[c.FileID](files))
	going, err := s.core.GoingWith(ctx, ids)
	if err != nil {
		return 0, apierr.Store(err, apierr.FileUnknown())
	}
	unlisted, err := s.core.Unlisted(ctx, going)
	if err != nil {
		return 0, apierr.Store(err, apierr.FileUnknown())
	}
	return len(ids) + len(going) - len(unlisted), nil
}

func errBadGroup() error {
	return apierr.New(api.APIInvalid, api.ReasonGroupBad, "A group is 2 to 100 files of one folder of the library", nil)
}
