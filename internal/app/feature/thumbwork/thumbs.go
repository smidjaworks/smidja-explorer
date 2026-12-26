package thumbwork

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"

	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/app/job"
	"reflib/internal/conv"
	"reflib/internal/formats"
	"reflib/internal/phash"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// A preview is the picture the viewer shows of an image the webview cannot
// draw: large enough for a screen, and good enough to study. The last ones
// shown are kept in thumbs.db up to PreviewCacheBytes, the least recently
// used going first (ADR 0026, amended 2026-11-25).
const (
	PreviewSize       = 2560
	PreviewQuality    = 90
	PreviewCacheBytes = 512 << 20
)

// An animation is the start of an animated GIF or WebP for the tile that
// plays (ADR 0068): an animated WebP of the normal thumbnail size, at most
// AnimationFrames frames, those that start before AnimationMs has played.
// The last ones played are kept in thumbs.db up to AnimationCacheBytes, the
// least recently used going first.
const (
	AnimationFrames     = 48
	AnimationMs         = 3000
	AnimationCacheBytes = 256 << 20
)

// animatedFormats are the formats whose frames the app plays, as the worker
// names them; a file of one has its name as its extension, which the sweep
// of the files read before lists by (animsweep.go).
var animatedFormats = []string{"gif", "webp"}

// previewPlaces is how many previews and animations are made at once. The worker holds
// worker.MaxInFlight requests; the thumbnails take the others, so a viewer
// never waits behind a scrolling grid or the backlog.
const previewPlaces = 1

// thumbDeadline is how long the worker gets for one image.
const thumbDeadline = 30 * time.Second

// ThumbMaker is the one worker method the thumbnails need. The worker host
// is the real one; tests pass a fake.
type ThumbMaker interface {
	Thumbnail(ctx context.Context, p c.ThumbnailParams) (c.ThumbnailResult, error)
}

// ProbeStore keeps what the worker learns by reading a file: the probe on
// the file's row, the embedded metadata as evidence. The library is one.
type ProbeStore interface {
	SetProbe(ctx context.Context, id c.FileID, p c.ProbeInfo) error
	SetVideoProbe(ctx context.Context, id c.FileID, p c.VideoProbe) error
	PutEvidence(ctx context.Context, e []c.Evidence) error
}

// ErrNoThumb says the worker cannot draw this file. It is remembered, so a
// broken file is decoded once and not at every scroll. The worker's error
// is wrapped with it, for its code.
var ErrNoThumb = errors.New("no thumbnail can be made of this file")

// errThumbsClosed says the app is stopping and makes no more thumbnails.
var errThumbsClosed = errors.New("the thumbnails are closed")

