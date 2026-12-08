package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform"
	"reflib/internal/thumbs/sqlitethumbs"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// harness is the app's core as internal/shell/shell.go builds it, without
// the window: the stores in a data folder of its own, the worker host, the
// core with its scans and thumbnails, the backlog, and the services the UI
// calls. The governor is left out, so a game or the battery cannot hold the
// backlog while it is measured.
type harness struct {
	plat    c.Platform
	lib     *sqlitelib.Library
	thumbs  *sqlitethumbs.Store
	host    *app.WorkerHost
	core    *app.Core
	backlog *thumbwork.Backlog
	nav     *browse.NavService
	files   *app.LibraryService
	routes  http.Handler

	mu     sync.Mutex
	listed time.Time // when the walk of the library ended
	queued time.Time // when its images were queued for the backlog
}

// open builds the harness on the data folder dir. The worker's and the
// app's log lines go to logs.
func open(ctx context.Context, dir string, plat c.Platform, logs io.Writer) (*harness, error) {
	lib, err := sqlitelib.Open(ctx, filepath.Join(dir, sqlitelib.FileName))
	if err != nil {
		return nil, err
	}
	thumbs, err := sqlitethumbs.Open(ctx, filepath.Join(dir, sqlitethumbs.FileName))
	if err != nil {
		_ = lib.Close()
		return nil, err
	}
	h := &harness{plat: plat, lib: lib, thumbs: thumbs}
	h.host = app.NewWorkerHost(nil, logs)
	h.host.Lower = plat.LowerPriority
	files := platform.NewFiles()
	core := app.NewCore(lib, plat, files, c.NewRun(time.Now()))
	core.DataDir = dir
	h.host.Problems = core.Problems
	h.timeFound(core, &h.listed) // told before the backlog queues
	h.backlog = core.StartThumbWork(thumbs, h.host, files, nil)
	h.timeFound(core, &h.queued) // and after
	if err := core.LoadThumbSettings(ctx); err != nil {
		log.Print("the thumbnail settings: ", err)
	}
	h.core = core
	h.nav, h.files = browse.NewNavService(core.Browser), app.NewLibraryService(core)
	h.routes = core.Routes(http.NotFoundHandler())
	return h, nil
}

// timeFound notes in at when a walk ended: added before the backlog's
// hook, when the walk listed its images; after it, when they were queued.
func (h *harness) timeFound(core *app.Core, at *time.Time) {
	core.Scans.OnFound(func(_ context.Context, _ string, dirs []c.DirID) {
		if dirs == nil {
			h.mu.Lock()
			*at = time.Now()
			h.mu.Unlock()
		}
	})
}

// start runs the worker and the backlog, held by the owner's pause, and
// waits for the worker to answer.
func (h *harness) start(ctx context.Context) error {
	h.backlog.Pause(true)
	h.host.Start()
	h.backlog.Start()
	return h.waitReady(ctx, time.Minute)
}

// waitReady waits for a worker that answers.
func (h *harness) waitReady(ctx context.Context, limit time.Duration) error {
	end := time.Now().Add(limit)
	for !h.host.Ready() {
		if time.Now().After(end) {
			st := h.host.State()
			return fmt.Errorf("the worker is not ready after %s: %s %s (the log has why)", limit, st.State, st.Stop)
		}
		if err := pause(ctx, 20*time.Millisecond); err != nil {
			return err
		}
	}
	return nil
}

// close stops the parts in the order of shell.stop.
func (h *harness) close() {
	h.core.Open.Stop()
	h.core.Scans.Stop()
	h.backlog.Stop()
	h.host.Stop(worker.CloseGrace)
	if err := h.thumbs.Close(); err != nil {
		log.Print("closing the thumbnails: ", err)
	}
	if err := h.lib.Close(); err != nil {
		log.Print("closing the library: ", err)
	}
}

// thumb asks the thumbnail route for a file's normal thumbnail, as the
// grid does, and says how long the answer took.
func (h *harness) thumb(ctx context.Context, id int64, version string) (time.Duration, error) {
	url := api.RouteThumb + strconv.FormatInt(id, 10) + "?v=" + version + "&s=" + string(c.ThumbNormal)
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	rec := httptest.NewRecorder()
	start := time.Now()
	h.routes.ServeHTTP(rec, req)
	took := time.Since(start)
	if rec.Code != http.StatusOK {
		return took, fmt.Errorf("thumbnail of file %d: %d %s", id, rec.Code, rec.Body.String())
	}
	return took, nil
}

// memory is the working set of the app and of the worker, added up: now,
// and the sum of their peaks.
func (h *harness) memory() (c.MemoryUse, error) {
	use, err := h.plat.ProcessMemory(os.Getpid())
	if err != nil {
		return use, err
	}
	if pid := h.host.PID(); pid != 0 {
		w, err := h.plat.ProcessMemory(pid)
		if err != nil {
			return use, err
		}
		use.Now += w.Now
		use.Peak += w.Peak
	}
	return use, nil
}

// pause waits d, or less when ctx ends.
func pause(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
