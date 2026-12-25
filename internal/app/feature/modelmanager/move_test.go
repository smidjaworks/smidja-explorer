package modelmanager

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/setting"
	c "reflib/internal/contracts"
	"reflib/internal/models"
)

// installed is the small tagger downloaded and ready.
func installedTest(t *testing.T) dl {
	t.Helper()
	d := downloadTest(t)
	d.download(t)
	settle(t, d.m)
	if err := d.lib.SetModelState(context.Background(), d.e.ID, c.ModelReady, ""); err != nil {
		t.Fatal(err)
	}
	return d
}

func allowDelete(t *testing.T, d dl) {
	t.Helper()
	if err := d.lib.PutSetting(context.Background(), settingAllowDelete, "true"); err != nil {
		t.Fatal(err)
	}
	d.plat.BinDir = t.TempDir()
}

func TestAMoveOnOneDriveRenamesTheFolders(t *testing.T) {
	t.Parallel()
	d := installedTest(t)
	old := d.file()
	to := filepath.Join(t.TempDir(), "elsewhere")
	out, err := d.m.MoveFolder(context.Background(), to)
	if err != nil {
		t.Fatal(err)
	}
	if out.Path != to || len(out.Left) != 0 || len(d.plat.Renamed) != 1 || len(d.plat.Copied) != 0 {
		t.Fatalf("%+v, renamed %v", out, d.plat.Renamed)
	}
	if d.m.rootPath(context.Background()) != to || !models.FileExists(d.file()) || models.FileExists(old) {
		t.Fatalf("the model is not in the new folder: %s", d.file())
	}
}

// llama-server's folder is the app's as the other two are: a move takes it.
func TestAMoveCarriesLlamaServer(t *testing.T) {
	t.Parallel()
	d := installedTest(t)
	writeFile(t, d.m.rootPath(context.Background()), "llama-server/b1/llama-server.exe", "ours")
	to := filepath.Join(t.TempDir(), "elsewhere")
	if _, err := d.m.MoveFolder(context.Background(), to); err != nil {
		t.Fatal(err)
	}
	if !models.FileExists(filepath.Join(to, "llama-server", "b1", "llama-server.exe")) {
		t.Fatal("llama-server stayed behind")
	}
}

func TestAMoveToAnotherDriveLeavesTheOldCopiesWhileDeletingIsOff(t *testing.T) {
	t.Parallel()
	d := installedTest(t)
	d.m.sameDrive = func(string, string) bool { return false }
	oldDir := filepath.Join(d.m.rootPath(context.Background()), "models")
	old := d.file()
	to := filepath.Join(t.TempDir(), "other drive")
	out, err := d.m.MoveFolder(context.Background(), to)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(out.Left, []string{oldDir}) || out.Trashed != 0 || len(d.plat.Trashed) != 0 {
		t.Fatalf("%+v, trashed %v", out, d.plat.Trashed)
	}
	if !models.FileExists(old) || !models.FileExists(d.file()) || d.file() == old {
		t.Fatal("the copy or the original is missing")
	}
}

func TestAMoveToAnotherDriveSendsTheOldCopiesToTheBinWhileDeletingIsOn(t *testing.T) {
	t.Parallel()
	d := installedTest(t)
	allowDelete(t, d)
	d.m.sameDrive = func(string, string) bool { return false }
	oldDir := filepath.Join(d.m.rootPath(context.Background()), "models")
	old := d.file()
	out, err := d.m.MoveFolder(context.Background(), filepath.Join(t.TempDir(), "other drive"))
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Left) != 0 || out.Trashed != 3 || !slices.Contains(d.plat.Trashed, old) {
		t.Fatalf("%+v, trashed %v", out, d.plat.Trashed)
	}
	if models.FileExists(oldDir) || !models.FileExists(d.file()) {
		t.Fatal("the old folder stayed, or the new copy is missing")
	}
}

