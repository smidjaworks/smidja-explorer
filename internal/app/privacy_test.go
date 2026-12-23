package app

import (
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The never-send list names each rule with the files it covers and how
// many library files it keeps from an assistant; a rule taken off gives
// them back (board 106).
func TestTheNeverSendRulesAreListedAndTakenOff(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	r := newAssistantRig(t)
	s := NewPrivacyService(r.k)
	got, err := s.NeverSend()
	must(t, err)
	if len(got.Folders) != 1 || got.Folders[0].Files != 1 || len(got.Tags) != 2 ||
		got.Tags[0].Name != c.NsfwName || got.Tags[1].Name != "secret" || got.Tags[1].Files != 1 {
		t.Fatalf("the rules: %+v", got)
	}
	if got.Files != 2 {
		t.Errorf("%d files kept, want c.png in private and b.png tagged secret", got.Files)
	}
	// The path as the owner might type it again: another case.
	must(t, s.RemoveNeverSendFolder(strings.ToUpper(filepath.Join(r.root, "private"))))
	must(t, s.RemoveNeverSendTag(int64(r.tag(t, "secret"))))
	must(t, s.RemoveNeverSendTag(int64(r.tag(t, c.NsfwName)))) // on the list from the start (ADR 0079)
	got, err = s.NeverSend()
	must(t, err)
	if len(got.Folders) != 0 || len(got.Tags) != 0 || got.Files != 0 {
		t.Errorf("after taking both off: %+v", got)
	}
}

func TestANeverSendRuleIsRefusedOutsideTheLibrary(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	s := NewPrivacyService(r.k)
	if err := s.AddNeverSendFolder("Refs/private"); reason(err) != api.ReasonPathNotFull {
		t.Errorf("a relative path: %v", err)
	}
	if err := s.AddNeverSendFolder(t.TempDir()); reason(err) != api.ReasonNotInLibrary {
		t.Errorf("a folder outside the library: %v", err)
	}
	if err := s.AddNeverSendTag(99999); reason(err) != api.ReasonTagUnknown {
		t.Errorf("a tag the library does not have: %v", err)
	}
	must(t, s.AddNeverSendFolder(filepath.Join(r.root, "private"))) // again: listed once
	got, err := s.NeverSend()
	must(t, err)
	if len(got.Folders) != 1 {
		t.Errorf("a folder added twice is listed %d times", len(got.Folders))
	}
}

// The sent list counts what assistants were sent and what extensions were
// given (ADR 0072), each file once per program, the assistants first.
func TestTheSentListCountsAssistantsAndExtensions(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	a, b := r.ids["a.png"], r.ids["b.png"]
	must(t, r.k.Lib.RecordSents(tctx, []c.SentRecord{
		{File: a, Producer: ProducerMCP, Host: "Claude Code", What: "facts"},
		{File: a, Producer: c.ProducerExtension, Host: "dead-links", What: "facts"},
		{File: b, Producer: c.ProducerExtension, Host: "dead-links", What: "md5"},
		{File: a, Producer: c.ProducerExtension, Host: "dead-links", What: "facts"},
	}))
	got, err := NewPrivacyService(r.k).SentSummary()
	must(t, err)
	want := []api.SentHost{{Host: "Claude Code", Files: 1}, {Host: "dead-links", Files: 2, Extension: true}}
	if len(got.Hosts) != len(want) || got.Hosts[0] != want[0] || got.Hosts[1] != want[1] {
		t.Errorf("the hosts: %+v, want %+v", got.Hosts, want)
	}
}
