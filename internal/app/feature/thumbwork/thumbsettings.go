package thumbwork

import (
	"context"
	"slices"
	"strconv"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/setting"

	c "reflib/internal/contracts"
)

// ThumbSettings is the size and quality the thumbnails are made at (ADR
// 0026). Both are in every thumbnail's version, so changing one makes every
// stored thumbnail a miss; the refill makes them again in the background.
type ThumbSettings struct {
	Size    int // the longest side of the normal size, pixels; the large size is twice this
	Quality int // of the WebP, 1 to 100
}

// DefaultThumbSettings are the settings until the owner changes them.
var DefaultThumbSettings = ThumbSettings{Size: 384, Quality: 80}

// What the settings offer (board 7): three sizes and three qualities.
var (
	ThumbSizes     = []int{256, 384, 512}
	ThumbQualities = []int{70, 80, 90}
)

// The keys of the thumbnail settings, of a refill that has not ended, and
// of whether all its files were listed. A refill an earlier version stored
// says nothing of its listing: it reads as cut off, and is listed again.
const (
	keyThumbSettings     = "thumbSettings"
	keyThumbRefill       = "thumbRefill"
	keyThumbRefillListed = "thumbRefillListed"
)

// refillState is how far the refill came. The zero value has none.
type refillState struct {
	mu     sync.Mutex // also keeps the two stored settings together
	run    int        // counts the refills begun: only the last one's listing counts
	listed bool       // the files of the last refill are all listed
	cut    bool       // an earlier run of the app was cut off listing it (GoOnWithRefill)
}

// valid says whether the settings offer both values.
func (s ThumbSettings) valid() bool {
	return slices.Contains(ThumbSizes, s.Size) && slices.Contains(ThumbQualities, s.Quality)
}

// thumbSettingsIn is what the UI asks for. A value of zero keeps the one
// in use; any other value the settings do not offer is refused.
func thumbSettingsIn(next api.Settings, now ThumbSettings) (ThumbSettings, error) {
	asked := ThumbSettings{Size: next.ThumbSize, Quality: next.ThumbQuality}
	if asked.Size == 0 {
		asked.Size = now.Size
	}
	if asked.Quality == 0 {
		asked.Quality = now.Quality
	}
	if !asked.valid() {
		return now, errThumbSetting(asked)
	}
	return asked, nil
}

// storedThumbSettings are the stored settings, or the defaults when none
// are stored or what is stored is not offered.
func storedThumbSettings(ctx context.Context, store c.SettingsStore) (ThumbSettings, error) {
	return setting.ReadOffered(ctx, store, keyThumbSettings, ThumbSettings.valid, DefaultThumbSettings)
}

// LoadThumbSettings hands the stored settings to the thumbnails, and tells
// the backlog of a refill an earlier run did not end; one whose files were
// not all listed waits for GoOnWithRefill. Call it at start, after
// UseBacklog.
func (k *Thumbwork) LoadThumbSettings(ctx context.Context) error {
	s, err := storedThumbSettings(ctx, k.Lib)
	if err != nil {
		return err
	}
	k.Thumbs.SetSettings(s)
	refill, err := setting.Read[bool](ctx, k.Lib, keyThumbRefill)
	if err != nil || k.Backlog == nil || !refill {
		return err
	}
	listed, err := setting.Read[bool](ctx, k.Lib, keyThumbRefillListed)
	if err != nil {
		return err
	}
	k.refill.mu.Lock()
	k.refill.listed, k.refill.cut = listed, !listed
	k.refill.mu.Unlock()
	k.Backlog.SetRefill(listed)
	return nil
}

// ThumbSettingsOut adds the thumbnail settings to what the UI gets.
func (k *Thumbwork) ThumbSettingsOut(s *api.Settings) {
	now := DefaultThumbSettings
	if k.Thumbs != nil {
		now = k.Thumbs.Settings()
	}
	s.ThumbSize, s.ThumbQuality = now.Size, now.Quality
}

