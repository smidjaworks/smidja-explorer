package extensions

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
	"reflib/internal/extensions"
	"reflib/internal/extensions/market"
)

// The least level to install (board 211, 2): a version below it is refused
// before its download and a file's at Add; one installed below it keeps
// running, marked; its listing and its update say so.
func TestTheLeastLevelHoldsSourcesAndFiles(t *testing.T) {
	src, at := servedSource(t, "own", market.KindStatic)
	src.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.1.0", keyA))
	r := marketRig(t, marketNow.Add(time.Minute), at)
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
	src.Add(item, "0.2.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.2.0", keyA))
	src.SetSerial(101)
	ups, err := r.x.MarketUpdates(tctx)
	must(t, err)
	if len(ups.Updates) != 1 || ups.Updates[0].Waits != api.MarketWaitsLevel {
		t.Fatalf("updates %+v", ups.Updates)
	}
	asked := len(src.Requests())
	if _, err := r.x.Review(tctx, "own", item, "0.2.0"); reason(err) != api.ReasonMarketBelowLevel {
		t.Errorf("a version below the least reviewed: %v", err)
	}
	if got := src.Requests()[asked:]; slices.ContainsFunc(got, func(p string) bool { return strings.HasSuffix(p, ".smidja-extension") }) {
		t.Errorf("downloaded below the least: %v", got)
	}
	d, err := r.x.Item(tctx, "own", item)
	must(t, err)
	if !d.BelowLevel || !d.Versions[0].BelowLevel {
		t.Errorf("the listing below the least: %+v", d)
	}
	if _, err := r.x.AddPackage(tctx, packageFile(t, "0.1.0", keyB)); reason(err) != api.ReasonMarketBelowLevel {
		t.Errorf("a file below the least added: %v", err)
	}
}

// A file's review says its level, and the least when it is below.
func TestAFilesReviewSaysItsLevel(t *testing.T) {
	r := newRig(t)
	must(t, r.x.SetMinLevel(tctx, api.ExtensionLevelVerifiedPublisher))
	rev, err := r.x.ReviewFile(tctx, packageFile(t, "0.1.0", keyA))
	must(t, err)
	if rev.Level != api.ExtensionLevelSigned || rev.MinLevel != api.ExtensionLevelVerifiedPublisher {
		t.Errorf("review %+v", rev)
	}
	// Below the least, a new one is reviewed before Add: all it asks and says (board 211).
	if rev.About["en"] != "A test." || !slices.Equal(rev.NewPermissions, []string{extensions.PermCommand}) || len(rev.NewCommands) != 1 {
		t.Errorf("a new one's review %+v", rev)
	}
	must(t, r.x.SetMinLevel(tctx, api.ExtensionLevelAny))
	rev, err = r.x.ReviewFile(tctx, packageFile(t, "0.1.0", keyA))
	must(t, err)
	if rev.MinLevel != "" {
		t.Errorf("review under Any %+v", rev)
	}
	if l, _ := NewExtensionService(r.x).List(tctx); l.MinLevel != api.ExtensionLevelAny {
		t.Errorf("list's least level %q", l.MinLevel)
	}
}

// A version revoked by a source that lists the item switches off the one
// installed from a file too (board 211, rule 6), named by that source; the
// version listed says it was revoked.
func TestARevocationReachesOneFromAFile(t *testing.T) {
	src, at := servedSource(t, "lists", market.KindStatic)
	src.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.1.0", keyA))
	r := marketRig(t, marketNow.Add(time.Minute), at)
	file := filepath.Join(t.TempDir(), "versions.smidja-extension")
	must(t, os.WriteFile(file, packageBytes(t, "0.1.0", keyA), 0o644))
	_, err := r.x.AddPackage(tctx, file) // from a file, of the item the source lists
	must(t, err)
	must(t, r.lib.SetExtensionOn(tctx, "versions", true))
	src.RevokeVersion(item, "0.1.0", "Sends files it should not")
	read, err := r.x.Refresh(tctx, "lists")
	must(t, err)
	if len(read.Revoked) != 1 {
		t.Fatalf("revoked %+v", read.Revoked)
	}
	v := r.view(t)
	if v.On || v.Off != api.ExtensionOffRevoked || v.RevokedBy != at.Name || v.RevokedKey || v.SourceName != "" {
		t.Fatalf("from a file, after the revocation %+v", v)
	}
	d, err := r.x.Item(tctx, "lists", item)
	must(t, err)
	if len(d.Versions) != 1 || d.Versions[0].Revoked != "Sends files it should not" || d.Versions[0].RevokedMs == 0 {
		t.Errorf("versions %+v", d.Versions)
	}
}