func TestACopyThatFailsLeavesTheOldFolderInUse(t *testing.T) {
	t.Parallel()
	d := installedTest(t)
	d.m.sameDrive = func(string, string) bool { return false }
	d.plat.FailCopy = map[string]error{"model.onnx": errors.New("the drive went away")}
	before := d.m.rootPath(context.Background())
	_, err := d.m.MoveFolder(context.Background(), filepath.Join(t.TempDir(), "other drive"))
	if apptest.Reason(err) != api.ReasonModelsMoveFailed || d.m.rootPath(context.Background()) != before || !models.FileExists(d.file()) {
		t.Fatalf("%v; folder %s", err, d.m.rootPath(context.Background()))
	}
}

// A copy that stopped part way goes on when the same folder is chosen
// again: what it copied right is kept, what it left cut short is written
// over, and only then is the folder in use.
func TestAMoveGoesOnWhereItsCopyStopped(t *testing.T) {
	t.Parallel()
	d := installedTest(t)
	d.m.sameDrive = func(string, string) bool { return false }
	ctx := context.Background()
	to := filepath.Join(t.TempDir(), "other drive")
	manifest := filepath.Join(filepath.Dir(d.file()), models.ManifestName)
	model := filepath.Join(to, relTo(d.m.rootPath(ctx), d.file()))
	d.plat.FailCopy = map[string]error{models.ManifestName: errors.New("the drive went away")}
	if _, err := d.m.MoveFolder(ctx, to); apptest.Reason(err) != api.ReasonModelsMoveFailed || !models.FileExists(model) {
		t.Fatalf("the copy did not stop after the model: %v", err)
	}
	if err := d.m.CheckMove(ctx, filepath.Join(filepath.Dir(to), "another")); err != nil {
		t.Errorf("another folder: %v", err)
	}
	copied := len(d.plat.Copied)
	cut := filepath.Join(filepath.Dir(model), models.ManifestName)
	if err := os.WriteFile(cut, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	d.plat.FailCopy = nil
	if err := d.m.CheckMove(ctx, to); err != nil {
		t.Fatalf("the same folder again: %v", err)
	}
	if _, err := d.m.MoveFolder(ctx, to); err != nil {
		t.Fatal(err)
	}
	if d.m.rootPath(ctx) != to || len(d.plat.Copied) != copied {
		t.Errorf("folder %s, %d files copied again", d.m.rootPath(ctx), len(d.plat.Copied)-copied)
	}
	want, err := os.ReadFile(manifest)
	if got, gerr := os.ReadFile(cut); err != nil || gerr != nil || !bytes.Equal(got, want) {
		t.Errorf("the file cut short stayed: %v %v", err, gerr)
	}
	if last, _ := setting.Read[string](ctx, d.lib, settingMoveTarget); last != "" {
		t.Errorf("the folder is still remembered: %s", last)
	}
}

// A drive without the room refuses the copy before a byte is written, and
// the folder stays free to be chosen again.
func TestAMoveThatDoesNotFitCopiesNothing(t *testing.T) {
	t.Parallel()
	d := installedTest(t)
	d.m.sameDrive = func(string, string) bool { return false }
	d.plat.SetFreeBytes(int64(len(testBody)))
	to := filepath.Join(t.TempDir(), "other drive")
	if _, err := d.m.MoveFolder(context.Background(), to); apptest.Reason(err) != api.ReasonModelsMoveNoRoom {
		t.Fatalf("%v", err)
	}
	if len(d.plat.Copied) != 0 || holdsModels(to) {
		t.Errorf("copied %v", d.plat.Copied)
	}
}

func TestAMoveIsRefusedWhereItCannotGo(t *testing.T) {
	t.Parallel()
	d := installedTest(t)
	ctx := context.Background()
	root := d.m.rootPath(ctx)
	taken := t.TempDir()
	writeFile(t, taken, "models/x/model.onnx", "someone's")
	server := t.TempDir() // the owner's own llama.cpp build
	writeFile(t, server, "llama-server/b1/llama-server.exe", "someone's")
	file := writeFile(t, t.TempDir(), "a file", "x")
	cases := map[string]string{
		root:                              api.ReasonModelsMoveSame,
		filepath.Join(root, "inner"):      api.ReasonModelsMoveSame,
		filepath.Join(root, "..inner"):    api.ReasonModelsMoveSame, // a name that starts with two dots is still inside
		taken:                             api.ReasonModelsMoveTaken,
		server:                            api.ReasonModelsMoveTaken,
		filepath.Join(file, "below file"): api.ReasonModelsFolder,
	}
	for to, want := range cases {
		if _, err := d.m.MoveFolder(ctx, to); apptest.Reason(err) != want {
			t.Errorf("%s: %v, want %s", to, err, want)
		}
	}
}

// The models folder never moves into a library folder nor above one:
// refused before the move is asked about, and by the move itself (board
// 160).
func TestAMoveIntoOrAboveALibraryFolderIsRefused(t *testing.T) {
	t.Parallel()
	d := installedTest(t)
	ctx := context.Background()
	before := d.m.rootPath(ctx)
	library := t.TempDir()
	d.m.Libraries = func(context.Context) ([]string, error) { return []string{library}, nil }
	for to, want := range map[string]string{
		filepath.Join(library, "models"): api.ReasonMoveInLibrary,
		filepath.Dir(library):            api.ReasonMoveHoldsLibrary,
	} {
		if err := d.m.CheckMove(ctx, to); apptest.Reason(err) != want {
			t.Errorf("check %s: %v, want %s", to, err, want)
		}
		if _, err := d.m.MoveFolder(ctx, to); apptest.Reason(err) != want {
			t.Errorf("move %s: %v, want %s", to, err, want)
		}
	}
	if d.m.rootPath(ctx) != before || models.FileExists(filepath.Join(library, "models")) {
		t.Error("a refused move moved the models or made the folder")
	}
	if err := d.m.CheckMove(ctx, filepath.Join(t.TempDir(), "apart")); err != nil {
		t.Errorf("a folder apart: %v", err)
	}
}

func TestAMoveWaitsForADownload(t *testing.T) {
	t.Parallel()
	d := downloadTest(t)
	d.srv.hold = make(chan struct{})
	defer close(d.srv.hold)
	d.download(t)
	if _, err := d.m.MoveFolder(context.Background(), filepath.Join(t.TempDir(), "x")); apptest.Reason(err) != api.ReasonModelBusy {
		t.Fatalf("%v", err)
	}
}

func TestRemovingLeavesTheFilesWhileDeletingIsOff(t *testing.T) {
	t.Parallel()
	d := installedTest(t)
	out, err := d.m.Remove(context.Background(), d.e.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(out.Left, []string{filepath.Dir(d.file())}) || out.Trashed != 0 || !models.FileExists(d.file()) {
		t.Fatalf("%+v", out)
	}
	if _, err := d.lib.Model(context.Background(), d.e.ID); !errors.Is(err, c.ErrNoRow) {
		t.Fatalf("the row stayed: %v", err)
	}
}

func TestRemovingSendsOnlyTheAppsOwnFilesToTheBin(t *testing.T) {
	t.Parallel()
	d := installedTest(t)
	allowDelete(t, d)
	if err := os.WriteFile(d.file(), []byte("changed by the owner"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := d.m.Remove(context.Background(), d.e.ID)
	if err != nil {
		t.Fatal(err)
	}
	if out.Trashed != 2 || slices.Contains(d.plat.Trashed, d.file()) || !models.FileExists(d.file()) {
		t.Fatalf("%+v, trashed %v", out, d.plat.Trashed)
	}
	if !slices.Equal(out.Left, []string{filepath.Dir(d.file())}) {
		t.Fatalf("left %v", out.Left)
	}
}
