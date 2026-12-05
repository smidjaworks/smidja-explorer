package contracts_test

import (
	"context"
	"regexp"
	"strconv"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// An action ID is "a<the run's start in Unix ms>-<a count>", the form the
// file log has on disk; a run never gives one twice.
func TestARunGivesEachActionItsOwnID(t *testing.T) {
	started := time.UnixMilli(1764930000123)
	run := c.NewRun(started)
	first, second := run.NewAction(), run.NewAction()
	if first != "a1764930000123-1" || second != "a1764930000123-2" {
		t.Errorf("the actions are %q and %q", first, second)
	}
	form := regexp.MustCompile(`^a` + strconv.FormatInt(started.UnixMilli(), 10) + `-[0-9]+$`)
	if !form.MatchString(first) || !run.ThisRun(first) || !run.ThisRun(second) {
		t.Errorf("the run does not know %q and %q as its own", first, second)
	}
}

// Two runs each know their own actions and not the other's, also when one
// start is the beginning of the other's digits.
func TestAnActionOfOneRunIsNotOfAnother(t *testing.T) {
	one, other := c.NewRun(time.UnixMilli(1764930000123)), c.NewRun(time.UnixMilli(17649300001234))
	a, b := one.NewAction(), other.NewAction()
	if !one.ThisRun(a) || one.ThisRun(b) {
		t.Errorf("the first run: its own %q %v, the other's %q %v", a, one.ThisRun(a), b, one.ThisRun(b))
	}
	if !other.ThisRun(b) || other.ThisRun(a) {
		t.Errorf("the second run: its own %q %v, the other's %q %v", b, other.ThisRun(b), a, other.ThisRun(a))
	}
	for _, not := range []string{"", "a1-1", "1764930000123-1", "a1764930000123"} {
		if one.ThisRun(not) {
			t.Errorf("%q is taken for an action of the run", not)
		}
	}
}

// Acting starts a new action each time, by the caller and for the job
// named, and each run counts its own.
func TestActingCarriesANewActionOfItsRun(t *testing.T) {
	run := c.NewRun(time.UnixMilli(5))
	first, _ := c.ActorOf(run.Acting(context.Background(), c.ByRename, ""))
	second, ok := c.ActorOf(run.Acting(context.Background(), c.ByHash, "hash"))
	if !ok || first != (c.Actor{By: c.ByRename, Action: "a5-1"}) || second != (c.Actor{By: c.ByHash, Action: "a5-2", Job: "hash"}) {
		t.Errorf("the actors are %+v and %+v", first, second)
	}
	if a, _ := c.ActorOf(c.NewRun(time.UnixMilli(6)).Acting(context.Background(), c.ByOpen, "")); a.Action != "a6-1" {
		t.Errorf("another run's first action is %q", a.Action)
	}
}
