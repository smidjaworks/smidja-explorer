package shell

import (
	"context"
	"io"
	"log/slog"
	"os"
	"sync"
	"time"

	"reflib/internal/app"
	"reflib/internal/applog"
)

// The bounds of the app's end (docs/wails.md, Shutdown order).
const (
	// shutdownLimit is how long the app waits for its parts to stop before
	// it kills the programs it started and exits all the same. The
	// databases are safe either way: SQLite keeps them whole when a process
	// ends mid-write.
	shutdownLimit = 10 * time.Second
	// serversLimit is how long the stop of the model servers may take.
	serversLimit = 3 * time.Second
	// killLimit is how long the kill of the programs the app started may
	// take, when its parts did not stop in time.
	killLimit = 2 * time.Second
	// sightLimit is how long the windows may take to close at the end.
	sightLimit = 2 * time.Second
	// slowStop is how long a part may take to stop before the log says so.
	slowStop = 500 * time.Millisecond
)

// workerGrace is how long the worker may take to end once its input
// closed before it is killed: the jobs with it have stopped already and go
// back in the queue, so a model call it is deep in is lost work only. A
// variable only so the tests' TestMain can shorten it, once, before any
// test runs.
var workerGrace = time.Second

// quit ends the app. The window and the tray icon go at once; the parts
// stop off Wails' loop, which stays free for what a stopping part waits
// on; then Wails quits, its shutdown finding the parts stopped. Never
// inside a call of the UI. Only the first call does anything.
func (sh *shell) quit() {
	if sh.quitting.Swap(true) {
		return
	}
	go func() {
		sh.leaveSight()
		sh.shutdown()
		sh.wails.Quit()
	}()
}

// quitToRestart ends the app for a new copy to start: the shutdown runs in
// Wails' quit, so the lock of the single instance goes right after it, as
// the new copy starts. Under `wails3 dev` this process stays after Quit, so
// its window is closed first: the guard lets it go once quitting is set.
func (sh *shell) quitToRestart() {
	sh.quitting.Store(true)
	sh.leaveSight()
	closeBeforeWaiting(sh.wails)
	sh.wails.Quit()
}

// leaveSight saves where the window was, hides the tray icon and closes
// the windows, waiting at most sightLimit: the app is gone from sight at
// once, however long its parts take to stop. Called off Wails' loop.
func (sh *shell) leaveSight() {
	sh.savePlace()
	sh.hideTray()
	if !closeAll(sh.wails.Window.GetAll, sightLimit) {
		logger.Warn("a window was still open", "after", sightLimit)
	}
}

// savePlace saves where the window was, once: before its window closes.
func (sh *shell) savePlace() {
	sh.placeSaved.Do(func() {
		if err := sh.place.save(sh.dataDir); err != nil {
			logger.Error("save the window's place", "err", err)
		}
	})
}

// hideTray takes the icon away from beside the clock.
func (sh *shell) hideTray() {
	t := &sh.tray
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.tray != nil {
		t.tray.Hide()
	}
}

// shutdown saves where the window was and stops the parts in order,
// waiting at most shutdownLimit. It runs once, from quit, from Wails' quit
// or after Run returns, whichever comes first.
func (sh *shell) shutdown() {
	sh.down.Do(sh.shutdownOnce)
}

func (sh *shell) shutdownOnce() {
	sh.quitting.Store(true)
	sh.core.Updates.Ending() // the work an install at the end waits for, before it stops
	sh.savePlace()
	began := time.Now()
	if within(shutdownLimit, sh.stop) {
		sh.stopped = true
		if err := sh.sessions.End(); err != nil {
			logger.Error("clear the running marker", "err", err)
		}
		logger.Info("stopped", "took", time.Since(began).Round(time.Millisecond))
	} else {
		logger.Warn("still stopping; the programs it started are killed, and it exits all the same", "after", shutdownLimit)
		sh.killChildren()
	}
	sh.startAgainIfAsked() // once the databases are closed, while the log is open
	sh.installIfAsked()    // the update's installer, which waits for this process to end
	sh.gw.close()
	sh.stopMetrics() // the last snapshot, the shutdown in it
	sh.closeLog()
}

// killChildren kills the worker and the model servers the app started,
// when its parts did not stop in time. The job object ends them with the
// app too (BindLifetime), but not one whose binding failed.
func (sh *shell) killChildren() {
	if !within(killLimit, func() {
		sh.host.Stop(0)
		sh.servers.KillAll()
	}) {
		logger.Warn("the worker and the model servers were still being killed", "after", killLimit)
	}
}

// within runs f and waits for it at most limit: false when the time ran
// out, f going on on its own.
func within(limit time.Duration, f func()) bool {
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case <-done:
		return true
	case <-timer.C:
		return false
	}
}

