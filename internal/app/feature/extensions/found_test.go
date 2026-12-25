package extensions

import (
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// Ask again asks the tool about one file as Find source online does: the
// claims kept, Sent written, the sources read again; a file held back is
// refused without a call, as is an extension not granted sources.claim.
func TestAskAgainFindsTheSourceOfOneFile(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, extensions.PermClaim, extensions.PermMD5)
	asked, held := r.files[0], r.files[1]
	n, err := r.x.AskAgain(tctx, r.id, asked)
	if err != nil || n != 1 {
		t.Fatalf("asked again: %d, %v", n, err)
	}
	checkKept(t, r, asked, held)
	checkSent(t, r, asked, held)
	if !slices.Equal(r.reread, []c.FileID{asked}) {
		t.Errorf("read again %v", r.reread)
	}
	if _, err := r.x.AskAgain(tctx, r.id, held); reason(err) != api.ReasonExtensionNoFiles {
		t.Errorf("a file held back: %v", err)
	}
	must(t, r.x.Grant(tctx, r.id, []string{extensions.PermCommand}))
	if _, err := r.x.AskAgain(tctx, r.id, asked); reason(err) != api.ReasonExtensionDenied {
		t.Errorf("without sources.claim: %v", err)
	}
}

// Forget what was found drops the extension's claims and evidence of the
// file alone, and has its sources read again; the file stays answered, so
// the background line does not find the same again.
func TestForgetFoundDropsOneFilesResult(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, extensions.PermClaim)
	a, b := r.files[0], r.files[2]
	for _, f := range []c.FileID{a, b} {
		if _, err := r.x.AskAgain(tctx, r.id, f); err != nil {
			t.Fatal(err)
		}
	}
	r.reread = nil
	must(t, r.x.ForgetFound(tctx, r.id, a))
	results, err := r.lib.ExtensionResultsFor(tctx, []c.FileID{a, b})
	must(t, err)
	if _, answered := foundVersion(results[a], r.id); !answered || len(results[a]) != 1 || len(extraOf(results[a][0]).Claims) != 0 {
		t.Errorf("the file's results after Forget %+v, want one with no claim", results[a])
	}
	if len(results[b]) != 1 || len(extraOf(results[b][0]).Claims) != 1 {
		t.Errorf("the other file's results after Forget %+v", results[b])
	}
	ev, err := r.lib.EvidenceOf(tctx, c.ProducerExtension, []c.FileID{a, b})
	must(t, err)
	if len(ev[a]) != 0 || len(ev[b]) != 1 {
		t.Errorf("evidence after Forget %+v", ev)
	}
	if !slices.Equal(r.reread, []c.FileID{a}) {
		t.Errorf("read again %v", r.reread)
	}
}
