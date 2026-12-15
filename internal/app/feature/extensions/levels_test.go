package extensions

import (
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/extensions"
)

// A file's review says its level, and the least when it is below.
func TestAFilesReviewSaysItsLevel(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	must(t, r.x.SetMinLevel(tctx, api.ExtensionLevelVerifiedPublisher))
	rev, err := r.x.ReviewFile(tctx, packageFile(t, "0.1.0", keyA))
	must(t, err)
	if rev.Level != api.ExtensionLevelSigned || rev.MinLevel != api.ExtensionLevelVerifiedPublisher {
		t.Errorf("review %+v", rev)
	}
	// Below the least, a new one is reviewed before Add: all it asks and says (board 211).
	if rev.About["en"] != "A test." || !slices.Equal(rev.NewPermissions, []string{extensions.PermCommand}) || len(rev.NewCommands) != 1 {
		t.Errorf("a new one's review %+v", rev)
	}
	must(t, r.x.SetMinLevel(tctx, api.ExtensionLevelAny))
	rev, err = r.x.ReviewFile(tctx, packageFile(t, "0.1.0", keyA))
	must(t, err)
	if rev.MinLevel != "" {
		t.Errorf("review under Any %+v", rev)
	}
	if l, _ := NewExtensionService(r.x).List(tctx); l.MinLevel != api.ExtensionLevelAny {
		t.Errorf("list's least level %q", l.MinLevel)
	}
}