// Thumbs makes a thumbnail the first time it is asked for and keeps it in
// the store. The newest request goes to the worker first: after a fast
// scroll the pictures now on screen are not kept waiting by the ones that
// scrolled past. The backlog of the library folders comes through Fill.
//
// The first normal thumbnail of a file that was never read is made with the
// probe (ADR 0026): the worker reads the file once for both.
type Thumbs struct {
	Store  c.ThumbStore
	Maker  ThumbMaker
	Probes ProbeStore // nil reads no probes
	// Files is the owner's files: each path handed to the worker is noted
	// there, and a folder that went away is read through it (ADR 0050).
	Files c.Files
	// PreviewCap is how many bytes of previews are kept: PreviewCacheBytes
	// unless a test sets less.
	PreviewCap int64
	// AnimationCap is the same for the animations: AnimationCacheBytes.
	AnimationCap int64
	// StandIns makes what the worker reads of a file it does not decode
	// (ADR 0056); nil hands the worker every file itself.
	StandIns *StandIns
	// Stored is told of each thumbnail put in the store, for thumbs.ready.
	// nil tells no one. Set it before the first thumbnail is made.
	Stored func(id c.FileID)
	// Probed is told of each file whose probe and metadata were stored,
	// after Stored: the match of a new file against the missing files runs
	// there (ADR 0043). nil tells no one.
	Probed func(ctx context.Context, id c.FileID)
	// Shown is told of each normal thumbnail made because the screen asked,
	// and not the backlog as well: its version and when it was asked for. It
	// runs after those who wait have their answer. nil tells no one. Set it
	// before the first thumbnail is made.
	Shown func(ctx context.Context, id c.FileID, version string, asked time.Time)
	// Coloured is handed each normal thumbnail stored, to make the file's
	// palette from (ADR 0057), before Stored. nil makes none. Set it
	// before the first thumbnail is made.
	Coloured func(ctx context.Context, id c.FileID, webp []byte)
	// Greyed is handed the 32 by 32 greys of each probe kept, to make the
	// file's layout from (ADR 0077), before Stored. nil makes none. Set it
	// before the first thumbnail is made.
	Greyed func(ctx context.Context, id c.FileID, grey []byte)

	turns    *turns    // how many thumbnails are with the worker at once
	previews *turns    // the lane of the previews and the animations
	reading  *turns    // the videos read at once, each before its turn with the worker
	runs     job.Group // the calls that make thumbnails; Close ends them

	mu     sync.Mutex
	set    ThumbSettings
	making map[thumbKey]*thumbCall
	// refused are the files the worker refused in this run, with its
	// answer, so a later call (the backlog's, after the grid's) records
	// the same code; ForgetRefused has them read again.
	refused map[thumbKey]error
	// probed is, by file, the version of the normal thumbnail made with a
	// probe that was kept in this run.
	probed map[c.FileID]string
}

type thumbKey struct {
	id      c.FileID
	size    c.ThumbSize
	version string
}

// thumbCall is one image being made; everyone who asks for it meanwhile
// waits for the same answer.
type thumbCall struct {
	done chan struct{}
	data []byte
	err  error
	// queued says the backlog waits for it too. Guarded by Thumbs.mu, and
	// final once the call is no longer in making.
	queued bool
}

func NewThumbs(store c.ThumbStore, maker ThumbMaker, probes ProbeStore, files c.Files) *Thumbs {
	return &Thumbs{
		Store:        store,
		Files:        files,
		Maker:        maker,
		Probes:       probes,
		PreviewCap:   PreviewCacheBytes,
		AnimationCap: AnimationCacheBytes,
		set:          DefaultThumbSettings,
		turns:        newTurns(worker.MaxInFlight - previewPlaces),
		previews:     newTurns(previewPlaces),
		reading:      newTurns(videoPlaces),
		making:       map[thumbKey]*thumbCall{},
		refused:      map[thumbKey]error{},
		probed:       map[c.FileID]string{},
	}
}

// Settings are the size and quality the thumbnails are made at now.
func (t *Thumbs) Settings() ThumbSettings {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.set
}

// SetSettings changes the size and quality. Every version changes with
// them, so a stored thumbnail of the old ones is a miss from now on.
func (t *Thumbs) SetSettings(s ThumbSettings) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.set = s
}

// Version is what goes into a thumbnail's address. It is empty for a file
// the worker cannot draw, and for one whose picture an extension has yet
// to make (keptpreviews.go). A video has one while ffmpeg is there, and
// after it was read once: its thumbnail stays when ffmpeg goes.
func (t *Thumbs) Version(f c.File) string {
	if t == nil {
		return ""
	}
	if isVideo(f) {
		if !f.Probed && !t.readsVideos() {
			return ""
		}
		return t.version(f)
	}
	if f.Kind != c.KindImage || !formats.App().Draws(f.Name) {
		return ""
	}
	if owner := formats.App().Owner(f.Name); owner != "" {
		if _, ok := t.keptVersion(owner, f); !ok {
			return ""
		}
	}
	return t.version(f)
}

