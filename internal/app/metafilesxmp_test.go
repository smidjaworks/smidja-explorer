package app

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// theirXMP is a sidecar another program wrote.
const theirXMP = `<?xpacket begin="" id="W5M0MpCehiHzreSzNTczkc9d"?>
<x:xmpmeta xmlns:x="adobe:ns:meta/">
 <rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
  <rdf:Description rdf:about="" xmlns:xmp="http://ns.adobe.com/xap/1.0/" xmlns:dc="http://purl.org/dc/elements/1.1/" xmp:Rating="4">
   <dc:subject>
    <rdf:Bag>
     <rdf:li>portrait</rdf:li>
    </rdf:Bag>
   </dc:subject>
  </rdf:Description>
 </rdf:RDF>
</x:xmpmeta>
<?xpacket end="w"?>
`

// onlyXMP ticks the XMP files alone, another program's merged.
var onlyXMP = api.MetadataChoices{XMP: true, MergeXMP: true, Tags: true, Sources: true, Description: true, Note: true, Sequence: true}

// Board 133: XMP files are written beside the pictures from their facts;
// another program's is merged, keeping theirs, and goes to the recycle bin
// only while deleting is allowed, else it is skipped; undo puts theirs
// back in place and sends the new ones to the bin.
func TestMetadataXMPFilesAreWrittenAndMerged(t *testing.T) {
	t.Parallel()
	r := newMetaRig(t)
	must(t, writeSetting(tctx, r.core.Lib, keyAllowDelete, true))
	theirs := filepath.Join(r.root, filepath.FromSlash(r.rels[1]+c.XMPSuffix))
	must(t, os.WriteFile(theirs, []byte(theirXMP), 0o644))
	scope := api.MetadataScope{Files: []int64{int64(r.ids[r.rels[0]]), int64(r.ids[r.rels[1]]), int64(r.ids[r.rels[2]])}}
	if p := r.plan(t, scope); p.XMP.New != 2 || p.XMP.Theirs != 1 || !p.DeleteAllowed {
		t.Fatalf("the plan: %+v", p)
	}
	res := r.write(t, scope, onlyXMP)
	if res.Written != 3 || res.Failed+res.Skipped != 0 {
		t.Fatalf("written: %+v", res)
	}
	first := r.read(t, r.rels[0]+c.XMPSuffix)
	for _, want := range []string{"<rdf:li>coat</rdf:li>", "<reflib:sequenceName>knight</reflib:sequenceName>", "<reflib:role>sketch</reflib:role>"} {
		if !bytes.Contains(first, []byte(want)) {
			t.Errorf("the new XMP lacks %s:\n%s", want, first)
		}
	}
	merged := r.read(t, r.rels[1]+c.XMPSuffix)
	for _, want := range []string{`xmp:Rating="4"`, "<rdf:li>portrait</rdf:li>", "<rdf:li>coat</rdf:li>"} {
		if !bytes.Contains(merged, []byte(want)) {
			t.Errorf("the merged XMP lacks %s:\n%s", want, merged)
		}
	}
	if p := r.plan(t, scope); p.XMP.Ours != 3 {
		t.Errorf("after the writing, the app's own: %+v", p.XMP)
	}
	r.undoXMP(t)
}

// undoXMP undoes the writing: theirs back in place, the new ones gone.
func (r *metaRig) undoXMP(t *testing.T) {
	t.Helper()
	res, err := newUndo(r.core).Undo()
	must(t, err)
	if res.Done != 3 || len(res.Left) != 0 {
		t.Fatalf("undo: %+v", res)
	}
	if got := string(r.read(t, r.rels[1]+c.XMPSuffix)); got != theirXMP {
		t.Errorf("theirs after undo:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(r.root, filepath.FromSlash(r.rels[0]+c.XMPSuffix))); !os.IsNotExist(err) {
		t.Errorf("a new XMP is still there: %v", err)
	}
}

// While deleting is off, another program's XMP is left as it is, and one
// that does not read as XMP is never merged.
func TestTheirXMPIsSkippedWhileDeletingIsOff(t *testing.T) {
	t.Parallel()
	r := newMetaRig(t)
	must(t, writeSetting(tctx, r.core.Lib, keyAllowDelete, false))
	theirs := filepath.Join(r.root, filepath.FromSlash(r.rels[1]+c.XMPSuffix))
	must(t, os.WriteFile(theirs, []byte(theirXMP), 0o644))
	scope := api.MetadataScope{Files: []int64{int64(r.ids[r.rels[1]])}}
	if p := r.plan(t, scope); p.XMP.Theirs != 1 || p.DeleteAllowed {
		t.Fatalf("the plan: %+v", p)
	}
	if res := r.write(t, scope, onlyXMP); res.Skipped != 1 || res.Written != 0 {
		t.Fatalf("written: %+v", res)
	}
	if got := string(r.read(t, r.rels[1]+c.XMPSuffix)); got != theirXMP {
		t.Errorf("theirs changed:\n%s", got)
	}
	must(t, writeSetting(tctx, r.core.Lib, keyAllowDelete, true))
	must(t, os.WriteFile(theirs, []byte("not xml at all"), 0o644))
	if res := r.write(t, scope, onlyXMP); res.Failed != 1 || res.Failures[0].Reason != api.MetaNotXMP {
		t.Fatalf("a file that is not XMP: %+v", res)
	}
	if got := string(r.read(t, r.rels[1]+c.XMPSuffix)); got != "not xml at all" {
		t.Errorf("a file that is not XMP was changed: %q", got)
	}
}
