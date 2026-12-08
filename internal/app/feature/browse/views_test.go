package browse

import (
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/library/memlib"
)

// viewNames are the saved views' names in the sidebar's order.
func viewNames(t *testing.T, s *ViewService) []string {
	t.Helper()
	all, err := s.Views()
	must(t, err)
	return conv.Map(all, func(v api.View) string { return v.Name })
}

// inLibrary is a view of the whole library searching for text.
func inLibrary(name, text string) api.ViewInput {
	return api.ViewInput{Name: name, Query: api.SavedQuery{Text: text, Scope: api.ScopeLibrary}}
}

func TestAViewIsUpdatedMovedAndDeleted(t *testing.T) {
	t.Parallel()
	k, _ := newBrowser(t, memlib.New())
	s := NewViewService(k)
	sky, err := s.Save(inLibrary("Sky", "tag:sky"))
	must(t, err)
	sea, err := s.Save(inLibrary("Sea", "tag:sea"))
	must(t, err)
	if err := s.Update(sky.ID, inLibrary("sea", "tag:sky")); reason(err) != api.ReasonViewTaken {
		t.Errorf("updated to a name taken in another case: %v", err)
	}
	must(t, s.Update(sky.ID, inLibrary("Clouds", "tag:cloud")))
	all, err := s.Views()
	must(t, err)
	if all[0].Name != "Clouds" || all[0].Query.Text != "tag:cloud" {
		t.Errorf("after the update: %+v", all[0])
	}
	must(t, s.Move(sea.ID, 0))
	if got := viewNames(t, s); !slices.Equal(got, []string{"Sea", "Clouds"}) {
		t.Errorf("after the move: %v", got)
	}
	must(t, s.Delete(sea.ID))
	if got := viewNames(t, s); !slices.Equal(got, []string{"Clouds"}) {
		t.Errorf("after the delete: %v", got)
	}
	if err := s.Update(sea.ID, inLibrary("Sea", "")); reason(err) != api.ReasonViewUnknown {
		t.Errorf("an update of a deleted view: %v", err)
	}
}
