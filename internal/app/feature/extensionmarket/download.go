package extensionmarket

import (
	"context"
	"errors"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/reach"
)

// A package's download for Review (board 209): its bytes told to the UI
// as they come (api.EvMarketDownload, a few times a second at most), and
// stopped by Cancel. The bytes are held in memory until the download and
// its checks end, so a download stopped leaves no file; a review's scratch
// file is removed by Cancel as before. One whose source stopped answering
// keeps what it got, in memory and for one download only, and its Try
// again goes on from there (board 209); Cancel drops it.

// downloadTellEvery is how often a download's bytes are told at most.
const downloadTellEvery = 150 * time.Millisecond

// errDownloadCanceled is the cause of a download Cancel stopped.
var errDownloadCanceled = errors.New("the download was cancelled")

// downloading is listedPackage under a context Cancel can stop, also while
// it waits for another read or download.
func (m *Market) downloading(ctx context.Context, s market.Source, name, version string) (downloaded, error) {
	ctx, stop := context.WithCancelCause(ctx)
	key := pendingKey(s.ID, name)
	m.mu.Lock()
	m.downloads[key] = stop
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		delete(m.downloads, key)
		m.mu.Unlock()
		stop(nil)
	}()
	got, err := m.listedPackage(ctx, s, name, version)
	if err != nil && errors.Is(context.Cause(ctx), errDownloadCanceled) {
		return got, errCanceled(s.ID, name)
	}
	return got, err
}

// stopDownload stops the download of name from source, if one is under
// way, and drops what one cut short got.
func (m *Market) stopDownload(source, name string) {
	key := pendingKey(source, name)
	m.mu.Lock()
	stop := m.downloads[key]
	if m.cut != nil && m.cut.key == key {
		m.cut = nil
	}
	m.mu.Unlock()
	if stop != nil {
		stop(errDownloadCanceled)
		logger.Info("a market download was cancelled", "source", source, "name", name)
	}
}

// cutDownload is what a download of the package with the SHA-256 got
// before its source stopped answering, by source and name.
type cutDownload struct {
	key, sha256 string
	got         []byte
}

// takeCut is what an earlier try of the same package got, taken; nil for
// none.
func (m *Market) takeCut(source, name string, v market.Version) []byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	cut := m.cut
	m.cut = nil
	if cut == nil || cut.key != pendingKey(source, name) || cut.sha256 != v.SHA256 {
		return nil
	}
	return cut.got
}

// keepCut keeps what a download its source stopped answering got, in
// place of any kept before.
func (m *Market) keepCut(source, name string, v market.Version, err error) {
	var e *reach.Error
	if !errors.As(err, &e) || e.Code != reach.FailedUnreachable || len(e.Got) == 0 {
		return
	}
	m.mu.Lock()
	m.cut = &cutDownload{key: pendingKey(source, name), sha256: v.SHA256, got: e.Got}
	m.mu.Unlock()
}

// toldDownload is the progress of a download of size bytes, told to the
// UI at most every downloadTellEvery, and always at its end.
func (m *Market) toldDownload(source, name string, size int64) reach.Progress {
	var mu sync.Mutex
	var last time.Time
	return func(got int64) {
		mu.Lock()
		now := time.Now()
		due := got >= size || now.Sub(last) >= downloadTellEvery
		if due {
			last = now
		}
		mu.Unlock()
		if due {
			m.b.Send(api.EvMarketDownload, api.MarketDownload{Source: source, Name: name, Got: got, Size: size})
		}
	}
}

func errCanceled(source, name string) error {
	return apierr.New(api.APIInvalid, api.ReasonMarketCanceled, "The download of "+name+" was cancelled",
		map[string]string{valSource: source, valName: name})
}