// version is the current version of a file's thumbnail.
func (t *Thumbs) version(f c.File) string { return t.versionOf(f, t.Settings()) }

// versionOf is version at the settings s.
func (t *Thumbs) versionOf(f c.File, s ThumbSettings) string {
	return c.ThumbVersion(f, s.Size, s.Quality) + t.sourceVersion(f)
}

// sourceVersion is what the maker of f's stand-in adds to the version of
// its pictures: the adapter, or the extension.
func (t *Thumbs) sourceVersion(f c.File) string {
	if owner := formats.App().Owner(f.Name); owner != "" {
		v, _ := t.keptVersion(owner, f)
		return v
	}
	return adapterVersion(f.Name)
}

// adapterVersion is what a stand-in adapter adds to the version of a
// file's pictures: its name and version, so a better adapter makes them
// again (ADR 0056); empty for a file the worker reads itself.
func adapterVersion(name string) string {
	if formats.App().Framed(name) {
		return videoVersion
	}
	a, ok := formats.App().Adapter(name)
	if !ok {
		return ""
	}
	return "-" + a.Name() + strconv.Itoa(a.Version())
}

// source is what the worker reads of the file id at path: its stand-in,
// or the file itself, which is noted as handed over. done says the worker
// has read it.
func (t *Thumbs) source(ctx context.Context, id c.FileID, path string) (src StandIn, done func(), err error) {
	if t.StandIns.Reads(path) {
		return t.StandIns.Take(ctx, id, path)
	}
	t.Files.HandOver(ctx, path)
	return StandIn{Path: path}, func() {}, nil
}

// pixels is the longest side of a size: the setting, or twice it for the
// large one.
func (t *Thumbs) pixels(size c.ThumbSize) int {
	if size == c.ThumbLarge {
		return 2 * t.Settings().Size
	}
	return t.Settings().Size
}

// Get returns the stored thumbnail of a file, making it first when it is
// not there. path is where the file is on disk. It fails with ErrNoThumb
// for a file the worker cannot draw.
func (t *Thumbs) Get(ctx context.Context, f c.File, path string, size c.ThumbSize) ([]byte, error) {
	key := thumbKey{f.ID, size, t.version(f)}
	if data, ok, err := t.Store.Get(ctx, key.id, key.size, key.version); err != nil || ok {
		return data, err
	}
	return t.await(ctx, key, path, t.probes(f, size), true)
}

// Close stops the calls that make thumbnails and waits for them, so none
// writes to the store after it. Call it before the store closes.
func (t *Thumbs) Close() {
	if t != nil {
		t.runs.Stop()
	}
}

