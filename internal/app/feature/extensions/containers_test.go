package extensions

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"reflib/internal/app/apptest"
	"reflib/internal/datafiles"
)

const (
	leftRunning = "smidja-ext-dead-links-abcdefgh23"
	leftGone    = "smidja-ext-dead-links-zyxwvuts76"
	docker      = `C:\docker\docker.exe`
)

// leaves writes the file of the containers as an app that crashed left it.
func (r *toolRig) leaves(t *testing.T, names ...string) {
	t.Helper()
	data, err := json.Marshal(containersFile{Names: names})
	must(t, err)
	must(t, os.WriteFile(filepath.Join(r.data, datafiles.ExtensionContainers), data, 0o644))
}

// named are the containers the file names now.
func (r *toolRig) named(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(r.data, datafiles.ExtensionContainers))
	must(t, err)
	var f containersFile
	must(t, json.Unmarshal(data, &f))
	return f.Names
}

// lists is docker's list of the two containers left, as removeLeft asks it.
const lists = docker + " ps -a --format {{.Names}} --filter name=" + leftRunning + " --filter name=" + leftGone

// The first docker start removes the containers an app that crashed left,
// those docker still has and the file names, and no other; the tool's own
// is named while it runs.
func TestTheContainersOfACrashedRunAreRemoved(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, dockerRun())
	r.x.tools.Minute = time.Minute // not stopped as idle meanwhile
	r.leaves(t, leftRunning, "postgres", "--all", leftGone)
	remove := []string{docker, "rm", "-f", leftRunning}
	r.plat.Outputs[docker+" image inspect "+dockerRun().Image] = "[]"
	r.plat.Outputs[lists] = leftRunning + "\nsmidja-ext-dead-links-abcdefgh23x\npostgres\n"
	r.plat.Outputs[strings.Join(remove, " ")] = leftRunning
	must(t, r.action(id))
	r.plat.mu.Lock()
	ran := slices.Clone(r.plat.ran)
	r.plat.mu.Unlock()
	removed := slices.DeleteFunc(ran, func(a []string) bool { return a[1] != "rm" })
	if len(removed) != 1 || !slices.Equal(removed[0], remove) {
		t.Errorf("removed %v", removed)
	}
	own := r.plat.started()[0].Start.Args[3]
	if got := r.named(t); !slices.Equal(got, []string{own}) {
		t.Errorf("named %v, want %s", got, own)
	}
	r.plat.Outputs[docker+" stop --time 5 "+own] = own
	must(t, r.x.Switch(tctx, id, false))
	apptest.EventuallyWithin(t, slow, "the container stopped is named no more", func() bool {
		cs := &r.x.tools.containers
		cs.mu.Lock()
		defer cs.mu.Unlock()
		return len(cs.names) == 0
	})
	if got := r.named(t); len(got) != 0 {
		t.Errorf("still named %v", got)
	}
}

// A clean-up that fails neither stops the start nor forgets the names.
func TestAStartGoesOnWithoutTheCleanUp(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, dockerRun())
	r.x.tools.Minute = time.Minute // not stopped as idle meanwhile
	r.leaves(t, leftRunning, leftGone)
	r.plat.Outputs[docker+" image inspect "+dockerRun().Image] = "[]"
	must(t, r.action(id)) // docker ps does not run
	if got := r.named(t); len(got) != 3 || !slices.Equal(got[:2], []string{leftRunning, leftGone}) {
		t.Errorf("named %v", got)
	}
}
