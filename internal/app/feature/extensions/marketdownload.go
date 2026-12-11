package extensions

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
// file is removed by Cancel as before.

// downloadTellEvery is how often a download's bytes are told at most.
const downloadTellEvery = 150 * time.Millisecond

// errDownloadCanceled is the cause of a download Cancel stopped.
var errDownloadCanceled = errors.New("the download was cancelled")

// downloading is download under a context Cancel can stop.
func (x *Extensions) downloading(ctx context.Context, source, indexURL, name string, v market.Version) ([]byte, error) {
	ctx, stop := context.WithCancelCause(ctx)
	key := pendingKey(source, name)
	m := &x.market
	m.mu.Lock()
	m.downloads[key] = stop
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		delete(m.downloads, key)
		m.mu.Unlock()
		stop(nil)
	}()
	return x.download(ctx, source, indexURL, name, v)
}

// stopDownload stops the download of name from source, if one is under
// way.
func (x *Extensions) stopDownload(source, name string) {
	m := &x.market
	m.mu.Lock()
	stop := m.downloads[pendingKey(source, name)]
	m.mu.Unlock()
	if stop != nil {
		stop(errDownloadCanceled)
		logger.Info("a market download was cancelled", "source", source, "name", name)
	}
}

// toldDownload is the progress of a download of size bytes, told to the
// UI at most every downloadTellEvery, and always at its end.
func (x *Extensions) toldDownload(source, name string, size int64) reach.Progress {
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
			x.b.Send(api.EvMarketDownload, api.MarketDownload{Source: source, Name: name, Got: got, Size: size})
		}
	}
}

func errCanceled(source, name string) error {
	return apierr.New(api.APIInvalid, api.ReasonMarketCanceled, "The download of "+name+" was cancelled",
		map[string]string{valSource: source, valName: name})
}
