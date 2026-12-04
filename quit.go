package main

import (
	"context"
	"io"
	"log"
	"os"
	"sync"
	"time"
)

// The bounds of the app's end (docs/wails.md, Shutdown order).
const (
	// shutdownLimit is how long the app waits for its parts to stop before
	// it kills the programs it started and exits all the same. The
	// databases are safe either way: SQLite keeps them whole when a process
	// ends mid-write.
	shutdownLimit = 10 * time.Second
	// workerGrace is how long the worker may take to end once its input
	// closed before it is killed: the jobs with it have stopped already
	// and go back in the queue, so a model call it is deep in is lost work
	// only.
	workerGrace = time.Second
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
		log.Printf("a window was still open after %s", sightLimit)
	}
}

// savePlace saves where the window was, once: before its window closes.
func (sh *shell) savePlace() {
	sh.placeSaved.Do(func() {
		if err := sh.place.save(sh.dataDir); err != nil {
			log.Print("saving the window's place: ", err)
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
			log.Print("clear the running marker: ", err)
		}
		log.Printf("stopped after %s", time.Since(began).Round(time.Millisecond))
	} else {
		log.Printf("still stopping after %s; the programs it started are killed, and it exits all the same", shutdownLimit)
		sh.killChildren()
	}
	sh.startAgainIfAsked() // once the databases are closed, while the log is open
	sh.installIfAsked()    // the update's installer, which waits for this process to end
	sh.gw.close()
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
		log.Printf("the worker and the model servers were still being killed after %s", killLimit)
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

// timed runs the stop of a part and says in the log when it took longer
// than slowStop, so a slow end names what held it.
func timed(what string, stop func()) {
	began := time.Now()
	stop()
	if took := time.Since(began); took > slowStop {
		log.Printf("stopping %s took %s", what, took.Round(time.Millisecond))
	}
}

// closeLog sends the log back to stderr and closes the file.
func (sh *shell) closeLog() {
	if sh.logs != nil {
		log.SetOutput(os.Stderr)
		_ = sh.logs.Close()
		sh.logs = nil
	}
}

// stop ends what runs, each part before what it uses. Every background
// part is halted first, so their work winds down together and the waits
// in order below find them ended; then the worker and the model servers go
// together, once nothing asks them anything.
func (sh *shell) stop() {
	halt(sh.halters())
	timed("the updates", sh.core.Updates.Close) // the daily check and a download, before the library closes
	timed("the assistants", sh.stopAssistants)  // no call reads the library while it closes
	timed("the governor", sh.gov.Stop)
	timed("the copies and moves", sh.core.Transfers.Close) // what it copies stops at a whole file
	timed("the open folder's watch", sh.core.Open.Stop)    // the watches before the library closes under them
	sh.stopReaders()
	sh.stopScans()
	sh.stopModelWork()
	timed("the hubs", sh.closeHubs)
	timed("the worker and the model servers", sh.stopChildren)
	timed("the stand-ins", sh.core.Thumbs.StandIns.Close) // the stand-ins' files, once the worker has stopped (ADR 0056)
	timed("the library check", sh.core.Integrity.Stop)    // a check on its read connection, before the library closes
	timed("the queue's lines", sh.core.Jobs.Close)        // jobs.progress reads the library
	timed("the databases", sh.closeStores)
}

// stopReaders stops the jobs that read the library in the background.
func (sh *shell) stopReaders() {
	// The sources, the merge, the hasher and the search indexer before the
	// scans and the hubs: what they read is told on through sources.changed,
	// tags.changed, counts.changed and the scans' events, and what the scans
	// find wakes them. The merge before the indexer: it changes indexed tags.
	timed("the sources", sh.core.Sources.Stop)        // between two files; it needs only the library
	timed("the merge", sh.core.Merge.Stop)            // between two chunks; it needs only the library
	timed("the census", sh.core.Census.Stop)          // between two pages; it needs only the library
	timed("the classifier", sh.stopClassifiers)       // between two batches, before the worker and the vector files
	timed("the look-alikes", sh.core.Lookalikes.Stop) // between two steps, before vectors.db
	timed("the sequences", sh.core.Sequences.Stop)    // between two folders, before vectors.db
	timed("the hasher", sh.hash.Stop)                 // within a chunk of the file it reads; it needs only the library
	timed("the palettes", sh.core.Palettes.Stop)      // between two files, before thumbs.db closes
	timed("the search index", sh.core.Index.Stop)     // between two chunks; it needs only the library
}

// stopClassifiers stops the classifier and the matching of the tags
// against the descriptions (board 111): both score stored vectors.
func (sh *shell) stopClassifiers() {
	sh.core.Classifier.Stop()
	sh.core.CaptionMatch.Stop()
}

// stopScans stops the scans, the walks, the pruning and the core's own
// work, after the readers they wake.
func (sh *shell) stopScans() {
	timed("the scans", sh.core.Scans.Stop)
	timed("the walks", sh.core.Walks.Close)
	timed("the pruner", sh.prune.Stop)
	timed("the purge", sh.purge.Stop)
	timed("the core's work", sh.core.Stop) // the counts and the refills it queues, before the backlog they feed
}

// stopModelWork stops what runs on the worker or beside it, before the
// worker stops, and the thumbnails being made.
func (sh *shell) stopModelWork() {
	timed("the descriptions", sh.core.Describe.Stop) // its batch dropped, before the worker, llama-server and vectors.db
	timed("the comparison", sh.core.Comparison.Stop) // its batch dropped, before the worker
	timed("the backlog", sh.backlog.Stop)            // before the worker, so the jobs with it end well
	timed("the clean-up", sh.core.Cleanup.Stop)
	timed("the library copies", sh.core.Copies.Stop) // a copy under way, before the library closes
	timed("the vector repair", sh.repair.Stop)       // between two pages, before vectors.db closes
	timed("the text vector repair", sh.textFix.Stop) // the same for textvectors.db
	timed("the model manager", sh.manager.Stop)      // the downloads keep their parts; before the worker and the library
	timed("the thumbnails", sh.core.Thumbs.Close)    // the thumbnails being made, before their store closes
}

// halter is a part whose work can be told to end without waiting for it.
type halter interface{ Halt() }

// halters are the background parts the app's end halts at once: those
// that only read and write the databases and ask the worker or
// llama-server, each putting back what it had not finished when its
// context ends. Not the thumbnails, the copies and moves, the watches or
// the worker: their stops come in order.
func (sh *shell) halters() []halter {
	k := sh.core
	return []halter{
		k.Sources, k.Merge, k.Census, k.Classifier, k.Lookalikes, sh.hash, k.Palettes, k.Index,
		sh.prune, sh.purge, k.Counts, k.Describe, k.Comparison, sh.backlog, k.Cleanup, k.Copies, sh.repair, sh.textFix,
		k.Integrity, k.Sequences,
	}
}

// halt halts each part, waiting for none.
func halt(parts []halter) {
	for _, p := range parts {
		p.Halt()
	}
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
			log.Printf("closing %s: %v", s.what, err)
		}
	}
}