// An update that needs a newer app says so instead of being left out;
// what changes says the permissions asked anew and a new key.
func TestUpdatesSayWhatWaitsAndWhatChanges(t *testing.T) {
	src, at := servedSource(t, "own", market.KindStatic)
	src.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.1.0", keyA))
	r := marketRig(t, marketNow.Add(time.Minute), at)
	r.installFrom(t, "own", "")
	src.Add(item, "0.3.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.3.0", keyA))
	src.Change(item, "0.3.0", func(v *market.Version) { v.Requires = ">=9.0.0" })
	src.SetSerial(101)
	ups, err := r.x.MarketUpdates(tctx)
	must(t, err)
	if len(ups.Updates) != 1 || ups.Updates[0].Waits != api.MarketWaitsApp || ups.Updates[0].Requires != ">=9.0.0" {
		t.Fatalf("updates %+v", ups.Updates)
	}
	src.Add(item, "0.2.0", market.LevelSigned, fingerprint(keyB), packageBytes(t, "0.2.0", keyB))
	src.Change(item, "0.2.0", func(v *market.Version) {
		v.Attributes = json.RawMessage(`{"permissions":["` + extensions.PermCommand + `","` + extensions.PermFacts + `"]}`)
	})
	src.SetSerial(102)
	ups, err = r.x.MarketUpdates(tctx)
	must(t, err)
	u := ups.Updates[0]
	if u.Version != "0.2.0" || u.Waits != "" || !u.NewKey || !slices.Equal(u.AsksMore, []string{extensions.PermFacts}) {
		t.Fatalf("update %+v", u)
	}
}

// The daily check is off by default; on, it reads the sources while the
// marketplace is on and tells the UI once of what is new.
func TestTheDailyCheckTellsWhatIsNew(t *testing.T) {
	src, at := servedSource(t, "own", market.KindStatic)
	src.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.1.0", keyA))
	r := marketRig(t, marketNow.Add(time.Minute), at)
	r.installFrom(t, "own", "")
	if st, _ := r.x.MarketState(tctx); st.Daily {
		t.Fatal("the daily check is on by default")
	}
	src.Add(item, "0.2.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.2.0", keyA))
	src.SetSerial(101)
	r.x.dailyCheck(tctx)
	if n := r.events.Count(api.EvMarketChecked); n != 0 {
		t.Fatalf("checked while off: %d", n)
	}
	must(t, r.x.SetDailyCheck(tctx, true))
	r.x.dailyCheck(tctx)
	got, ok := r.events.Last(api.EvMarketChecked).(api.MarketChecked)
	if !ok || got.New != 1 || len(got.Updates) != 1 {
		t.Fatalf("checked %+v", got)
	}
	r.x.dailyCheck(tctx)
	if again, _ := r.events.Last(api.EvMarketChecked).(api.MarketChecked); again.New != 0 {
		t.Errorf("told again: %+v", again)
	}
	must(t, r.x.SwitchMarket(tctx, false))
	asked := len(src.Requests())
	r.x.dailyCheck(tctx)
	if len(src.Requests()) != asked {
		t.Error("the daily check asked with the marketplace off")
	}
}

// An owner's source is renamed; a built-in one is not, nor to nothing.
func TestAnOwnersSourceIsRenamed(t *testing.T) {
	src, _ := servedSource(t, "x", market.KindStatic)
	r := marketRig(t, marketNow, market.Builtin()...)
	check, err := CheckSource("https://example.test/ext", src.Public())
	must(t, err)
	s, err := r.x.AddSource(tctx, "Mine", "https://example.test/ext", src.Public(), check.Fingerprint)
	must(t, err)
	must(t, r.x.RenameSource(tctx, s.ID, "  Kana tools "))
	if st, _ := r.x.MarketState(tctx); st.Sources[2].Name != "Kana tools" {
		t.Errorf("sources %+v", st.Sources)
	}
	if err := r.x.RenameSource(tctx, s.ID, " "); reason(err) != api.ReasonMarketSourceName {
		t.Errorf("renamed to nothing: %v", err)
	}
	if err := r.x.RenameSource(tctx, "smidja-marketplace", "Mine"); reason(err) != api.ReasonMarketBuiltIn {
		t.Errorf("a built-in source renamed: %v", err)
	}
}