// await makes key, or joins the call that makes it, and waits for it. A call
// started here runs on after ctx ends when detach is set: the image is
// wanted again at the next scroll. Without detach (the backlog's) it ends
// with ctx, so the app's end halting the backlog ends the thumbnail it
// waits on. Close ends it either way.
func (t *Thumbs) await(ctx context.Context, key thumbKey, path string, probe, detach bool) ([]byte, error) {
	asked := time.Now()
	call, mine := t.join(key, !detach)
	if mine {
		run := func(life context.Context) {
			life = base.SameActor(life, ctx)
			t.run(life, key, call, path, probe)
			t.shown(life, key, call, asked)
		}
		start := t.runs.Do // on the caller's goroutine, which waits for it anyway
		if detach {
			start = t.runs.Go
		} else {
			run = func(life context.Context) {
				both, stop := job.EndsWith(life, ctx)
				defer stop()
				t.run(base.SameActor(both, ctx), key, call, path, probe)
			}
		}
		if !start(run) {
			t.finish(ctx, key, call, path, nil, errThumbsClosed)
		}
	}
	select {
	case <-call.done:
		return call.data, call.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// join returns the call that makes key, starting one when none is running;
// mine says the caller has to run it. For a refused file it is a call
// already done with the worker's answer. queued says the backlog asks.
func (t *Thumbs) join(key thumbKey, queued bool) (call *thumbCall, mine bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err, ok := t.refused[key]; ok {
		done := make(chan struct{})
		close(done)
		return &thumbCall{done: done, err: err}, false
	}
	if call, ok := t.making[key]; ok {
		call.queued = call.queued || queued
		return call, false
	}
	call = &thumbCall{done: make(chan struct{}), queued: queued}
	t.making[key] = call
	return call, true
}

// Fill makes what the backlog wants of a file: its normal thumbnail, its
// probe when it was never read, and its large thumbnail again when it has
// one of another version, as after the settings changed (ADR 0026). It
// returns at once when all are there, and fails with ErrNoThumb for a file
// the worker cannot draw.
func (t *Thumbs) Fill(ctx context.Context, f c.File, path string) error {
	key := thumbKey{f.ID, c.ThumbNormal, t.version(f)}
	if err := t.fill(ctx, key, path, t.probes(f, c.ThumbNormal)); err != nil {
		return err
	}
	stored, ok, err := t.Store.StoredVersion(ctx, f.ID, c.ThumbLarge)
	if err != nil || !ok || stored == key.version {
		return err
	}
	return t.fill(ctx, thumbKey{f.ID, c.ThumbLarge, key.version}, path, false)
}

// fill makes one thumbnail unless it is stored, and waits for it.
func (t *Thumbs) fill(ctx context.Context, key thumbKey, path string, probe bool) error {
	if !probe {
		if _, ok, err := t.Store.Get(ctx, key.id, key.size, key.version); err != nil || ok {
			return err
		}
	}
	_, err := t.await(ctx, key, path, probe, false)
	return err
}

// probes says whether making this thumbnail reads the file's probe too.
func (t *Thumbs) probes(f c.File, size c.ThumbSize) bool {
	return t.Probes != nil && size == c.ThumbNormal && !f.Probed
}

// run makes one thumbnail and stores it. It does not stop when the request
// that started it goes away: the image is wanted again at the next scroll.
// life is the thumbnails' own context, which Close ends.
func (t *Thumbs) run(life context.Context, key thumbKey, call *thumbCall, path string, probe bool) {
	lane := t.turns
	if formats.App().Framed(path) {
		lane = t.reading // its turn with the worker comes once it is read
	}
	if err := lane.take(life); err != nil {
		t.finish(life, key, call, path, nil, err)
		return
	}
	data, err := t.make(life, key, path, probe)
	lane.give()
	t.finish(life, key, call, path, data, err)
}

// finish answers everyone who waits for a call. A file is remembered as
// refused only while its folder is there: one on a drive that went away is
// asked again when it is back.
func (t *Thumbs) finish(ctx context.Context, key thumbKey, call *thumbCall, path string, data []byte, err error) {
	call.data, call.err = data, err
	// Not under the lock: a folder on a drive that does not answer would
	// hold up every thumbnail.
	refuse := errors.Is(err, ErrNoThumb) && !t.folderGone(ctx, path)
	t.mu.Lock()
	delete(t.making, key)
	if refuse {
		t.refused[key] = err
	}
	t.mu.Unlock()
	close(call.done)
}

// ForgetRefused has the worker read the files again that it refused in this
// run: the owner asked to try them again, and what was wrong may be gone.
func (t *Thumbs) ForgetRefused(files []c.FileID) {
	if t == nil {
		return
	}
	named := conv.Set(files)
	t.forget(func(key thumbKey) bool { return named[key.id] })
}

// ForgetEveryRefusal is ForgetRefused for every file.
func (t *Thumbs) ForgetEveryRefusal() {
	if t == nil {
		return
	}
	t.forget(func(thumbKey) bool { return true })
}

// forget drops the refusals of the keys which names.
func (t *Thumbs) forget(which func(key thumbKey) bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	maps.DeleteFunc(t.refused, func(key thumbKey, _ error) bool { return which(key) })
}

// shown tells Shown of a call the screen started, once it has ended well.
// One the backlog joined is the backlog's to tell of.
func (t *Thumbs) shown(ctx context.Context, key thumbKey, call *thumbCall, asked time.Time) {
	if t.Shown == nil || key.size != c.ThumbNormal || call.err != nil {
		return
	}
	t.mu.Lock()
	queued := call.queued
	t.mu.Unlock()
	if !queued {
		t.Shown(ctx, key.id, key.version, asked)
	}
}

// make asks the worker for one thumbnail, with the probe when probe is
// set, and stores what it answers.
func (t *Thumbs) make(life context.Context, key thumbKey, path string, probe bool) ([]byte, error) {
	ctx, cancel := context.WithTimeout(life, thumbDeadline)
	defer cancel()
	if data, ok, err := t.stored(ctx, key, probe); err != nil || ok {
		return data, err
	}
	src, done, err := t.source(ctx, key.id, path)
	if err != nil {
		return nil, thumbError(err)
	}
	defer done()
	p := c.ThumbnailParams{Path: src.Path, Size: t.pixels(key.size), Quality: t.Settings().Quality, Probe: probe && src.Video == nil}
	if src.Video != nil {
		if err := t.turns.take(ctx); err != nil {
			return nil, err
		}
		defer t.turns.give()
	}
	res, err := t.Maker.Thumbnail(ctx, p)
	if err != nil {
		return nil, thumbError(err)
	}
	if err := t.Store.Put(ctx, key.id, key.size, key.version, res.Data); err != nil {
		return nil, err
	}
	return res.Data, t.made(ctx, key, res, src, path, probe)
}

// made keeps the probe of a thumbnail just stored, when one was read, and
// tells those who follow the thumbnails; the error is the probe's.
func (t *Thumbs) made(ctx context.Context, key thumbKey, res c.ThumbnailResult, src StandIn, path string, probe bool) error {
	// The probe is kept before thumbs.ready is sent, so the viewer's panel,
	// which reads the metadata again on it, finds it (board 31).
	var kept error
	if probe {
		if kept = t.keepProbe(ctx, key.id, res, src, path); kept != nil {
			logger.Warn("probe of file not kept", "file", key.id, "err", kept)
		} else {
			t.markProbed(key)
			if t.Greyed != nil && len(res.Grey) > 0 {
				t.Greyed(ctx, key.id, res.Grey)
			}
		}
	}
	if t.Coloured != nil && key.size == c.ThumbNormal && src.Video == nil {
		t.Coloured(ctx, key.id, res.Data)
	}
	if t.Stored != nil {
		t.Stored(key.id)
	}
	// A video's MD5 is the hasher's, which tells the same ones of it.
	if probe && kept == nil && t.Probed != nil && src.Video == nil {
		t.Probed(ctx, key.id)
	}
	return kept
}

// stored returns the thumbnail when the store has it and nothing else is
// wanted of the worker. A request that looked in the store just before an
// earlier call wrote to it, and asks after that call ended, starts a call of
// its own: it finds the thumbnail here. Its probe was read with that
// thumbnail when the earlier call kept one; otherwise the worker reads it,
// as the store has the picture, not what the file holds.
func (t *Thumbs) stored(ctx context.Context, key thumbKey, probe bool) ([]byte, bool, error) {
	data, ok, err := t.Store.Get(ctx, key.id, key.size, key.version)
	if err != nil || !ok {
		return nil, false, err
	}
	return data, !probe || t.wasProbed(key), nil
}

// markProbed notes that the probe read with key's thumbnail was kept.
func (t *Thumbs) markProbed(key thumbKey) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.probed[key.id] = key.version
}

// wasProbed says the probe read with key's thumbnail was kept in this run.
func (t *Thumbs) wasProbed(key thumbKey) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.probed[key.id] == key.version
}

