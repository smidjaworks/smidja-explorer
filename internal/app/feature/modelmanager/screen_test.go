package modelmanager

import (
	"context"
	"slices"
	"testing"

	"reflib/internal/app/apptest"
	c "reflib/internal/contracts"
	"reflib/internal/models"
	"reflib/internal/testkit"
)

func TestALicenceRowNamesItsVersion(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	cat, err := models.BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{"siglip2-so400m-16-384-v1": "29f74e6", "pixai-tagger-v0.9": "d8cf666", "gpu-pack-1.32.0": "1.32.0"} {
		e, ok := cat.Entry(id)
		if !ok {
			t.Fatalf("no %s", id)
		}
		if got := versionOf(e, e.Licences[0]); got != want {
			t.Errorf("%s: %q, want %q", id, got, want)
		}
	}
	if got := versionOf(models.CatalogueEntry{Kind: models.KindModel}, models.LicencePart{Source: "added by hand"}); got != "" {
		t.Errorf("no commit: %q", got)
	}
}

func TestCancellingASwitchKeepsTheActiveModel(t *testing.T) {
	t.Parallel()
	m, _, lib := newTestManager(t)
	ctx := context.Background()
	for _, id := range []string{"a", "b"} {
		if err := lib.PutModel(ctx, c.InstalledModel{ID: id, Role: c.RoleEmbedderImage, State: c.ModelReady}); err != nil {
			t.Fatal(err)
		}
	}
	if err := lib.SetActive(ctx, c.RoleEmbedderImage, "a"); err != nil {
		t.Fatal(err)
	}
	if err := lib.SetPending(ctx, c.RoleEmbedderImage, "b"); err != nil {
		t.Fatal(err)
	}
	if err := m.CancelSwitch(ctx, c.RoleEmbedderImage); err != nil {
		t.Fatal(err)
	}
	slots, err := lib.Roles(ctx)
	if err != nil || len(slots) != 1 || slots[0].Active != "a" || slots[0].Pending != "" {
		t.Fatalf("%+v %v", slots, err)
	}
}

func TestTheFolderIsShownOnlyWhenItCanBeUsed(t *testing.T) {
	t.Parallel()
	m, plat, _ := newTestManager(t)
	if err := m.RevealFolder(context.Background()); err != nil || len(plat.Revealed) != 1 {
		t.Fatalf("%v %v", err, plat.Revealed)
	}
	if err := m.setFolder(context.Background(), `Q:\not\there`); err != nil {
		t.Fatal(err)
	}
	if err := m.RevealFolder(context.Background()); apptest.Reason(err) == "" || len(plat.Revealed) != 1 {
		t.Fatalf("a missing folder: %v %v", err, plat.Revealed)
	}
}

// Each part of the GPU pack names the download it comes in (board 217, 5):
// ONNX Runtime its package, cuBLAS and cuDNN NVIDIA's archives.
func TestEachPartOfThePackNamesItsDownload(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	cat, err := models.BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	pack, ok := cat.Pack()
	if !ok {
		t.Fatal("no pack in the catalogue")
	}
	for _, l := range pack.Licences {
		from := partFrom(pack.Files, l.Text)
		if !slices.ContainsFunc(pack.Files, func(f models.File) bool { return f.URL == from }) {
			t.Errorf("part %s comes from %q", l.Part, from)
		}
	}
	if partFrom(pack.Files, "licences/none.txt") != "" {
		t.Error("a text in no download names one")
	}
}
