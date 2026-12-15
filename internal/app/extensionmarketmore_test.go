package app

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/feature/extensionmarket"
	"reflib/internal/extensions"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/markettest"
)

// The least level to install (board 211, 2): a version below it is refused
// before its download and a file's at Add; one installed below it keeps
// running, marked; its listing and its update say so.
func TestTheLeastLevelHoldsSourcesAndFiles(t *testing.T) {
	t.Parallel()
	src, at := servedSource(t, "own", market.KindStatic)
	src.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	r := newMarketRig(t, marketNow.Add(time.Minute), at)
	r.installFrom(t, "own", "")
	if v := r.view(t); v.Level != api.ExtensionLevelSigned || v.BelowLevel || v.SourceName != at.Name {
		t.Fatalf("installed %+v", v)
	}
	if err := r.x.SetMinLevel(tctx, "great"); err == nil {
		t.Error("a level that is none was set")
	}
	must(t, r.x.SetMinLevel(tctx, api.ExtensionLevelReviewed))
	if v := r.view(t); !v.BelowLevel {
		t.Errorf("one below the least is not marked: %+v", v)
	}
	src.Add(markettest.Item, "0.2.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.2.0", markettest.KeyA))
	src.SetSerial(101)
	ups, err := r.m.Updates(tctx)
	must(t, err)
	if len(ups.Updates) != 1 || ups.Updates[0].Waits != api.MarketWaitsLevel {
		t.Fatalf("updates %+v", ups.Updates)
	}
	asked := len(src.Requests())
	if _, err := r.m.Review(tctx, "own", markettest.Item, "0.2.0"); reason(err) != api.ReasonMarketBelowLevel {
		t.Errorf("a version below the least reviewed: %v", err)
	}
	if got := src.Requests()[asked:]; slices.ContainsFunc(got, func(p string) bool { return strings.HasSuffix(p, ".smidja-extension") }) {
		t.Errorf("downloaded below the least: %v", got)
	}
	d, err := r.m.Item(tctx, "own", markettest.Item)
	must(t, err)
	if !d.BelowLevel || !d.Versions[0].BelowLevel {
		t.Errorf("the listing below the least: %+v", d)
	}
	if _, err := r.x.AddPackage(tctx, fileOf(t, "0.1.0", markettest.KeyB)); reason(err) != api.ReasonMarketBelowLevel {
		t.Errorf("a file below the least added: %v", err)
	}
}

// A version revoked by a source that lists the item switches off the one
// installed from a file too (board 211, rule 6), named by that source; the
// version listed says it was revoked.
func TestARevocationReachesOneFromAFile(t *testing.T) {
	t.Parallel()
	src, at := servedSource(t, "lists", market.KindStatic)
	src.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	r := newMarketRig(t, marketNow.Add(time.Minute), at)
	file := filepath.Join(t.TempDir(), "versions.smidja-extension")
	must(t, os.WriteFile(file, markettest.Package(t, "0.1.0", markettest.KeyA), 0o644))
	_, err := r.x.AddPackage(tctx, file) // from a file, of the item the source lists
	must(t, err)
	must(t, r.lib.SetExtensionOn(tctx, "versions", true))
	src.RevokeVersion(markettest.Item, "0.1.0", "Sends files it should not")
	read, err := r.m.Refresh(tctx, "lists")
	must(t, err)
	if len(read.Revoked) != 1 {
		t.Fatalf("revoked %+v", read.Revoked)
	}
	v := r.view(t)
	if v.On || v.Off != api.ExtensionOffRevoked || v.RevokedBy != at.Name || v.RevokedKey || v.SourceName != "" {
		t.Fatalf("from a file, after the revocation %+v", v)
	}
	d, err := r.m.Item(tctx, "lists", markettest.Item)
	must(t, err)
	if len(d.Versions) != 1 || d.Versions[0].Revoked != "Sends files it should not" || d.Versions[0].RevokedMs == 0 {
		t.Errorf("versions %+v", d.Versions)
	}
}

