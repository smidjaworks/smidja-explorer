package app

import (
	"context"
	"errors"
	"log"

	"reflib/internal/api"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The reading of an outside image (board 72): the worker reads it as it
// reads a file of the library, on demand, even while background work is
// paused (the owner asked for it by hand, as Find images for a tag). A
// pasted image is written to the data folder for it and removed after.

// outsidePicture is the small picture of the tab's header.
var outsidePicture = c.ThumbnailParams{Size: 256, Quality: 80, Format: "webp"}

// outsidePictures is how many small pictures are kept: as many as the
// heading of several shows (board 25).
const outsidePictures = 6

// ensureRead reads the entry once; a reading that failed is not tried again.
func (o *Outside) ensureRead(ctx context.Context, e *outsideEntry) error {
	e.read.Lock()
	defer e.read.Unlock()
	if e.vecs != nil || e.failed != nil {
		return e.failed
	}
	err := o.read(ctx, e)
	if err != nil && !errors.Is(err, context.Canceled) {
		e.failed = err
	}
	return err
}

// read has the worker read the entry's images: their pictures and vectors.
func (o *Outside) read(ctx context.Context, e *outsideEntry) error {
	emb, ok := o.embedder()
	if !ok {
		return errEmbedderNotInUse()
	}
	model := emb.Info().ID
	paths, done, err := o.readable(e)
	if err != nil {
		return err
	}
	defer done()
	stored, unread, err := o.libraryVectors(ctx, model, e.files)
	if err != nil {
		return err
	}
	pics, w, h, err := o.pictures(ctx, paths)
	if err != nil {
		return err
	}
	vecs, err := embedPaths(ctx, emb, append(append([]string{}, paths...), unread...))
	if err != nil {
		return err
	}
	e.model, e.vecs, e.pics = model, append(stored, vecs...), pics
	e.img.Width, e.img.Height, e.img.Pictures, e.img.Read = w, h, len(pics), true
	log.Printf("find similar: read images from outside the library to search with: %d, the first %d × %d", len(paths), w, h)
	return nil
}

// readable is the paths the worker reads of the images not in the library:
// a pasted image written to the data folder, which done removes, or the
// files where they are, handed over through the file log.
func (o *Outside) readable(e *outsideEntry) (paths []string, done func(), err error) {
	if e.png == nil {
		for _, p := range e.paths {
			o.core.Files.HandOver(browse(), p)
		}
		return e.paths, func() {}, nil
	}
	temp, err := o.core.newPasted(e.png)
	if err != nil {
		log.Printf("find similar: write the pasted image for the worker: %v", err)
		return nil, nil, errCannotRead()
	}
	return []string{temp}, func() { dropPasted(temp) }, nil
}

// libraryVectors are the stored vectors of the files the library has, every
// view of each; unread are the paths of those the model has not read yet,
// which the worker reads now, keeping nothing.
func (o *Outside) libraryVectors(ctx context.Context, model string, files []c.FileID) (stored [][]float32, unread []string, err error) {
	if len(files) == 0 {
		return nil, nil, nil
	}
	got, err := o.core.Vectors.GetVectors(ctx, model, files)
	if err != nil {
		return nil, nil, storeError(err, errNotEmbedded())
	}
	for _, f := range files {
		views := got[f]
		if len(views) == 0 {
			path, err := o.core.Lib.Path(ctx, f)
			if err != nil {
				return nil, nil, storeError(err, errFileUnknown())
			}
			unread = append(unread, path)
			continue
		}
		for _, v := range views {
			stored = append(stored, v.Vec)
		}
	}
	return stored, unread, nil
}

// pictures are the small pictures of the first images, and the first's
// size. Without the thumbnails there are none.
func (o *Outside) pictures(ctx context.Context, paths []string) (pics [][]byte, w, h int, err error) {
	if o.core.Thumbs == nil || o.core.Thumbs.Maker == nil {
		return nil, 0, 0, nil
	}
	for i, p := range paths {
		if i == outsidePictures {
			break
		}
		params := outsidePicture
		params.Path = p
		res, err := o.core.Thumbs.Maker.Thumbnail(ctx, params)
		if err != nil {
			return nil, 0, 0, readError(err)
		}
		if i == 0 {
			w, h = res.Width, res.Height
		}
		pics = append(pics, res.Data)
	}
	return pics, w, h, nil
}

// embedPaths are the images' vectors, in order, read in one call.
func embedPaths(ctx context.Context, e c.Embedder, paths []string) ([][]float32, error) {
	if len(paths) == 0 {
		return nil, nil
	}
	in := mapSlice(paths, func(p string) c.Input {
		return c.Input{View: c.View{Ref: c.ViewRef{Kind: c.ViewImage}, ImagePath: p}}
	})
	res, err := e.Embed(ctx, in)
	switch {
	case err != nil:
		return nil, readError(err)
	case len(res) != len(paths):
		return nil, readError(errors.New("embed: no answer for every image"))
	}
	out := make([][]float32, len(res))
	for i, r := range res {
		if r.Err != nil {
			return nil, readError(r.Err)
		}
		out[i] = r.Vector
	}
	return out, nil
}

// readError is what the UI is told of a reading that failed: the image's
// own failure is "could not be read"; anything else, the worker gone or
// the card, is logged by its code alone, which names no image.
func readError(err error) error {
	var werr *c.WorkerError
	switch {
	case errors.Is(err, context.Canceled):
		return err
	case !errors.As(err, &werr):
		log.Printf("find similar: reading an image from outside the library: %v", err)
	case werr.Code == c.ErrDecodeFailed, werr.Code == c.ErrUnsupported, werr.Code == c.ErrNotFound:
		return errCannotRead()
	default:
		log.Printf("find similar: reading an image from outside the library: the worker answered %s", werr.Code)
	}
	return fail(api.APIUnavailable, "", "The image could not be read now; see the log", nil)
}

// find is the files most like the entry, in the query's scope.
func (o *Outside) find(ctx context.Context, q api.OutsideQuery) (api.SimilarResult, error) {
	e, err := o.entry(q.ID)
	if err != nil {
		return api.SimilarResult{}, err
	}
	if err := o.ensureRead(ctx, e); err != nil {
		return api.SimilarResult{}, err
	}
	query, ok := vectors.Mean(e.vecs)
	if !ok {
		return api.SimilarResult{}, errCannotRead()
	}
	keep, inScope, err := o.core.similarScope(ctx, api.SimilarQuery{Scope: q.Scope, Dir: q.Dir}, e.files)
	if err != nil {
		return api.SimilarResult{}, storeError(err, errFolderUnknown())
	}
	held, err := o.core.Held.Get(ctx, e.model)
	if err != nil {
		return api.SimilarResult{}, storeError(err, errNotBuilt())
	}
	limit := q.Limit
	if limit <= 0 {
		limit = similarLimit
	}
	hits, err := held.Similar(ctx, query, min(limit, similarMax), keep)
	if err != nil {
		return api.SimilarResult{}, err
	}
	out, err := NewLookalikeService(o.core).similarRows(hits)
	out.InScope, out.Read = inScope, readIn(held, keep)
	return out, err
}
