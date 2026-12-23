package app

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"

	c "reflib/internal/contracts"
)

// A picture dragged from a web browser onto a folder (board 136): saved
// by a copy of the transfer, from a scratch file of the app's own.

// webKept keeps the window.webpicture events a core sends.
type webKept struct {
	mu   sync.Mutex
	seen []api.WebPictureDrop
}

func (w *webKept) emit(name string, data any) {
	if d, ok := data.(api.WebPictureDrop); ok && name == api.EvWebPicture {
		w.mu.Lock()
		w.seen = append(w.seen, d)
		w.mu.Unlock()
	}
}

type webRig struct {
	*transferRig
	wait  func(id int64, phase string) api.Transfer
	kept  *webKept
	at    browse.DropTarget
	dir   string
	asked atomic.Int32 // requests the test server had
}

func newWebRig(t *testing.T) *webRig {
	t.Helper()
	r, wait := newTransferRig(t)
	r.core.DataDir = t.TempDir()
	w := &webRig{transferRig: r, wait: wait, kept: &webKept{}}
	r.core.UseEvents(w.kept.emit)
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	w.at, w.dir = browse.DropTarget{Dir: strconv.FormatInt(sub.ID, 10)}, sub.Path
	return w
}

// serve answers every request with body, as a picture's address would.
func (w *webRig) serve(t *testing.T, body []byte) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(out http.ResponseWriter, _ *http.Request) {
		w.asked.Add(1)
		_, _ = out.Write(body)
	}))
	t.Cleanup(srv.Close)
	w.core.WebClient = srv.Client()
	return srv.URL
}

// refused is the reason of the one refusal told, "" for none.
func (w *webRig) refused() string {
	w.kept.mu.Lock()
	defer w.kept.mu.Unlock()
	if len(w.kept.seen) != 1 {
		return ""
	}
	return w.kept.seen[0].Reason
}

// scratchLeft says whether a scratch file of a browser's picture is left in the data folder.
func (w *webRig) scratchLeft(t *testing.T) bool {
	t.Helper()
	left, err := filepath.Glob(filepath.Join(w.core.DataDir, "reflib-web-*.scratch"))
	must(t, err)
	return len(left) > 0
}

func TestAPictureABrowserHandsOverIsCopiedIntoTheFolder(t *testing.T) {
	t.Parallel()
	w := newWebRig(t)
	pic := append(append([]byte{}, pngHead...), "the rest"...)
	id, err := w.core.DroppedWeb(tctx, WebPicture{Name: "cat.png", Data: pic}, w.at)
	if err != nil {
		t.Fatal(err)
	}
	tr := w.wait(id, "done")
	if tr.Op != "copy" || tr.Kind != "web" || tr.Done != 1 {
		t.Fatalf("the transfer: %+v", tr)
	}
	got, err := os.ReadFile(filepath.Join(w.dir, "cat.png"))
	if err != nil || !bytes.Equal(got, pic) {
		t.Fatalf("saved %q, %v", got, err)
	}
	if w.scratchLeft(t) {
		t.Fatal("the scratch file is left once the transfer ended")
	}
	if w.asked.Load() != 0 {
		t.Fatal("a picture the browser gave was fetched")
	}
}

func TestANameTakenAsksTheTransfersQuestion(t *testing.T) {
	t.Parallel()
	w := newWebRig(t)
	putFiles(t, w.dir, map[string]string{"cat.png": "here before"})
	id, err := w.core.DroppedWeb(tctx, WebPicture{Name: "cat.png", Data: pngHead}, w.at)
	if err != nil {
		t.Fatal(err)
	}
	tr := w.wait(id, "asking")
	if tr.Clash == nil || tr.Clash.Name != "cat.png" || tr.Clash.KeepName != "cat (2).png" {
		t.Fatalf("the question: %+v", tr.Clash)
	}
	must(t, w.ops.AnswerClash(id, tr.Clash.Seq, "keep_both", false))
	w.wait(id, "done")
	if got, _ := os.ReadFile(filepath.Join(w.dir, "cat (2).png")); !bytes.Equal(got, pngHead) {
		t.Fatalf("kept both: %q", got)
	}
}

// A picture that failed keeps its scratch file, so it can be tried again;
// the file goes once that has worked.
func TestAPictureThatFailedCanBeTriedAgain(t *testing.T) {
	t.Parallel()
	w := newWebRig(t)
	putFiles(t, w.dir, map[string]string{"cat.png": "here before"})
	id, err := w.core.DroppedWeb(tctx, WebPicture{Name: "cat.png", Data: pngHead}, w.at)
	must(t, err)
	tr := w.wait(id, "asking")
	scratch, err := filepath.Glob(filepath.Join(w.core.DataDir, "reflib-web-*.scratch"))
	if err != nil || len(scratch) != 1 {
		t.Fatalf("the scratch file: %v, %v", scratch, err)
	}
	w.plat.FailCopy = map[string]error{filepath.Base(scratch[0]): c.ErrDiskFull}
	must(t, w.ops.AnswerClash(id, tr.Clash.Seq, "keep_both", false))
	if tr = w.wait(id, "done"); len(tr.Failed) != 1 || !w.scratchLeft(t) {
		t.Fatalf("after the failure: %+v, scratch left %v", tr, w.scratchLeft(t))
	}
	w.plat.FailCopy = nil
	again, err := w.ops.RetryTransfer(id)
	must(t, err)
	tr = w.wait(again, "asking")
	must(t, w.ops.AnswerClash(again, tr.Clash.Seq, "keep_both", false))
	w.wait(again, "done")
	if got, _ := os.ReadFile(filepath.Join(w.dir, "cat (2).png")); !bytes.Equal(got, pngHead) || w.scratchLeft(t) {
		t.Fatalf("tried again: %q, scratch left %v", got, w.scratchLeft(t))
	}
}

