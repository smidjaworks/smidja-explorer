package modelmanager

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/app/apptest"
	c "reflib/internal/contracts"
	"reflib/internal/library/memlib"
	"reflib/internal/models"
)

// twoLicences is an entry offered under the built-in Apache licence, with
// weights whose licence's text comes with their files.
func twoLicences(t *testing.T, m *Manager) models.CatalogueEntry {
	t.Helper()
	e := testEntry(t, "https://example.org", testBody)
	e.Licences = append(e.Licences[:1:1], models.LicencePart{
		Part: "weights-terms", SPDX: "LicenseRef-Weights", CardURL: "https://example.org/terms", Text: "licences/terms.txt",
		Source: "example/weights at 0123456789abcdef0123456789abcdef01234567",
	})
	offer(m, e)
	return e
}

// keep stores the entry as installed, its licence accepted at.
func keep(t *testing.T, lib *memlib.Library, e models.CatalogueEntry, at time.Time) {
	t.Helper()
	manifest, err := json.Marshal(e)
	apptest.Must(t, err)
	apptest.Must(t, lib.PutModel(context.Background(), c.InstalledModel{
		ID: e.ID, Role: c.RoleTaggerImage, Manifest: manifest, State: c.ModelReady, LicenceAccepted: at,
	}))
}

// A licence's text is the app's own copy, or the one kept with the files;
// before that one comes there is only where to read it. Once installed, the
// licence is the one it was installed under, whatever the catalogue says
// now.
func TestALicencesTextIsReadWhereItIs(t *testing.T) {
	t.Parallel()
	m, _, lib := newTestManager(t)
	ctx := context.Background()
	e := twoLicences(t, m)
	read := func(what, part, text, url string) {
		t.Helper()
		got, err := m.LicenceText(ctx, e.ID, part)
		if err != nil || got.Text != text || got.URL != url {
			t.Errorf("%s: %+v, %v", what, got, err)
		}
	}
	own := e.Licences[0]
	if models.EmbeddedText(own) == "" {
		t.Fatal("the app holds no text of the built-in licence")
	}
	read("the app's own", own.Part, models.EmbeddedText(own), own.CardURL)
	read("not downloaded yet", "weights-terms", "", "https://example.org/terms")
	path := filepath.Join(models.EntryDir(m.rootPath(ctx), e), "licences", "terms.txt")
	apptest.Must(t, os.MkdirAll(filepath.Dir(path), 0o755))
	apptest.Must(t, os.WriteFile(path, []byte("The terms."), 0o644))
	installed := e
	installed.Licences = append([]models.LicencePart{}, e.Licences...)
	installed.Licences[1].CardURL = "https://example.org/terms-then"
	keep(t, lib, installed, time.Now())
	read("kept with the files", "weights-terms", "The terms.", "https://example.org/terms-then")
	for _, at := range [][2]string{{"no-such-model", own.Part}, {e.ID, "no-such-part"}} {
		_, err := m.LicenceText(ctx, at[0], at[1])
		if want := apptest.Reason(errUnknown("")); want == "" || apptest.Reason(err) != want {
			t.Errorf("%v: %v, want %s", at, err, want)
		}
	}
}

// About lists the licences of what is installed alone, each with its
// version, when it was accepted, and whether its text is there; a row whose
// manifest cannot be read is passed over, not an error.
func TestTheDownloadedLicencesSayWhichTextsAreGone(t *testing.T) {
	t.Parallel()
	m, _, lib := newTestManager(t)
	ctx := context.Background()
	e := twoLicences(t, m)
	if got, err := m.DownloadedLicences(ctx); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("nothing installed: %+v, %v", got, err)
	}
	at := time.UnixMilli(1_790_000_000_000)
	keep(t, lib, e, at)
	apptest.Must(t, lib.PutModel(ctx, c.InstalledModel{ID: "broken", Role: c.RoleEmbedderImage, Manifest: json.RawMessage(`{}`), State: c.ModelReady}))
	path := filepath.Join(models.EntryDir(m.rootPath(ctx), e), "licences", "terms.txt")
	apptest.Must(t, os.MkdirAll(filepath.Dir(path), 0o755))
	apptest.Must(t, os.WriteFile(path, []byte("The terms."), 0o644))
	got, err := m.DownloadedLicences(ctx)
	apptest.Must(t, err)
	if len(got) != 2 {
		t.Fatalf("%d rows, want the entry's two licences: %+v", len(got), got)
	}
	if first := got[0]; !first.Missing || first.ID != e.ID || first.Part != e.Licences[0].Part || first.SPDX != e.Licences[0].SPDX {
		t.Errorf("the text that is not there: %+v", first)
	}
	if terms := got[1]; terms.Missing || terms.Path != path || terms.Version != "0123456" || terms.AcceptedMs != at.UnixMilli() {
		t.Errorf("the text that is there: %+v", terms)
	}
}
