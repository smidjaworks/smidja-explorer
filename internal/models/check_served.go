package models

import (
	"context"
	"errors"
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// The check of a model llama-server runs, at install (ADR 0059 §2): run
// through llama-server as the model will run, never through the worker,
// which does not read GGUF files. There are no known answers for these
// models, so it is a sanity check: a description model describes the
// known images, each with some text and no error; a text model embeds the
// known phrases, each a vector of its entry's size and of length one. A
// model that passes is ready, marked unreferenced.

// detailServer is a failed check's detail when the server would not
// start or answer for it.
const detailServer = "load:server"

// serverStopWait is how long the check waits for its server to end.
const serverStopWait = 30 * time.Second

// checkOnServer runs the check of a model llama-server runs on the server
// the app gives for it, stopped after; it waits, in the state checking,
// for the worker (a description model's images are its thumbnails) and
// for the server.
func (m *Manager) checkOnServer(ctx context.Context, id string, e CatalogueEntry) error {
	needsImages := e.Producer() == c.ProducerCaptioner
	switch {
	case needsImages && (m.runtime() == nil || m.Imager == nil):
		m.setState(ctx, id, c.ModelChecking, DetailWaitingWorker)
		return nil
	case m.ServerFor == nil:
		m.setState(ctx, id, c.ModelChecking, DetailWaitingServer)
		return nil
	}
	dir := modelDir(m.rootPath(ctx), id)
	srv, wait := m.ServerFor(e, dir)
	if wait != "" {
		m.setState(ctx, id, c.ModelChecking, wait)
		return nil
	}
	defer stopChecked(ctx, srv)
	detail, err := checkServed(ctx, srv, e, dir, m.Imager)
	if err != nil && !errors.Is(err, context.Canceled) {
		m.setState(ctx, id, c.ModelFailed, detailServer)
		return err
	}
	return m.checked(ctx, id, detail, err)
}

// stopChecked stops the server a check ran on: the app's frees the card.
func stopChecked(ctx context.Context, srv c.ModelServer) {
	stop, cancel := context.WithTimeout(context.WithoutCancel(ctx), serverStopWait)
	defer cancel()
	_ = srv.Stop(stop)
}

// checkServed runs the sanity check of the entry's model, its files in
// dir, on srv: "" never, DetailUnreferenced when it passed, else a code
// for what was wrong.
func checkServed(ctx context.Context, srv c.ModelServer, e CatalogueEntry, dir string, img Imager) (string, error) {
	entry := e.ServerRunner(dir)
	if e.Producer() == c.ProducerCaptioner {
		return checkCaptioner(ctx, NewServerCaptioner(entry, srv, img), filepath.Join(dir, "check"), e.Check.Ref)
	}
	return checkTextEmbedder(ctx, NewServerEmbedder(entry, srv, nil), e.Dim)
}

// checkCaptioner has the known images described: each must have text.
func checkCaptioner(ctx context.Context, k *ServerCaptioner, checkDir, ref string) (string, error) {
	images, err := writeCheckImages(checkDir, ref)
	if err != nil {
		return "", err
	}
	res, err := k.Describe(ctx, imageInputs(images))
	if err != nil {
		return "", err
	}
	for i, r := range res {
		switch {
		case failed(r.Err):
			return "error:" + images[i].name, nil
		case strings.TrimSpace(r.Caption.Text) == "":
			return "caption:" + images[i].name, nil
		}
	}
	return DetailUnreferenced, nil
}

// checkTextEmbedder has the known phrases embedded: each a vector of dim
// numbers and of length one.
func checkTextEmbedder(ctx context.Context, emb *ServerEmbedder, dim int) (string, error) {
	known, err := readKnown()
	if err != nil {
		return "", err
	}
	texts := make([]string, len(known.Phrases))
	for i, p := range known.Phrases {
		texts[i] = p.Text
	}
	vecs, err := EmbedTexts(ctx, emb, texts)
	var failedText *TextFailed
	switch {
	case errors.As(err, &failedText):
		return "error:phrase:" + strconv.Itoa(failedText.At), nil
	case err != nil:
		return "", err
	}
	for i, v := range vecs {
		if len(v) != dim || math.Abs(math.Sqrt(float64(vectors.Dot32(v, v)))-1) > 0.01 {
			return "vector:phrase:" + strconv.Itoa(i), nil
		}
	}
	return DetailUnreferenced, nil
}
