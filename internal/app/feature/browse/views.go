package browse

import (
	"context"
	"errors"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// ViewService is api.ViewAPI: the saved views (ADR 0046 §1, board 40).
// Every change is one step of undo and sends views.changed.
type ViewService struct {
	core *Browser
}

var _ api.ViewAPI = (*ViewService)(nil)

func NewViewService(core *Browser) *ViewService { return &ViewService{core: core} }

func (s *ViewService) Views() ([]api.View, error) {
	ctx := s.core.Browse()
	views, err := s.core.Lib.Views(ctx)
	if err != nil {
		return nil, viewError(err)
	}
	hidden := s.core.HiddenPaths(ctx, conv.Map(views, func(v c.SavedView) string { return v.Path })...)
	views = slices.DeleteFunc(views, func(v c.SavedView) bool { return v.Path != "" && hidden[v.Path] })
	return listOut(views, func(v c.SavedView) api.View { return s.core.viewOut(ctx, v) }), nil
}

func (s *ViewService) Save(v api.ViewInput) (api.View, error) {
	ctx := s.core.Browse()
	in, err := s.core.viewIn(ctx, v)
	if err != nil {
		return api.View{}, err
	}
	saved, err := base.AsStep(ctx, s.core.Base, base.StepOf("view.save", 0, "name", in.Name, "folder", in.Path), func(step c.StepID) (c.SavedView, error) {
		saved, err := s.core.Lib.SaveView(ctx, step, in)
		return saved, viewNameError(err, in.Name)
	})
	s.core.Views.Send()
	return s.core.viewOut(ctx, saved), err
}

func (s *ViewService) Update(id int64, v api.ViewInput) error {
	ctx := context.Background()
	in, err := s.core.viewIn(ctx, v)
	if err != nil {
		return err
	}
	in.ID = c.ViewID(id)
	return s.change(ctx, id, "view.update", func(step c.StepID) error {
		return viewNameError(s.core.Lib.UpdateView(ctx, step, in), in.Name)
	}, "newName", in.Name)
}

func (s *ViewService) Move(id int64, to int) error {
	ctx := context.Background()
	return s.change(ctx, id, "view.move", func(step c.StepID) error {
		return viewError(s.core.Lib.MoveView(ctx, step, c.ViewID(id), to))
	})
}

func (s *ViewService) Delete(id int64) error {
	ctx := context.Background()
	return s.change(ctx, id, "view.delete", func(step c.StepID) error {
		return viewError(s.core.Lib.DeleteView(ctx, step, c.ViewID(id)))
	})
}

// change runs one change of a view as a step whose label names it, then
// says the views changed.
func (s *ViewService) change(ctx context.Context, id int64, action string, do func(step c.StepID) error, pairs ...string) error {
	info := base.StepOf(action, 0, pairs...)
	if views, err := s.core.Lib.Views(ctx); err == nil {
		for _, v := range views {
			if v.ID == c.ViewID(id) {
				info.Args["name"], info.Args["folder"] = v.Name, v.Path
			}
		}
	}
	err := s.core.InStep(ctx, info, do)
	s.core.Views.Send()
	return err
}

// viewIn is a view from the UI, checked: a name, a known scope, and for a
// folder scope a folder inside the library.
func (k *Browser) viewIn(ctx context.Context, v api.ViewInput) (c.SavedView, error) {
	name := spaced(v.Name)
	if name == "" {
		return c.SavedView{}, apierr.New(api.APIInvalid, api.ReasonViewNameless, "A view needs a name", nil)
	}
	q := v.Query
	out := c.SavedView{Name: name, Query: c.SavedQuery{
		Text: strings.TrimSpace(q.Text), Scope: q.Scope, Kinds: q.Kinds, Order: searchOrderIn(q.Order), Mode: q.View, Size: q.Size,
	}}
	switch q.Scope {
	case c.ScopeLibrary:
		return out, nil
	case c.ScopeFolder, c.ScopeBelow:
		if v.Dir == 0 {
			break
		}
		d, err := k.Dir(ctx, v.Dir)
		if err != nil {
			return out, err
		}
		out.Dir, out.Path = d.ID, d.Path
		return out, k.libraryFolder(ctx, d.Path)
	}
	return out, apierr.New(api.APIInvalid, api.ReasonViewScope, "A view needs a scope, and a folder for a folder scope", map[string]string{"scope": q.Scope})
}

// libraryFolder refuses a folder that is not a library folder or inside one.
func (k *Browser) libraryFolder(ctx context.Context, path string) error {
	roots, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return apierr.Store(err, apierr.FolderUnknown())
	}
	for _, r := range roots {
		if c.Within(path, r.Path) {
			return nil
		}
	}
	return apierr.New(api.APIInvalid, api.ReasonViewNotLibrary, path+" is not in the library", map[string]string{api.ValuePath: path})
}

// viewOut is a view as the sidebar draws it.
func (k *Browser) viewOut(ctx context.Context, v c.SavedView) api.View {
	q := v.Query
	kinds := q.Kinds
	if kinds == nil {
		kinds = []string{}
	}
	out := api.View{ID: int64(v.ID), Name: v.Name, Dir: int64(v.Dir), Path: v.Path, Query: api.SavedQuery{
		Text: q.Text, Scope: q.Scope, Kinds: kinds, Order: OrderOut(q.Order), View: q.Mode, Size: q.Size,
	}}
	if v.Path != "" {
		out.Away = base.Reach(ctx, k.Files, v.Path)
	}
	return out
}

// viewNameError is a store error of naming a view.
func viewNameError(err error, name string) error {
	if errors.Is(err, c.ErrNameTaken) {
		return apierr.New(api.APIInvalid, api.ReasonViewTaken, "Another view is called "+name, map[string]string{api.ValueName: name})
	}
	return viewError(err)
}

// viewError is a store error of a call about a view.
func viewError(err error) error {
	return apierr.Store(err, apierr.New(api.APINotFound, api.ReasonViewUnknown, "This view is no longer there", nil))
}
