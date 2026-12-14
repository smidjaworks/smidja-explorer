package app

import (
	"testing"

	"reflib/internal/api"
)

// A person named in the Faces view is fitted after the name;
// the faces the fit suggests wait only once the groups are made again.
// The match kicks the groups when it wrote, and faces.changed then says
// new suggestions wait, though the count of faces held.
func TestAPersonsNewSuggestionsReachTheFacesView(t *testing.T) {
	t.Parallel()
	r, cl := matchRig(t, 40)
	r.core.UseFaceGroups()
	ev := &events{}
	r.core.FaceGroups.emit = ev.Add
	svc := NewFacesService(r.core)
	one := r.oneFace(t, 10)
	r.person(t, "anna", one[:3]...)
	r.drain(t)
	r.facesOf(t, 3, one[3:]...)
	must(t, cl.pass(tctx))
	must(t, r.core.FaceGroups.Refresh(tctx))

	_, err := svc.Name(refsOf(one[3:8]), 0, "Bea")
	must(t, err)
	must(t, r.core.FaceGroups.Refresh(tctx)) // the groups made again in the background, before the fit
	if last := lastFacesChange(t, ev); last.Suggested {
		t.Errorf("the regroup after the name said new suggestions: %+v", last)
	}
	before, err := svc.Overview()
	must(t, err)
	select {
	case <-r.core.FaceGroups.Wake: // the answer's own kick
	default:
	}
	must(t, cl.pass(tctx))
	if !r.core.FaceGroups.Kicked() {
		t.Fatal("the refit wrote its matches and did not kick the groups")
	}
	must(t, r.core.FaceGroups.Refresh(tctx))
	if last := lastFacesChange(t, ev); !last.Suggested {
		t.Errorf("the refresh after the refit: %+v, want new suggestions", last)
	}
	after, err := svc.Overview()
	must(t, err)
	if after.Faces != before.Faces || after.Waiting < before.Waiting+2 {
		t.Errorf("waiting %d of %d faces, before %d of %d; want Bea's other two", after.Waiting, after.Faces, before.Waiting, before.Faces)
	}
	must(t, r.core.FaceGroups.Refresh(tctx))
	if last := lastFacesChange(t, ev); last.Suggested {
		t.Errorf("nothing new, said %+v", last)
	}
}

// lastFacesChange is the payload of the last faces.changed.
func lastFacesChange(t *testing.T, ev *events) api.FacesChange {
	t.Helper()
	got, ok := ev.Last(api.EvFacesChanged).(api.FacesChange)
	if !ok {
		t.Fatalf("faces.changed sent %v", ev.Last(api.EvFacesChanged))
	}
	return got
}