// An update that needs a newer app says so instead of being left out;
// what changes says the permissions asked anew and a new key.
func TestUpdatesSayWhatWaitsAndWhatChanges(t *testing.T) {
	t.Parallel()
	src, at := servedSource(t, "own", market.KindMarketplace) // the kind that vouches for a new key
	src.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	r := newMarketRig(t, marketNow.Add(time.Minute), at)
	r.installFrom(t, "own", "")
	src.Add(markettest.Item, "0.3.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.3.0", markettest.KeyA))
	src.Change(markettest.Item, "0.3.0", func(v *market.Version) { v.Requires = ">=9.0.0" })
	src.SetSerial(101)
	ups, err := r.m.Updates(tctx)
	must(t, err)
	if len(ups.Updates) != 1 || ups.Updates[0].Waits != api.MarketWaitsApp || ups.Updates[0].Requires != ">=9.0.0" {
		t.Fatalf("updates %+v", ups.Updates)
	}
	src.Add(markettest.Item, "0.2.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyB), markettest.Package(t, "0.2.0", markettest.KeyB))
	src.Change(markettest.Item, "0.2.0", func(v *market.Version) {
		v.Attributes = json.RawMessage(`{"permissions":["` + extensions.PermCommand + `","` + extensions.PermFacts + `"]}`)
	})
	src.SetSerial(102)
	ups, err = r.m.Updates(tctx)
	must(t, err)
	u := ups.Updates[0]
	if u.Version != "0.2.0" || u.Waits != "" || !u.NewKey || !slices.Equal(u.AsksMore, []string{extensions.PermFacts}) {
		t.Fatalf("update %+v", u)
	}
}

// An owner's source is renamed; a built-in one is not, nor to nothing.
func TestAnOwnersSourceIsRenamed(t *testing.T) {
	t.Parallel()
	src, _ := servedSource(t, "x", market.KindStatic)
	r := newMarketRig(t, marketNow, market.Builtin()...)
	check, err := extensionmarket.CheckSource("https://example.test/ext", src.Public())
	must(t, err)
	s, err := r.m.AddSource(tctx, "Mine", "https://example.test/ext", src.Public(), check.Fingerprint)
	must(t, err)
	must(t, r.m.RenameSource(tctx, s.ID, "  Kana tools "))
	if st, _ := r.m.State(tctx); st.Sources[2].Name != "Kana tools" {
		t.Errorf("sources %+v", st.Sources)
	}
	if err := r.m.RenameSource(tctx, s.ID, " "); reason(err) != api.ReasonMarketSourceName {
		t.Errorf("renamed to nothing: %v", err)
	}
	if err := r.m.RenameSource(tctx, "smidja-marketplace", "Mine"); reason(err) != api.ReasonMarketBuiltIn {
		t.Errorf("a built-in source renamed: %v", err)
	}
}

// Cancel stops a download under way: Review says so, and nothing is kept.
func TestCancelStopsADownload(t *testing.T) {
	t.Parallel()
	src, inner := servedSource(t, "own", market.KindStatic)
	src.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	held := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if strings.HasSuffix(q.URL.Path, ".smidja-extension") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("PK"))
			w.(http.Flusher).Flush()
			<-q.Context().Done() // never more
			return
		}
		passOn(t, w, inner.Base+strings.TrimPrefix(q.URL.Path, "/"))
	}))
	t.Cleanup(held.Close)
	at := inner
	at.Base = held.URL + "/"
	r := newMarketRig(t, marketNow.Add(time.Minute), at)
	_, err := r.m.Refresh(tctx, "own")
	must(t, err)
	done := make(chan error, 1)
	go func() {
		_, err := r.m.Review(tctx, "own", markettest.Item, "")
		done <- err
	}()
	apptest.EventuallyWithin(t, marketSlow, "a download event", func() bool { return r.events.Count(api.EvMarketDownload) > 0 })
	must(t, r.m.Cancel(tctx, "own", markettest.Item))
	select {
	case err := <-done:
		if reason(err) != api.ReasonMarketCanceled {
			t.Errorf("a download cancelled: %v", err)
		}
	case <-time.After(marketSlow):
		t.Fatal("the download did not stop")
	}
	if _, err := r.m.Install(tctx, "own", markettest.Item, nil); reason(err) != api.ReasonMarketNotReviewed {
		t.Errorf("installed what was cancelled: %v", err)
	}
}

