package app

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/outside"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/library/memlib"
	"reflib/internal/models/modeltest"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The search with an outside image as the assembly puts it together (ADR
// 0069 step 20): the embedder is the classifier's, the small pictures the
// thumbnails' maker's, and the route serves them; without the classifier
// nothing can be searched with.
func TestTheOutsideImagesUseTheClassifiersEmbedderAndTheThumbnails(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	x := filepath.Join(root, "x.png")
	must(t, os.WriteFile(x, []byte("x"), 0o644))
	plat := platformtest.NewFake()
	lib := memlib.New()
	core := NewCore(lib, plat, plat, aRun())
	vecs := vectors.NewMemory()
	core.Held, core.Vectors = vectors.NewLoader(vecs), vecs
	emb := modeltest.NewFakeEmbedder(c.ModelInfo{ID: "m", Producer: c.ProducerEmbedder, Inputs: []c.ViewKind{c.ViewImage}, Dim: 8})
	cl := NewClassifier(lib, vecs, core.Held)
	cl.Model = func() (ClassifierModel, bool) { return ClassifierModel{Embedder: emb}, true }
	core.Classifier = cl
	maker := &fakeMaker{}
	core.Thumbs = thumbwork.NewThumbs(thumbs.NewMemory(), maker, lib, plat)
	var drops []api.OutsideDrop
	core.UseOutside(func(_ string, data any) {
		if d, ok := data.(api.OutsideDrop); ok {
			drops = append(drops, d)
		}
	})
	svc := outside.NewOutsideService(core.Outside)

	core.Outside.Dropped(tctx, []string{x})
	if len(drops) != 1 || drops[0].Reason != "" {
		t.Fatalf("the drop: %+v", drops)
	}
	read, err := svc.ReadOutside(drops[0].Image.ID)
	must(t, err)
	if !read.Read || read.Pictures != 1 || maker.Calls.Load() != 1 {
		t.Errorf("read by the thumbnails' maker: %+v, %d calls", read, maker.Calls.Load())
	}
	h := core.Routes(http.NotFoundHandler())
	if rec := fetch(h, fmt.Sprintf("%s%d/0", api.RouteOutside, read.ID)); rec.Code != http.StatusOK || !strings.HasPrefix(rec.Body.String(), "webp of ") {
		t.Errorf("the route's picture: %d %q", rec.Code, rec.Body.String())
	}

	core.Classifier = nil
	if got := svc.OutsideReady(); got != api.ReasonNoEmbedder {
		t.Errorf("ready without the classifier: %q", got)
	}
}