// keepProbe stores what a probe read: the size, hashes and format on the
// file's row, and the embedded metadata, when there is any, as evidence, so
// phase 2 does not read the file again (ADR 0043). The metadata goes
// first: the row's probe marks the file read, so a write that fails or a
// kill between the two leaves the file to be read again, never marked read
// without its metadata. Putting the evidence again replaces it.
//
// What the worker read of a stand-in (src) is corrected from the original
// at path (ADR 0056): its MD5, read here, and the adapter's size and name.
// The stand-in's own metadata is the adapter's, not the file's: what the
// adapter read of the original (a raw's EXIF) is kept in its place. Of a
// video only what ffprobe said is kept: the frame's hash would put it among
// the look-alikes, and its MD5 is the hasher's (ADR 0082).
func (t *Thumbs) keepProbe(ctx context.Context, id c.FileID, res c.ThumbnailResult, src StandIn, path string) error {
	if src.Video != nil {
		return t.Probes.SetVideoProbe(ctx, id, *src.Video)
	}
	info := probeInfo(res)
	if src.Format != "" {
		res.Metadata = src.Metadata
		var err error
		if info, err = t.original(ctx, info, src, path); err != nil {
			return err
		}
	}
	if err := t.keepMetadata(ctx, id, res.Metadata); err != nil {
		return err
	}
	return t.Probes.SetProbe(ctx, id, info)
}