// A download its source stopped answering keeps what it got: Review again
// asks for the rest alone (board 209, Waiting for the source); Cancel
// drops it, and the next starts again.
func TestADownloadCutShortGoesOn(t *testing.T) {
	t.Parallel()
	src, inner := servedSource(t, "own", market.KindStatic)
	whole := markettest.Package(t, "0.1.0", markettest.KeyA)
	src.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), whole)
	var mu sync.Mutex
	ranges := []string{}
	cut := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if !strings.HasSuffix(q.URL.Path, ".smidja-extension") {
			passOn(t, w, inner.Base+strings.TrimPrefix(q.URL.Path, "/"))
			return
		}
		mu.Lock()
		ranges = append(ranges, q.Header.Get("Range"))
		cutNow := len(ranges) != 2
		mu.Unlock()
		if cutNow {
			w.Header().Set("Content-Length", strconv.Itoa(len(whole)))
			_, _ = w.Write(whole[:100])
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler)
		}
		http.ServeContent(w, q, "", time.Time{}, bytes.NewReader(whole))
	}))
	t.Cleanup(cut.Close)
	at := inner
	at.Base = cut.URL + "/"
	r := newMarketRig(t, marketNow.Add(time.Minute), at)
	if _, err := r.m.Review(tctx, "own", markettest.Item, ""); reason(err) != api.ReasonMarketUnreachable {
		t.Fatalf("cut short: %v", err)
	}
	if _, err := r.m.Review(tctx, "own", markettest.Item, ""); err != nil {
		t.Fatalf("went on: %v", err)
	}
	must(t, r.m.Cancel(tctx, "own", markettest.Item))
	if _, err := r.m.Review(tctx, "own", markettest.Item, ""); reason(err) != api.ReasonMarketUnreachable {
		t.Fatalf("cut short again: %v", err)
	}
	must(t, r.m.Cancel(tctx, "own", markettest.Item))
	_, _ = r.m.Review(tctx, "own", markettest.Item, "")
	mu.Lock()
	defer mu.Unlock()
	if want := []string{"", "bytes=100-", "", ""}; !slices.Equal(ranges, want) {
		t.Errorf("asked %q, want %q", ranges, want)
	}
}

// passOn answers w with what address answers.
func passOn(t *testing.T, w http.ResponseWriter, address string) {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, address, nil)
	must(t, err)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	defer func() { _ = resp.Body.Close() }()
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

// An item's page lists each version's release notes and checks; its README
// is read apart, once, a request in Sent, and checked; Updates gives the
// notes of each version since the installed one (the marketplace's
// decision 0015).
func TestTheReadmeNotesAndChecksAreShown(t *testing.T) {
	t.Parallel()
	src, at := servedSource(t, "own", market.KindStatic)
	src.Add(markettest.Item, "0.1.0", market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, "0.1.0", markettest.KeyA))
	r := newMarketRig(t, marketNow.Add(time.Minute), at)
	r.installFrom(t, "own", "")
	for _, v := range []string{"0.2.0", "0.3.0"} {
		src.Add(markettest.Item, v, market.LevelSigned, markettest.Fingerprint(markettest.KeyA), markettest.Package(t, v, markettest.KeyA))
		src.Change(markettest.Item, v, func(x *market.Version) {
			x.Notes = "- Changes of " + v + "."
			x.Checks = []market.Check{{ID: "package", By: market.BySource}, {ID: "conformance", By: market.ByPublisher}}
		})
	}
	src.SetReadme(markettest.Item, "0.3.0", "# Versions\n\nWhat it does.\n")
	src.SetSerial(101)
	ups, err := r.m.Updates(tctx)
	must(t, err)
	if n := ups.Updates[0].Notes; len(n) != 2 || n[0].Version != "0.3.0" || n[1].Notes != "- Changes of 0.2.0." {
		t.Fatalf("update notes %+v", n)
	}
	page, err := r.m.Item(tctx, "own", markettest.Item)
	must(t, err)
	if !page.Readme || page.Notes != "- Changes of 0.3.0." || len(page.Checks) != 2 || page.Checks[1].By != api.MarketByPublisher {
		t.Fatalf("page %+v", page.MarketVersion)
	}
	for range 2 {
		text, err := r.m.Readme(tctx, "own", markettest.Item, "")
		if err != nil || text != "# Versions\n\nWhat it does.\n" {
			t.Fatalf("readme %q, %v", text, err)
		}
	}
	readmes := 0
	for _, s := range r.b.Sent.Since(time.Time{}) {
		if s.What == api.SentMarketReadme {
			readmes++
		}
	}
	if readmes != 1 {
		t.Errorf("the README was asked %d times", readmes)
	}
	if text, err := r.m.Readme(tctx, "own", markettest.Item, "0.2.0"); err != nil || text != "" {
		t.Errorf("a version without a README: %q, %v", text, err)
	}
	rev, err := r.m.Review(tctx, "own", markettest.Item, "0.3.0")
	must(t, err)
	if len(rev.Checks) != 2 || rev.Checks[0].ID != "package" || rev.Checks[1].By != api.MarketByPublisher {
		t.Errorf("the review's checks %+v", rev.Checks)
	}
}
