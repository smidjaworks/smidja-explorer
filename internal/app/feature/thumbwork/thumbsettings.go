package thumbwork

import (
	"context"
	"slices"
	"strconv"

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

// The keys of the thumbnail settings and of a refill that has not ended.
const (
	keyThumbSettings = "thumbSettings"
	keyThumbRefill   = "thumbRefill"
)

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
// the backlog of a refill an earlier run did not end. Call it at start,
// after UseBacklog.
func (k *Thumbwork) LoadThumbSettings(ctx context.Context) error {
	s, err := storedThumbSettings(ctx, k.Lib)
	if err != nil {
		return err
	}
	k.Thumbs.SetSettings(s)
	refill, err := setting.Read[bool](ctx, k.Lib, keyThumbRefill)
	if err != nil || k.Backlog == nil {
		return err
	}
	k.Backlog.SetRefill(refill)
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
	if err := k.Put(ctx, keyThumbRefill, true); err != nil {
		return err
	}
	marked, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return apierr.Store(err, apierr.NotBuilt())
	}
	k.Life.Go(func(ctx context.Context) {
		if err := k.Backlog.Refill(ctx, marked); err != nil && ctx.Err() == nil {
			logger.Error("refill of the thumbnails", "err", err)
		}
	})
	return nil
}

// RefillDone forgets a refill once the backlog has made it.
func (k *Thumbwork) RefillDone() {
	if err := setting.Write(context.Background(), k.Lib, keyThumbRefill, false); err != nil {
		logger.Error("refill of the thumbnails", "err", err)
	}
	logger.Info("thumbnail refill done")
}

func errThumbSetting(s ThumbSettings) error {
	return apierr.New(api.APIInvalid, api.ReasonThumbSetting, "The settings do not offer this thumbnail size or quality",
		map[string]string{"size": strconv.Itoa(s.Size), "quality": strconv.Itoa(s.Quality)})
}