// original is the probe of a stand-in made the original's: its MD5, read
// in one pass over the file, its size and format as the adapter says, and
// what the stand-in was. The grey image's hash stays the stand-in's.
func (t *Thumbs) original(ctx context.Context, info c.ProbeInfo, src StandIn, path string) (c.ProbeInfo, error) {
	sum, err := HashFile(ctx, t.Files, path, src.Size, func() bool { return false },
		func(ctx context.Context) bool { return ctx.Err() == nil })
	if err != nil {
		return info, err
	}
	if src.PreviewWidth == 0 { // an extension's: the stand-in's size is what the worker read
		src.PreviewWidth, src.PreviewHeight = info.Width, info.Height
	}
	info.MD5, info.Width, info.Height, info.Format = sum, src.Width, src.Height, src.Format
	info.StandIn = c.StandIn{Source: string(src.Source), Width: src.PreviewWidth, Height: src.PreviewHeight}
	return info, nil
}

// keepMetadata stores a probe's embedded metadata as evidence; none
// stores nothing.
func (t *Thumbs) keepMetadata(ctx context.Context, id c.FileID, meta map[string]string) error {
	if len(meta) == 0 {
		return nil
	}
	payload, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	return t.Probes.PutEvidence(ctx, []c.Evidence{{
		File:     id,
		View:     c.ViewRef{Kind: c.ViewImage},
		Producer: c.ProducerMetadata,
		Kind:     c.EvidenceMetadata,
		Payload:  payload,
	}})
}

// probeInfo is what a thumbnail made with the probe says about the file.
func probeInfo(res c.ThumbnailResult) c.ProbeInfo {
	p := c.ProbeInfo{Width: res.Width, Height: res.Height, MD5: res.MD5, Format: res.SourceFormat}
	p.DurationMs = playedMs(res.SourceFormat, res.Frames, res.DurationMs)
	if len(res.Grey) == phash.Side*phash.Side {
		p.PHash = phash.Hash([phash.Side * phash.Side]byte(res.Grey))
	}
	return p
}

// playedMs is the length kept of a file the worker read (ADR 0068): the
// worker's for a GIF or a WebP of two frames or more, 0 for anything else.
// A length above 0 is what says a file is animated.
func playedMs(format string, frames int, ms int64) int64 {
	if frames < 2 || !slices.Contains(animatedFormats, format) {
		return 0
	}
	return max(ms, 1)
}