// timed runs the stop of a part and says in the shell's log when it took
// longer than slowStop, so a slow end names what held it.
func timed(what string, stop func()) { timedTo(logger, what, stop) }

// timedTo is timed, saying it in log.
func timedTo(log *slog.Logger, what string, stop func()) {
	began := time.Now()
	stop()
	if took := time.Since(began); took > slowStop {
		log.Warn("slow stop", "part", what, "took", took.Round(time.Millisecond))
	}
}

// closeLog sends the log back to stderr and closes the file.
func (sh *shell) closeLog() {
	if sh.logs != nil {
		applog.Reset(os.Stderr)
		_ = sh.logs.Close()
		sh.logs = nil
	}
}

// stop ends what runs, each part before what it uses. Every background
// part is halted first, so their work winds down together and the waits
// in order below find them ended; then the worker and the model servers go
// together, once nothing asks them anything.
//
// The background jobs are the runner's (core.Runner): it halts them, and
// stops those of each stage in the stage's order, which is written down in
// internal/app/job/jobplan.go. What is not a job (the assistants, the copies
// and moves, the watches, the scans and the walks, the model manager, the
// thumbnails, the hubs, the worker and the model servers, the stand-ins,
// the queue's lines, the databases) stops here, between the stages.
func (sh *shell) stop() {
	k := sh.core
	k.Runner.Halt()                            // every job that puts back what it had not finished, at once
	sh.stopJobs(app.StopFirst)                 // the updates' daily check and a download, before the library closes
	timed("the assistants", sh.stopAssistants) // no call reads the library while it closes
	sh.stopJobs(app.StopGovernor)
	timed("the copies and moves", k.Transfers.Close) // what it copies stops at a whole file
	timed("the open folder's watch", k.Open.Stop)    // the watches before the library closes under them
	sh.stopJobs(app.StopReaders)                     // the jobs that read the library, before the scans that wake them
	timed("the scans", k.Scans.Stop)
	timed("the walks", k.Walks.Close)
	sh.stopJobs(app.StopSweeps)
	sh.stopJobs(app.StopCore)                   // the counts and the refills it queues, before the backlog they feed
	sh.stopJobs(app.StopModelWork)              // what runs on the worker or beside it, before the worker stops
	timed("the model manager", sh.manager.Stop) // the downloads keep their parts; before the worker and the library
	timed("the thumbnails", k.Thumbs.Close)     // the thumbnails being made, before their store closes
	timed("the hubs", sh.closeHubs)
	timed("the worker and the model servers", sh.stopChildren)
	timed("the stand-ins", k.Thumbs.StandIns.Close) // the stand-ins' files, once the worker has stopped (ADR 0056)
	sh.stopJobs(app.StopLast)                       // the library check on its read connection, before the library closes
	timed("the queue's lines", k.Jobs.Close)        // jobs.progress reads the library
	timed("the databases", sh.closeStores)
}

// stopJobs stops the background jobs of a stage, in the stage's order,
// each timed under its kind.
func (sh *shell) stopJobs(stage app.StopStage) {
	sh.core.Runner.Stop(stage, func(kind string, stop func()) { timed("the job "+kind, stop) })
}

// stopChildren stops the worker and the model servers together: each
// exits or is killed on its own clock, the worker after workerGrace and
// llama-server within serversLimit, and the app waits for the slower.
func (sh *shell) stopChildren() {
	both(func() { sh.host.Stop(workerGrace) }, sh.stopServers)
}

// both runs f and g at once and returns when both have.
func both(f, g func()) {
	var wg sync.WaitGroup
	wg.Go(f)
	g()
	wg.Wait()
}

// stopServers stops the model servers, waiting at most serversLimit for
// llama-server to go.
func (sh *shell) stopServers() {
	ctx, cancel := context.WithTimeout(context.Background(), serversLimit)
	defer cancel()
	sh.servers.StopAll(ctx)
}

// closeHubs closes the hubs that tell the UI what changed.
func (sh *shell) closeHubs() {
	sh.core.ThumbsReady.Close()
	sh.core.TagsChanged.Close()
	sh.core.SourcesChanged.Close()
	sh.core.Described.Close()
}

// closeStores closes the database files, the library last.
func (sh *shell) closeStores() {
	for _, s := range []struct {
		what  string
		store io.Closer
	}{
		{"the thumbnails", sh.thumbs},
		{"the embeddings", sh.vectors},
		{"the descriptions' embeddings", sh.texts},
		{"the library", sh.lib},
	} {
		if err := s.store.Close(); err != nil {
			logger.Error("close", "part", s.what, "err", err)
		}
	}
}
