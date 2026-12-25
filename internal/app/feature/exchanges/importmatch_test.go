package exchanges

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	c "reflib/internal/contracts"
)

// notesHere imports into a library of the files named here, all of the same
// content, an export with a line for each of lines, its note its name: the
// notes the files have after it.
func notesHere(t *testing.T, here, lines []string) map[string]string {
	t.Helper()
	dir := t.TempDir()
	root := filepath.Join(dir, "Refs")
	must(t, os.MkdirAll(root, 0o755))
	body := []byte("the same picture")
	for _, name := range here {
		must(t, os.WriteFile(filepath.Join(root, name), body, 0o644))
	}
	sum := md5.Sum(body)
	export := []string{fmt.Sprintf(`{"format":"reflib-export","version":2,"roots":[{"id":1,"path":"D:\\Refs","library":true,"files":%d}],"counts":{"files":%d}}`, len(lines), len(lines))}
	for _, name := range lines {
		export = append(export, fmt.Sprintf(`{"type":"file","root":1,"path":%q,"size":%d,"md5":%q,"note":%q}`, name, len(body), hex.EncodeToString(sum[:]), name))
	}
	path := filepath.Join(dir, "e.jsonl")
	must(t, os.WriteFile(path, []byte(strings.Join(export, "\n")+"\n"), 0o644))
	rig := newExportRig(t, root)
	rig.importInto(t, path)
	out := map[string]string{}
	for name, id := range rig.ids(t) {
		files, err := rig.core.Lib.Files(tctx, []c.FileID{id})
		must(t, err)
		out[name] = files[0].Note
	}
	return out
}

// A line never takes a copy that lies at another line's path, whichever is
// read first, also when a whole chunk of lines lies between them.
func TestACopyAtALinesOwnPathIsThatLines(t *testing.T) {
	t.Parallel()
	far := []string{"a.jpg"}
	for i := range importChunk {
		far = append(far, fmt.Sprintf("gone%d.jpg", i))
	}
	for what, lines := range map[string][]string{
		"before": {"a.jpg", "b.jpg"}, "after": {"b.jpg", "a.jpg"}, "a chunk before": append(far, "b.jpg"),
	} {
		if got := notesHere(t, []string{"b.jpg"}, lines); got["b.jpg"] != "b.jpg" {
			t.Errorf("%s: b.jpg has the note of %q", what, got["b.jpg"])
		}
	}
}

// What the lines at their own paths leave is shared by the others.
func TestTheOtherLinesShareTheCopiesLeft(t *testing.T) {
	t.Parallel()
	got := notesHere(t, []string{"b.jpg", "moved.jpg"}, []string{"a.jpg", "b.jpg"})
	if got["b.jpg"] != "b.jpg" || got["moved.jpg"] != "a.jpg" {
		t.Errorf("the notes: %v", got)
	}
}