// pictureCache is one of the store's two caches of a picture per file, as
// the thumbnails fill it: the viewer's previews or the tiles' animations.
type pictureCache struct {
	name string
	get  func(ctx context.Context, id c.FileID, version string) ([]byte, bool, error)
	put  func(ctx context.Context, id c.FileID, version string, data []byte) error
	trim func(ctx context.Context) error
}

func (t *Thumbs) previewCache() pictureCache {
	trim := func(ctx context.Context) error { return t.Store.TrimPreviews(ctx, t.PreviewCap) }
	return pictureCache{name: "preview", get: t.Store.GetPreview, put: t.Store.PutPreview, trim: trim}
}

func (t *Thumbs) animationCache() pictureCache {
	trim := func(ctx context.Context) error { return t.Store.TrimAnimations(ctx, t.AnimationCap) }
	return pictureCache{name: "animation", get: t.Store.GetAnimation, put: t.Store.PutAnimation, trim: trim}
}

// Preview returns a large JPEG of the image f at path for the viewer: from
// the cache, or made by the worker and kept. Making one takes a turn of the
// previews' own lane, newest request first, and stops when ctx does. It
// fails with ErrNoThumb for a file the worker cannot draw.
func (t *Thumbs) Preview(ctx context.Context, f c.File, path string) ([]byte, error) {
	version := c.ThumbVersion(f, PreviewSize, PreviewQuality) + t.sourceVersion(f)
	p := c.ThumbnailParams{Size: PreviewSize, Quality: PreviewQuality, Format: "jpeg"}
	return t.cached(ctx, t.previewCache(), f.ID, version, func() ([]byte, error) { return t.makeCached(ctx, f.ID, path, p) })
}

// animationVersion is what the caps add to the version of a file's
// animation: other caps make it again.
var animationVersion = fmt.Sprintf("-a%dx%d", AnimationFrames, AnimationMs)

// Plays says whether the tile of f plays: an animated image, or a video
// with a picture and a length (ADR 0082 §3).
func (t *Thumbs) Plays(f c.File) bool {
	return f.Animated() || (isVideo(f) && f.DurationMs > 0 && f.Width > 0)
}

// Animation returns what the tile of f at path plays, an animated WebP: the
// start of an animated image (ADR 0068), or the preview of a video. It comes
// from the cache, or is made by the worker, for a video by ffmpeg, and kept,
// in the previews' lane as Preview is. It fails with ErrNoThumb for a file
// that does not play, and for one whose animation is refused.
func (t *Thumbs) Animation(ctx context.Context, f c.File, path string) ([]byte, error) {
	if !t.Plays(f) {
		return nil, ErrNoThumb
	}
	s := t.Settings()
	if isVideo(f) {
		return t.cached(ctx, t.animationCache(), f.ID, t.version(f)+videoPreviewVersion,
			func() ([]byte, error) { return t.videoPreview(ctx, f, path, s.Size) })
	}
	p := c.ThumbnailParams{Size: s.Size, Quality: s.Quality, Frames: AnimationFrames, MaxMs: AnimationMs}
	return t.cached(ctx, t.animationCache(), f.ID, t.version(f)+animationVersion, func() ([]byte, error) { return t.makeCached(ctx, f.ID, path, p) })
}

// cached returns the picture of a file from a cache, or has produce make it
// and keeps it. Making one takes a turn of the previews' lane and stops when ctx
// does.
func (t *Thumbs) cached(ctx context.Context, k pictureCache, id c.FileID, version string, produce func() ([]byte, error)) ([]byte, error) {
	if data, ok, err := k.get(ctx, id, version); err != nil || ok {
		return data, err
	}
	if err := t.previews.take(ctx); err != nil {
		return nil, err // the viewer or the pointer moved on while it waited
	}
	defer t.previews.give()
	// A request that waited may find what the one before it made.
	if data, ok, err := k.get(ctx, id, version); err != nil || ok {
		return data, err
	}
	data, err := produce()
	if err != nil {
		return nil, err
	}
	keepCached(k, id, version, data)
	return data, nil
}