// Cancel stops a download under way: Review says so, and nothing is kept.
func TestCancelStopsADownload(t *testing.T) {
	src, inner := servedSource(t, "own", market.KindStatic)
	src.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.1.0", keyA))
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
	r := marketRig(t, marketNow.Add(time.Minute), at)
	_, err := r.x.Refresh(tctx, "own")
	must(t, err)
	done := make(chan error, 1)
	go func() {
		_, err := r.x.Review(tctx, "own", item, "")
		done <- err
	}()
	waitFor(t, func() bool { return r.events.Count(api.EvMarketDownload) > 0 })
	must(t, r.x.Cancel(tctx, "own", item))
	select {
	case err := <-done:
		if reason(err) != api.ReasonMarketCanceled {
			t.Errorf("a download cancelled: %v", err)
		}
	case <-time.After(slow):
		t.Fatal("the download did not stop")
	}
	if _, err := r.x.Install(tctx, "own", item, nil); reason(err) != api.ReasonMarketNotReviewed {
		t.Errorf("installed what was cancelled: %v", err)
	}
}

// A download its source stopped answering keeps what it got: Review again
// asks for the rest alone (board 209, Waiting for the source); Cancel
// drops it, and the next starts again.
func TestADownloadCutShortGoesOn(t *testing.T) {
	src, inner := servedSource(t, "own", market.KindStatic)
	whole := packageBytes(t, "0.1.0", keyA)
	src.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyA), whole)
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
	r := marketRig(t, marketNow.Add(time.Minute), at)
	if _, err := r.x.Review(tctx, "own", item, ""); reason(err) != api.ReasonMarketUnreachable {
		t.Fatalf("cut short: %v", err)
	}
	if _, err := r.x.Review(tctx, "own", item, ""); err != nil {
		t.Fatalf("went on: %v", err)
	}
	must(t, r.x.Cancel(tctx, "own", item))
	if _, err := r.x.Review(tctx, "own", item, ""); reason(err) != api.ReasonMarketUnreachable {
		t.Fatalf("cut short again: %v", err)
	}
	must(t, r.x.Cancel(tctx, "own", item))
	_, _ = r.x.Review(tctx, "own", item, "")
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

// waitFor waits until ok, a while at most.
func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(slow)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatal("waited too long")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// An item's page lists each version's release notes and checks; its README
// is read apart, once, a request in Sent, and checked; Updates gives the
// notes of each version since the installed one (the marketplace's
// decision 0015).
func TestTheReadmeNotesAndChecksAreShown(t *testing.T) {
	src, at := servedSource(t, "own", market.KindStatic)
	src.Add(item, "0.1.0", market.LevelSigned, fingerprint(keyA), packageBytes(t, "0.1.0", keyA))
	r := marketRig(t, marketNow.Add(time.Minute), at)
	r.installFrom(t, "own", "")
	for _, v := range []string{"0.2.0", "0.3.0"} {
		src.Add(item, v, market.LevelSigned, fingerprint(keyA), packageBytes(t, v, keyA))
		src.Change(item, v, func(x *market.Version) {
			x.Notes = "- Changes of " + v + "."
			x.Checks = []market.Check{{ID: "package", By: market.BySource}, {ID: "conformance", By: market.ByPublisher}}
		})
	}
	src.SetReadme(item, "0.3.0", "# Versions\n\nWhat it does.\n")
	src.SetSerial(101)
	ups, err := r.x.MarketUpdates(tctx)
	must(t, err)
	if n := ups.Updates[0].Notes; len(n) != 2 || n[0].Version != "0.3.0" || n[1].Notes != "- Changes of 0.2.0." {
		t.Fatalf("update notes %+v", n)
	}
	page, err := r.x.Item(tctx, "own", item)
	must(t, err)
	if !page.Readme || page.Notes != "- Changes of 0.3.0." || len(page.Checks) != 2 || page.Checks[1].By != api.MarketByPublisher {
		t.Fatalf("page %+v", page.MarketVersion)
	}
	for range 2 {
		text, err := r.x.Readme(tctx, "own", item, "")
		if err != nil || text != "# Versions\n\nWhat it does.\n" {
			t.Fatalf("readme %q, %v", text, err)
		}
	}
	readmes := 0
	for _, s := range r.x.b.Sent.Since(time.Time{}) {
		if s.What == api.SentMarketReadme {
			readmes++
		}
	}
	if readmes != 1 {
		t.Errorf("the README was asked %d times", readmes)
	}
	if text, err := r.x.Readme(tctx, "own", item, "0.2.0"); err != nil || text != "" {
		t.Errorf("a version without a README: %q, %v", text, err)
	}
	rev, err := r.x.Review(tctx, "own", item, "0.3.0")
	must(t, err)
	if len(rev.Checks) != 2 || rev.Checks[0].ID != "package" || rev.Checks[1].By != api.MarketByPublisher {
		t.Errorf("the review's checks %+v", rev.Checks)
	}
}
