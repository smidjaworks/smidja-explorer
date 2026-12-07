package apptest

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// The library folder of generated files and the owner's work on it that
// the export's tests, in internal/app/feature/exchanges, and the metadata
// files' tests, in internal/app, build on.

// WriteFiles makes n files of random bytes below root, in a few folders.
func WriteFiles(t *testing.T, root string, n int) []string {
	t.Helper()
	var rels []string
	for i := range n {
		rel := fmt.Sprintf("sub%d/file_%03d.jpg", i%4, i)
		body := make([]byte, 64+i)
		_, _ = rand.Read(body)
		path := filepath.Join(root, filepath.FromSlash(rel))
		Must(t, os.MkdirAll(filepath.Dir(path), 0o755))
		Must(t, os.WriteFile(path, body, 0o644))
		rels = append(rels, rel)
	}
	return rels
}

// PutWork gives lib the owner's work on the files rels below root, by
// ids, the file of each path below the root: tags confirmed and rejected,
// a series and its character, an alias, notes, Favourites and a collection
// in an order, two views and a labelled batch.
func PutWork(t *testing.T, lib c.Library, ids map[string]c.FileID, root string, rels []string) {
	t.Helper()
	ctx := Ctx
	f := func(i int) c.FileID { return ids[rels[i]] }
	put := func(tag c.Tag) c.TagID {
		id, err := lib.PutTag(ctx, 0, tag)
		Must(t, err)
		return id
	}
	coat, hand := put(c.Tag{Type: c.TagGeneral, Name: "coat", Description: "A coat"}), put(c.Tag{Type: c.TagGeneral, Name: "hand", Media: c.TagForImage})
	saga, tales := put(c.Tag{Type: c.TagSeries, Name: "Armor Saga"}), put(c.Tag{Type: c.TagSeries, Name: "Armor Tales"})
	knight := put(c.Tag{Type: c.TagCharacter, Name: "Knight"})
	Must(t, lib.SetSeries(ctx, 0, knight, []c.TagID{saga, tales})) // a crossover: two series
	Must(t, lib.SetTagByFace(ctx, 0, put(c.Tag{Type: c.TagPerson, Name: "Mira Hoshi"}), true))
	put(c.Tag{Type: c.TagPerson, Name: "Kai"})
	Must(t, lib.PutAlias(ctx, 0, c.Alias{Text: "coats", Tag: coat}))
	Must(t, lib.SetTagLinks(ctx, 0, coat, []c.TagLink{{URL: "https://example.com/coats", Title: "Coats"}, {URL: "http://b.example"}}))
	for i := range 20 {
		Must(t, lib.SetState(ctx, 0, []c.FileID{f(i)}, coat, c.TagConfirmed))
		Must(t, lib.SetState(ctx, 0, []c.FileID{f(i + 10)}, hand, c.TagRejected))
	}
	Must(t, lib.SetState(ctx, 0, []c.FileID{f(5)}, knight, c.TagConfirmed))
	for i := 0; i < len(rels); i += 7 {
		Must(t, lib.SetNote(ctx, 0, f(i), fmt.Sprintf("note %d", i)))
	}
	armor, err := lib.CreateCollection(ctx, 0, "Armor")
	Must(t, err)
	_, err = lib.AddToCollection(ctx, 0, armor.ID, []c.FileID{f(3), f(1), f(8), f(len(rels) - 1)})
	Must(t, err)
	_, err = lib.AddToCollection(ctx, 0, 1, []c.FileID{f(9), f(2)})
	Must(t, err)
	_, err = lib.SaveView(ctx, 0, c.SavedView{Name: "Coats", Query: c.SavedQuery{Text: "tag:coat", Scope: c.ScopeLibrary, Mode: "grid"}})
	Must(t, err)
	_, err = lib.SaveView(ctx, 0, c.SavedView{Name: "Old", Query: c.SavedQuery{Scope: c.ScopeBelow}, Path: filepath.Join(root, "sub1")})
	Must(t, err)
	batch, err := lib.CreateBatch(ctx, c.Batch{Site: "pixiv.net", StartedAt: time.UnixMilli(1_700_000_000_000)}, []c.FileID{f(20), f(21), f(22)})
	Must(t, err)
	Must(t, lib.LabelBatch(ctx, 0, batch, "Armor sheets"))
}
