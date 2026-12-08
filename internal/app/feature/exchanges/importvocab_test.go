package exchanges

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// A7: an import skips an other name that is the name of a tag of another
// kind here, and one another tag has, and lists them.
func TestImportSkipsAliasesOfAnotherThing(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	root := filepath.Join(dir, "Refs")
	must(t, os.MkdirAll(root, 0o755))
	rig := newExportRig(t, root)
	ctx := tctx
	_, err := rig.core.Lib.PutTag(ctx, 0, c.Tag{Type: c.TagArtist, Name: "xyz"})
	must(t, err)
	ganyu, err := rig.core.Lib.PutTag(ctx, 0, c.Tag{Type: c.TagCharacter, Name: "Ganyu"})
	must(t, err)
	must(t, rig.core.Lib.PutAlias(ctx, 0, c.Alias{Text: "taken", Tag: ganyu}))
	export := filepath.Join(dir, "e.jsonl")
	must(t, os.WriteFile(export, []byte(strings.Join([]string{
		`{"format":"reflib-export","version":2,"roots":[{"id":1,"path":"D:\\Refs","library":true,"files":0}],"counts":{"tags":1}}`,
		`{"type":"tag","id":1,"kind":"character","name":"Shenhe","aliases":["xyz","申鶴","taken"]}`,
	}, "\n")+"\n"), 0o644))
	rig.importInto(t, export)

	res := rig.core.Now().Import
	if res == nil || res.AliasesSkipped != 2 {
		t.Fatalf("result %+v", res)
	}
	reasons := []string{res.SkippedAliases[0].Reason, res.SkippedAliases[1].Reason}
	if !slices.Equal(reasons, []string{api.ReasonAliasIsTag, api.ReasonAliasTaken}) || res.SkippedAliases[0].Kind != "character" {
		t.Errorf("skipped %+v", res.SkippedAliases)
	}
	aliases, err := rig.core.Lib.Aliases(ctx)
	must(t, err)
	for _, a := range aliases {
		if a.Text == "申鶴" && a.Origin != c.AliasImport {
			t.Errorf("the imported alias %+v", a)
		}
		if a.Text == "xyz" {
			t.Errorf("the artist's name became an other name: %+v", a)
		}
	}
}
