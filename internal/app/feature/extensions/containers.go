package extensions

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"reflib/internal/datafiles"
	"reflib/internal/extensions/runtime"
	"reflib/internal/smallfile"
)

// The containers left by a run that crashed: Windows ends a tool's
// processes with the app, never the container docker's engine runs for it.
// The data folder's extensions-containers.json names those running, written
// before each starts and once docker says it is gone. The first docker
// start of a run removes what an earlier run left there. Only one copy of
// the app runs on a data folder (internal/instance), so no name in the file
// is another copy's.

// leftWithin is the longest the first docker start waits for an earlier
// run's containers to be removed.
const leftWithin = 10 * time.Second

// containers are the names of the containers the app started, in this data
// folder. Safe for concurrent use.
type containers struct {
	dataDir string // "" keeps no file

	mu    sync.Mutex
	read  bool     // the file was read
	names []string // those not known to be gone, an earlier run's first
	asked bool     // the earlier run's were given (left)
}

// containersFile is the file's content.
type containersFile struct {
	Names []string `json:"names"`
}

// started notes a container about to start; "" is none.
func (cs *containers) started(name string) {
	cs.change(name, func() { cs.names = append(cs.names, name) })
}

// gone notes that docker removed the containers names.
func (cs *containers) gone(names ...string) {
	cs.change(strings.Join(names, ""), func() {
		cs.names = slices.DeleteFunc(cs.names, func(n string) bool { return slices.Contains(names, n) })
	})
}

// change makes a change of the names and writes them; none for "". A write
// that fails is logged: a container may then stay after a crash.
func (cs *containers) change(name string, do func()) {
	if name == "" {
		return
	}
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.load()
	do()
	if cs.dataDir == "" {
		return
	}
	data, _ := json.Marshal(containersFile{Names: cs.names}) // a list of strings
	if err := smallfile.WriteUnsynced(cs.dataDir, cs.path(), data); err != nil {
		logger.Warn("write the names of the extensions' containers", "err", err)
	}
}

// left are the containers an earlier run left, once a run; nil after.
func (cs *containers) left() []string {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	if cs.asked {
		return nil
	}
	cs.asked = true
	cs.load()
	return slices.Clone(cs.names)
}

// path is the file's path in the data folder.
func (cs *containers) path() string { return filepath.Join(cs.dataDir, datafiles.ExtensionContainers) }

// load reads the file once; one missing or broken names none, and a name
// that is not a tool's container is passed over. Call it under mu.
func (cs *containers) load() {
	if cs.read || cs.dataDir == "" {
		return
	}
	cs.read = true
	data, err := smallfile.Read(cs.dataDir, cs.path())
	if err != nil {
		return
	}
	var f containersFile
	if err := json.Unmarshal(data, &f); err != nil {
		logger.Warn("read the names of the extensions' containers", "err", err)
		return
	}
	cs.names = slices.DeleteFunc(f.Names, func(n string) bool { return !runtime.ToolContainer(n) })
}

// removeLeft removes the containers an earlier run left, at the first start
// of a docker tool: those docker still has, within leftWithin. A failure
// never stops the start; the names stay for the next run.
func (t *Tools) removeLeft(ctx context.Context, docker string) {
	names := t.containers.left()
	if len(names) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, leftWithin)
	defer cancel()
	list := []string{"ps", "-a", "--format", "{{.Names}}"}
	for _, n := range names {
		list = append(list, "--filter", "name="+n)
	}
	out, err := t.x.b.Plat.ProgramOutput(ctx, docker, list...)
	if err != nil {
		logger.Warn("look for the containers an earlier run left", "err", err)
		return
	}
	there := slices.DeleteFunc(strings.Fields(out), func(n string) bool { return !slices.Contains(names, n) })
	if len(there) > 0 {
		if _, err := t.x.b.Plat.ProgramOutput(ctx, docker, append([]string{"rm", "-f"}, there...)...); err != nil {
			logger.Warn("remove the containers an earlier run left", "containers", there, "err", err)
			return
		}
		logger.Info("the containers an earlier run left were removed", "containers", there)
	}
	t.containers.gone(names...)
}