// PutThumbSettings stores the size and quality. When either changed, every
// thumbnail of the library folders is made again in the background.
func (k *Thumbwork) PutThumbSettings(ctx context.Context, next api.Settings) error {
	if k.Thumbs == nil {
		return nil
	}
	now := k.Thumbs.Settings()
	asked, err := thumbSettingsIn(next, now)
	if err != nil || asked == now {
		return err
	}
	if err := k.Put(ctx, keyThumbSettings, asked); err != nil {
		return err
	}
	k.Thumbs.SetSettings(asked)
	logger.Info("thumbnail settings changed", "size", asked.Size, "quality", asked.Quality, "wasSize", now.Size, "wasQuality", now.Quality)
	return k.startRefill(ctx)
}

// startRefill records that a refill runs, so a restart goes on with it, and
// queues it in the background: listing 150,000 files takes a moment.
func (k *Thumbwork) startRefill(ctx context.Context) error {
	if k.Backlog == nil {
		return nil
	}
	run, err := k.beginRefill(ctx)
	if err != nil {
		return err
	}
	marked, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return apierr.Store(err, apierr.NotBuilt())
	}
	k.Life.Go(func(ctx context.Context) { k.listRefill(ctx, run, marked) })
	return nil
}

// beginRefill records a refill with no file listed yet, and numbers it.
func (k *Thumbwork) beginRefill(ctx context.Context) (run int, err error) {
	k.refill.mu.Lock()
	defer k.refill.mu.Unlock()
	if err := k.Put(ctx, keyThumbRefillListed, false); err != nil { // first: never a new refill with the old one's listing
		return 0, err
	}
	k.refill.run++
	k.refill.listed, k.refill.cut = false, false
	return k.refill.run, k.Put(ctx, keyThumbRefill, true)
}

// GoOnWithRefill lists again the files of a refill whose listing an earlier
// run of the app did not end; a file queued then is queued once, and one
// made then needs nothing. It does nothing when there is none. Call it once
// the jobs run and ffmpeg was looked for: without it no video is listed.
func (k *Thumbwork) GoOnWithRefill(ctx context.Context) {
	k.refill.mu.Lock()
	run, cut := k.refill.run, k.refill.cut
	k.refill.cut = false
	k.refill.mu.Unlock()
	if !cut {
		return
	}
	marked, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		logger.Error("go on with the refill of the thumbnails", "err", err)
		return
	}
	k.listRefill(ctx, run, marked)
}

// listRefill queues a refill's files, then records that all are listed. A
// listing cut off is not recorded, so the next start lists them again.
func (k *Thumbwork) listRefill(ctx context.Context, run int, marked []c.Dir) {
	if err := k.Backlog.Refill(ctx, marked); err != nil {
		if ctx.Err() == nil {
			logger.Error("refill of the thumbnails", "err", err)
		}
		return
	}
	if k.refillListed(ctx, run) {
		k.Backlog.SetRefill(true) // after the jobs and the record: an empty queue ends the refill
		k.Backlog.progress(true)
	}
}

// refillListed records that a refill's files are all listed; false when
// another began meanwhile, whose own listing counts.
func (k *Thumbwork) refillListed(ctx context.Context, run int) bool {
	k.refill.mu.Lock()
	defer k.refill.mu.Unlock()
	if run != k.refill.run {
		return false
	}
	if err := setting.Write(ctx, k.Lib, keyThumbRefillListed, true); err != nil {
		logger.Error("refill of the thumbnails", "err", err) // the next start lists them again
	}
	k.refill.listed = true
	return true
}

// RefillDone forgets a refill once the backlog has made it; not one still
// being listed, for which the queue was empty too early.
func (k *Thumbwork) RefillDone() {
	k.refill.mu.Lock()
	defer k.refill.mu.Unlock()
	if !k.refill.listed {
		return
	}
	if err := setting.Write(context.Background(), k.Lib, keyThumbRefill, false); err != nil {
		logger.Error("refill of the thumbnails", "err", err)
	}
	logger.Info("thumbnail refill done")
}

func errThumbSetting(s ThumbSettings) error {
	return apierr.New(api.APIInvalid, api.ReasonThumbSetting, "The settings do not offer this thumbnail size or quality",
		map[string]string{"size": strconv.Itoa(s.Size), "quality": strconv.Itoa(s.Quality)})
}
