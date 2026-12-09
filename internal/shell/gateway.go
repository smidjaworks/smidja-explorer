package shell

import (
	"context"
	"sync/atomic"
	"time"

	"reflib/internal/app/feature/datafolder"
	"reflib/internal/app/feature/modelmanager"
	"reflib/internal/app/feature/undo"
	"reflib/internal/audit"
	"reflib/internal/contracts"
	"reflib/internal/platform"
)

// gateway is the owner's files under the file log (ADR 0050): one Files,
// wrapped once, handed to everything. What the log cannot know itself (the
// library folders, the models folder, the level of reads) it reads here
// from the stores once they are open; before, the defaults hold.
type gateway struct {
	dataDir string
	log     *audit.Log
	files   contracts.Files
	// run is this run of the app: the one source of the action IDs the log
	// records, and how it tells its own unfinished changes from those a
	// crash left.
	run *contracts.Run

	lib     atomic.Pointer[contracts.Library]
	manager atomic.Pointer[modelmanager.Manager]
	reads   atomic.Value // audit.ReadLevel
}

// newGateway wraps the system's files with the log in the data folder.
func newGateway(dataDir string) *gateway {
	g := &gateway{dataDir: dataDir, run: contracts.NewRun(time.Now()), log: audit.NewLog(datafolder.LogDir(dataDir))}
	g.reads.Store(audit.ReadsOff)
	g.files = audit.Wrap(platform.NewFiles(), g.log, audit.Options{Levels: g.levels, Roots: g.roots, Own: g.own})
	return g
}

// useStores reads the level of reads and gives the log the library and
// the models folder.
func (g *gateway) useStores(lib contracts.Library, mgr *modelmanager.Manager) {
	g.lib.Store(&lib)
	g.manager.Store(mgr)
	level, err := undo.FileLogReads(context.Background(), lib)
	if err != nil {
		logger.Error("read the file log's setting", "err", err)
	}
	g.reads.Store(level)
}

// setReads is a level of reads the owner chose: it holds from the next
// read on.
func (g *gateway) setReads(level audit.ReadLevel) { g.reads.Store(level) }

func (g *gateway) levels() audit.Levels {
	level, _ := g.reads.Load().(audit.ReadLevel)
	return audit.Levels{Reads: level}
}

func (g *gateway) roots() []audit.Root {
	lib := g.lib.Load()
	if lib == nil {
		return nil
	}
	roots, err := undo.FileLogRoots(context.Background(), *lib)
	if err != nil {
		logger.Error("read the file log's library folders", "err", err)
	}
	return roots
}

// own are the data folder and the models folder.
func (g *gateway) own() []string {
	out := []string{g.dataDir}
	if mgr := g.manager.Load(); mgr != nil {
		out = append(out, mgr.FolderPath(context.Background()))
	}
	return out
}

// close writes what the log still holds and closes it.
func (g *gateway) close() {
	if err := g.log.Close(); err != nil {
		logger.Error("close the file log", "err", err)
	}
}
