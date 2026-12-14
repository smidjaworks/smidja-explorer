package folderimport

import (
	"testing"

	"reflib/internal/api"
)

// A look that ends after a copy started never takes the copy's phase
// away: Stop and the result follow the phase (review GA-1).
func TestALookEndingAfterTheCopyStartedKeepsCopying(t *testing.T) {
	t.Parallel()
	var x folderImports
	x.set(true, func(f *api.FolderImport) { f.Phase = api.FolderImportCopying })
	x.ready(&importPlan{})
	x.lookEnded(nil, true)
	x.lookEnded(errNotAFolder, false)
	if now := x.state.Get(); now.Phase != api.FolderImportCopying || now.Plan != nil {
		t.Errorf("after a late look: %+v", now)
	}
	if x.plan != nil {
		t.Error("a late look's plan was kept")
	}
	x.set(true, func(f *api.FolderImport) { f.Phase = api.FolderImportLooking })
	x.ready(&importPlan{})
	if now := x.state.Get(); now.Phase != api.FolderImportReady || x.plan == nil {
		t.Errorf("a look under way did not end ready: %+v", now)
	}
}