// makeCached asks the worker for the picture p says of file id at path,
// made from its stand-in when it has one.
func (t *Thumbs) makeCached(ctx context.Context, id c.FileID, path string, p c.ThumbnailParams) ([]byte, error) {
	res, err := t.Once(ctx, id, path, p)
	if err != nil {
		return nil, thumbError(err)
	}
	return res.Data, nil
}

// Once has the worker make the picture p says of the file at path, kept
// nowhere: from its stand-in when it has one, for a file id of the
// library; 0 is a file the library does not have. The error is the
// worker's.
func (t *Thumbs) Once(ctx context.Context, id c.FileID, path string, p c.ThumbnailParams) (c.ThumbnailResult, error) {
	ctx, cancel := context.WithTimeout(ctx, thumbDeadline)
	defer cancel()
	if id == 0 {
		t.Files.HandOver(ctx, path)
		p.Path = path
		return t.Maker.Thumbnail(ctx, p)
	}
	src, done, err := t.source(ctx, id, path)
	if err != nil {
		return c.ThumbnailResult{}, err
	}
	defer done()
	p.Path = src.Path
	return t.Maker.Thumbnail(ctx, p)
}

// keepCached stores a picture in its cache and trims the cache to its cap.
// A failed write is logged: the viewer or the tile has its picture all the
// same.
func keepCached(k pictureCache, id c.FileID, version string, data []byte) {
	ctx := context.Background() // kept even when the viewer has moved on
	if err := k.put(ctx, id, version, data); err != nil {
		logger.Warn("picture not cached", "kind", k.name, "file", id, "err", err)
		return
	}
	if err := k.trim(ctx); err != nil {
		logger.Warn("trimming the cache", "kind", k.name, "err", err)
	}
}

// folderGone says whether the folder of the file at path cannot be reached:
// the drive is unplugged, so the file is not refused for good.
func (t *Thumbs) folderGone(ctx context.Context, path string) bool {
	_, err := t.Files.Stat(ctx, filepath.Dir(path))
	return err != nil
}

// thumbError turns the worker's answer about the file itself into
// ErrNoThumb. Anything else (no worker, a deadline) may pass, and is tried
// again at the next request.
func thumbError(err error) error {
	if apierr.FileFault(err) {
		return fmt.Errorf("%w: %w", ErrNoThumb, err)
	}
	return err
}

// turns lets a fixed number of callers work at once. When all places are
// taken, the caller that came last is the next to get one.
type turns struct {
	mu      sync.Mutex
	free    int
	waiting []chan struct{} // oldest first
}

func newTurns(places int) *turns { return &turns{free: places} }

// take returns when the caller has a place, or with the context's error
// when it ends first; the caller then has none and leaves the queue.
func (q *turns) take(ctx context.Context) error {
	q.mu.Lock()
	if q.free > 0 {
		q.free--
		q.mu.Unlock()
		return nil
	}
	mine := make(chan struct{})
	q.waiting = append(q.waiting, mine)
	q.mu.Unlock()
	select {
	case <-mine:
		return nil
	case <-ctx.Done():
		q.leave(mine)
		return ctx.Err()
	}
}

// leave takes a waiter that went away out of the queue. One that was given
// a place meanwhile hands it on.
func (q *turns) leave(mine chan struct{}) {
	q.mu.Lock()
	i := slices.Index(q.waiting, mine)
	if i >= 0 {
		q.waiting = slices.Delete(q.waiting, i, i+1)
	}
	q.mu.Unlock()
	if i < 0 {
		q.give()
	}
}

// give hands the caller's place to the newest waiter, or frees it.
func (q *turns) give() {
	q.mu.Lock()
	defer q.mu.Unlock()
	last := len(q.waiting) - 1
	if last < 0 {
		q.free++
		return
	}
	close(q.waiting[last])
	q.waiting = q.waiting[:last]
}
