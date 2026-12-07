package models

import (
	"context"
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	c "reflib/internal/contracts"
)

// The check of a model llama-server runs, at install (ADR 0059 §2): run
// through llama-server as the model will run, never through the worker,
// which does not read GGUF files. There are no known answers for these
// models, so it is a sanity check: a description model describes the
// known images, each with some text and no error; a text model embeds the
// known phrases, each a vector of its entry's size and of length one. A
// model that passes is ready, marked unreferenced.

// ServedRunners make the runners a model llama-server runs is checked
// through, on the server the check is given: a description model's
// captioner, sent the images img makes, and a text model's embedder.
type ServedRunners struct {
	Captioner func(e ServerEntry, srv c.ModelServer, img Imager) c.Captioner
	Embedder  func(e ServerEntry, srv c.ModelServer) c.Embedder
}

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
		m.waitToCheck(ctx, id, DetailWaitingWorker)
		return nil
	case m.ServerFor == nil || m.Served.Captioner == nil || m.Served.Embedder == nil:
		m.waitToCheck(ctx, id, DetailWaitingServer)
		return nil
	}
	dir := ModelDir(m.rootPath(ctx), id)
	srv, wait := m.ServerFor(e, dir)
	if wait != "" {
		m.waitToCheck(ctx, id, wait)
		return nil
	}
	defer stopChecked(ctx, srv)
	detail, err := checkServed(ctx, m.Served, srv, e, dir, m.Imager)
	if err != nil && !errors.Is(err, context.Canceled) {
		m.setState(ctx, id, c.ModelFailed, DetailLoadServer)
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
// dir, on srv through run's runners: "" never, DetailUnreferenced when
// it passed, else a code for what was wrong.
func checkServed(ctx context.Context, run ServedRunners, srv c.ModelServer, e CatalogueEntry, dir string, img Imager) (string, error) {
	entry := e.ServerRunner(dir)
	if e.Producer() == c.ProducerCaptioner {
		return checkCaptioner(ctx, run.Captioner(entry, srv, img), filepath.Join(dir, "check"), e.Check.Ref)
	}
	return checkTextEmbedder(ctx, run.Embedder(entry, srv), e.Dim)
}

// checkCaptioner has the known images described: each must have text.
func checkCaptioner(ctx context.Context, k c.Captioner, checkDir, ref string) (string, error) {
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
			return DetailError + images[i].name, nil
		case strings.TrimSpace(r.Caption.Text) == "":
			return DetailCaption + images[i].name, nil
		}
	}
	return DetailUnreferenced, nil
}

// checkTextEmbedder has the known phrases embedded: each a vector of dim
// numbers and of length one.
func checkTextEmbedder(ctx context.Context, emb c.Embedder, dim int) (string, error) {
	known, err := ReadKnown()
	if err != nil {
		return "", err
	}
	vecs, detail, err := embedPhrases(ctx, emb, known.Phrases)
	if detail != "" || err != nil {
		return detail, err
	}
	for i, v := range vecs {
		if !unitVector(v, dim) {
			return DetailVector + DetailPhrase + strconv.Itoa(i), nil
		}
	}
	return DetailUnreferenced, nil
}