// A picture whose transfer is cancelled, while it asks or before it started,
// leaves no scratch file.
func TestACancelledPictureLeavesNoScratchFile(t *testing.T) {
	t.Parallel()
	w := newWebRig(t)
	putFiles(t, w.dir, map[string]string{"cat.png": "here before"})
	asks, err := w.core.DroppedWeb(tctx, WebPicture{Name: "cat.png", Data: pngHead}, w.at)
	must(t, err)
	w.wait(asks, "asking")
	waits, err := w.core.DroppedWeb(tctx, WebPicture{Name: "dog.png", Data: pngHead}, w.at)
	must(t, err)
	must(t, w.ops.CancelTransfer(waits))
	must(t, w.ops.CancelTransfer(asks))
	w.wait(asks, "cancelled")
	w.wait(waits, "cancelled")
	if w.scratchLeft(t) {
		t.Fatal("a scratch file is left")
	}
}

func TestAnAddressAloneIsFetchedAndRecordedInTheSentList(t *testing.T) {
	t.Parallel()
	w := newWebRig(t)
	address := w.serve(t, jpegHead) + "/img/sunset"
	id, err := w.core.DroppedWeb(tctx, WebPicture{URL: address}, w.at)
	if err != nil {
		t.Fatal(err)
	}
	w.wait(id, "done")
	if _, err := os.Stat(filepath.Join(w.dir, "sunset.jpg")); err != nil {
		t.Fatalf("named by its address and type: %v", err)
	}
	sent := w.core.Sent.Since(time.Now().Add(-time.Hour))
	if len(sent) != 1 || sent[0].What != api.SentWebPicture || sent[0].Got != "jpg" || sent[0].Host == "" {
		t.Fatalf("the sent list: %+v", sent)
	}
}

func TestThePictureOfTheHTMLIsFetchedWhenTheAddressIsAPage(t *testing.T) {
	t.Parallel()
	w := newWebRig(t)
	base := w.serve(t, webpHead)
	html := `Version:0.9` + "\r\n" + `SourceURL:` + base + "/post/1\r\n" + `<img src="/media/a.webp">`
	id, err := w.core.DroppedWeb(tctx, WebPicture{HTML: html}, w.at)
	if err != nil {
		t.Fatal(err)
	}
	w.wait(id, "done")
	if _, err := os.Stat(filepath.Join(w.dir, "a.webp")); err != nil {
		t.Fatal(err)
	}
}

func TestWithFetchingOffAnAddressAloneIsRefusedAndNothingAsked(t *testing.T) {
	t.Parallel()
	w := newWebRig(t)
	address := w.serve(t, pngHead) + "/a.png"
	must(t, w.core.Put(tctx, keyFetchDropped, false))
	if _, err := w.core.DroppedWeb(tctx, WebPicture{URL: address}, w.at); err == nil {
		t.Fatal("saved with fetching off")
	}
	if w.refused() != api.ReasonWebFetchOff || w.asked.Load() != 0 {
		t.Fatalf("refused %q, %d requests", w.refused(), w.asked.Load())
	}
}

func TestWhatHoldsNoPictureIsRefused(t *testing.T) {
	t.Parallel()
	w := newWebRig(t)
	if _, err := w.core.DroppedWeb(tctx, WebPicture{Name: "page.html", Data: []byte("<html>")}, w.at); err == nil {
		t.Fatal("saved what is not a picture")
	}
	if w.refused() != api.ReasonWebNoPicture || w.scratchLeft(t) {
		t.Fatalf("refused %q", w.refused())
	}
}

func TestAnAddressThatGivesNoPictureIsRefusedAndRecorded(t *testing.T) {
	t.Parallel()
	w := newWebRig(t)
	address := w.serve(t, []byte("<html>not found</html>")) + "/a.png"
	if _, err := w.core.DroppedWeb(tctx, WebPicture{URL: address}, w.at); err == nil {
		t.Fatal("saved a page")
	}
	sent := w.core.Sent.Since(time.Now().Add(-time.Hour))
	if w.refused() != api.ReasonWebNoPicture || len(sent) != 1 || sent[0].Got != webGotNotPicture {
		t.Fatalf("refused %q, sent %+v", w.refused(), sent)
	}
}

func TestARedirectedFetchNamesTheHostThatAnswered(t *testing.T) {
	t.Parallel()
	w := newWebRig(t)
	target := w.serve(t, pngHead)
	hop := httptest.NewServer(http.HandlerFunc(func(out http.ResponseWriter, in *http.Request) {
		http.Redirect(out, in, target+"/a.png", http.StatusFound)
	}))
	t.Cleanup(hop.Close)
	id, err := w.core.DroppedWeb(tctx, WebPicture{URL: hop.URL + "/a.png"}, w.at)
	if err != nil {
		t.Fatal(err)
	}
	w.wait(id, "done")
	sent := w.core.Sent.Since(time.Now().Add(-time.Hour))
	if len(sent) != 1 || sent[0].Host != requestHost(hop.URL) || sent[0].Via != requestHost(target) {
		t.Fatalf("the sent list: %+v", sent)
	}
}
