package extensions

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/extensions"
)

// The review of a changed folder shows the manifest and the command on
// disk, not those agreed before; Agree agrees to what was shown, and
// refuses what changed after it.
func TestTheReviewShowsWhatAgreeAgreesTo(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, exeRun())
	manifestFile := filepath.Join(r.dir, "extension.json")
	m := manifest()
	m.Version, m.Run = "1.1.0", exeRun()
	m.Run.Args = append(m.Run.Args, "-other")
	m.Permissions = append(m.Permissions, extensions.PermMD5)
	writeJSON(t, manifestFile, m)
	now, err := r.x.ReviewNow(tctx, id)
	must(t, err)
	v := now.Extension
	if v.Version != "1.1.0" || !slices.Contains(v.Asked, extensions.PermMD5) || !strings.HasSuffix(v.Run.Command, "-other") ||
		v.Run.Agreed == "" || strings.HasSuffix(v.Run.Agreed, "-other") {
		t.Fatalf("shown: version %q, asked %v, run %+v", v.Version, v.Asked, v.Run)
	}

	m.Run.Args = append(m.Run.Args, "-unseen")
	writeJSON(t, manifestFile, m)
	if err := r.x.Agree(tctx, id, nil, now.Agreeing); reason(err) != api.ReasonExtensionChanged {
		t.Errorf("agreed to a manifest not shown: %v", err)
	}
	if now, err = r.x.ReviewNow(tctx, id); err != nil {
		t.Fatal(err)
	}
	must(t, os.WriteFile(filepath.Join(r.dir, "extfake.exe"), []byte("v2"), 0o644))
	if err := r.x.Agree(tctx, id, nil, now.Agreeing); reason(err) != api.ReasonExtensionChanged {
		t.Errorf("agreed to a program not shown: %v", err)
	}
	agree(t, r.x, id, nil)
	e, err := r.lib.Extension(tctx, id)
	must(t, err)
	if e.Version != "1.1.0" || !strings.HasSuffix(e.Command, "-unseen") {
		t.Errorf("agreed to version %q, command %q", e.Version, e.Command)
	}
}
