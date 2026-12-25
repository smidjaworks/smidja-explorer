package app

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/extensions"
	"reflib/internal/extensions/canvas"
	"reflib/internal/instance"
	"reflib/internal/mcp"
	"reflib/internal/models/modeltest"
	"reflib/internal/platform"
	"reflib/internal/testkit"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// calls keeps the calls in memory.
type calls struct{ got []mcp.Call }

func (l *calls) Write(call mcp.Call) error { l.got = append(l.got, call); return nil }

// assistantRig is a library of three files, Refs/a.png with "cat",
// Refs/b.png with "secret", Refs/private/c.png with "dog"; the folder
// private and the tag secret are never sent; access is Read and tag.
type assistantRig struct {
	k    *Core
	root string
	ids  map[string]c.FileID
	cs   *sdk.ClientSession
}

func newAssistantRig(t *testing.T) *assistantRig {
	t.Helper()
	k := newBareCore(t)
	r := &assistantRig{k: k, root: filepath.Join(t.TempDir(), "Refs"), ids: map[string]c.FileID{}}
	r.scan(t, r.root, "a.png", "b.png")
	r.scan(t, filepath.Join(r.root, "private"), "c.png")
	tags := NewTagService(k)
	for name, tag := range map[string]string{"a.png": "cat", "b.png": "secret", "c.png": "dog"} {
		if _, err := tags.AddNew([]int64{int64(r.ids[name])}, tag); err != nil {
			t.Fatal(err)
		}
	}
	secret := r.tag(t, "secret")
	privacy := NewPrivacyService(k)
	must(t, privacy.AddNeverSendFolder(filepath.Join(r.root, "private")))
	must(t, privacy.AddNeverSendTag(int64(secret)))
	must(t, NewAssistantService(k).SetAccess(mcp.AccessTag))
	r.cs = serveOverThePipe(t, k)
	return r
}

// scan lists files of a folder in the library.
func (r *assistantRig) scan(t *testing.T, dir string, names ...string) {
	t.Helper()
	d, err := r.k.Lib.EnsureDir(tctx, dir)
	must(t, err)
	if dir == r.root {
		must(t, r.k.Lib.SetLibrary(tctx, d.ID, true))
	}
	var entries []c.ScanEntry
	for _, n := range names {
		entries = append(entries, c.ScanEntry{Name: n, Kind: c.KindImage, Size: 1})
	}
	must(t, r.k.Lib.UpsertScan(tctx, dir, entries))
	got, err := r.k.Lib.FileNames(tctx, d.ID)
	must(t, err)
	for _, f := range got {
		r.ids[f.Name] = f.ID
	}
}

func (r *assistantRig) tag(t *testing.T, name string) c.TagID {
	t.Helper()
	vocab, err := r.k.Vocabulary(tctx)
	must(t, err)
	for id, tag := range vocab {
		if tag.Name == name {
			return id
		}
	}
	t.Fatalf("no tag %s", name)
	return 0
}

// pipes numbers the test pipes, so tests side by side never take one name.
var pipes atomic.Int64

// pipeName is a pipe name no other test of the run uses.
func pipeName(kind string) string {
	return fmt.Sprintf("reflib-test-%s-%d-%d", kind, os.Getpid(), pipes.Add(1))
}

// servePipe serves srv on a real local channel of a name of the kind no
// other test takes, and connects to it; the test's end closes both.
func servePipe(t *testing.T, srv *mcp.Server, kind string) io.ReadWriteCloser {
	t.Helper()
	plat := platform.New()
	name := pipeName(kind)
	l, err := plat.ListenLocal(name)
	must(t, err)
	go func() { _ = srv.Serve(context.Background(), l) }()
	t.Cleanup(func() { _ = l.Close(); srv.Close() })
	conn, err := plat.DialLocal(name)
	must(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

// serveOverThePipe serves the assistant on a real local channel and
// connects a client to it as smidja does: the hello, then MCP.
func serveOverThePipe(t *testing.T, k *Core) *sdk.ClientSession {
	t.Helper()
	conn := servePipe(t, mcp.NewServer(NewAssistant(k), &calls{}, "test"), "mcp")
	r := bufio.NewReader(conn)
	must(t, instance.WriteLine(conn, instance.Hello{Mode: instance.ModeMCP, Client: "test-client"}))
	var a instance.Answer
	if err := instance.ReadLine(r, &a); err != nil || !a.OK {
		t.Fatalf("answer %+v, %v", a, err)
	}
	client := sdk.NewClient(&sdk.Implementation{Name: "test-client", Version: "1"}, nil)
	cs, err := client.Connect(tctx, &sdk.IOTransport{Reader: readerCloser{r, conn}, Writer: conn}, nil)
	must(t, err)
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

type readerCloser struct {
	io.Reader
	io.Closer
}

// call calls a tool and gives its answer's JSON, or the code of its error.
func (r *assistantRig) call(t *testing.T, tool string, args map[string]any) (map[string]any, string) {
	t.Helper()
	res, err := r.cs.CallTool(tctx, &sdk.CallToolParams{Name: tool, Arguments: args})
	must(t, err)
	text := ""
	for _, part := range res.Content {
		if tc, ok := part.(*sdk.TextContent); ok {
			text = tc.Text
		}
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatalf("%s answered %q", tool, text)
	}
	if res.IsError {
		code, _ := out["error"].(string)
		return out, code
	}
	return out, ""
}

func TestAnAssistantSeesOnlyWhatTheRulesLetOut(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	out, code := r.call(t, "search", map[string]any{})
	files, _ := out["files"].([]any)
	if code != "" || len(files) != 1 || files[0].(map[string]any)["path"] != "Refs/a.png" {
		t.Fatalf("search: %v %v", code, out)
	}
	for _, hidden := range []string{"Refs/b.png", "Refs/private/c.png", fmt.Sprint(r.ids["b.png"]), "Refs/../Refs/a.png"} {
		if _, code := r.call(t, "get_file", map[string]any{"file": hidden}); code != mcp.CodeNotFound {
			t.Errorf("get_file %s: %q, want not_found", hidden, code)
		}
	}
	tags, _ := r.call(t, "list_tags", map[string]any{})
	if s := fmt.Sprint(tags); strings.Contains(s, "secret") || !strings.Contains(s, "cat") {
		t.Errorf("list_tags names %v", s)
	}
	if out, code := r.call(t, "add_tags", map[string]any{"files": []string{"Refs/a.png"}, "tags": []string{"secret"}}); code != mcp.CodeUnknownTag || strings.Contains(fmt.Sprint(out), "secret\"") {
		t.Errorf("a never-send tag is unknown: %v %v", code, out)
	}
}

func TestAnAssistantsTagIsAStepNamingItAndTheFileIsInTheSentList(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	out, code := r.call(t, "add_tags", map[string]any{"files": []string{"Refs/a.png"}, "tags": []string{"dogs"}})
	if code != mcp.CodeUnknownTag || fmt.Sprint(out["closest"]) != "[dog]" {
		t.Fatalf("an unknown name comes with the closest: %v %v", code, out)
	}
	if _, code := r.call(t, "add_tags", map[string]any{"files": []string{"Refs/a.png"}, "tags": []string{"dog"}}); code != "" {
		t.Fatalf("add_tags: %v", code)
	}
	hist, err := newUndo(r.k).History(10)
	if err != nil || hist.Undo.Args[StepBy] != StepByMCP || hist.Undo.Args[StepByClient] != "test-client" {
		t.Fatalf("the step: %+v, %v", hist.Undo, err)
	}
	if _, code := r.call(t, "get_file", map[string]any{"file": "Refs/a.png", "parts": []string{"tags"}}); code != "" {
		t.Fatal(code)
	}
	d, err := NewLibraryService(r.k).Detail(int64(r.ids["a.png"]))
	if err != nil || len(d.Sent) == 0 || d.Sent[0].Host != "test-client" || fmt.Sprint(d.Sent[0].What) != "[facts tags]" {
		t.Fatalf("sent list %+v, %v", d.Sent, err)
	}
}

func TestAccessIsReadAtEveryCall(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	svc := NewAssistantService(r.k)
	must(t, svc.SetAccess(mcp.AccessRead))
	if _, code := r.call(t, "add_tags", map[string]any{"files": []string{"Refs/a.png"}, "tags": []string{"cat"}}); code != mcp.CodeReadOnly {
		t.Errorf("read only: %q", code)
	}
	must(t, svc.SetTool("search", false))
	if _, code := r.call(t, "search", map[string]any{}); code != mcp.CodeToolOff {
		t.Errorf("tool off: %q", code)
	}
	must(t, svc.SetAccess(mcp.AccessOff))
	if _, code := r.call(t, "library_info", map[string]any{}); code != mcp.CodeOff {
		t.Errorf("off: %q", code)
	}
}

func TestGetTagGivesTheOwnersLinks(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	cat := r.tag(t, "cat")
	must(t, NewTagService(r.k).SetLinks(int64(cat), []api.TagLink{{URL: "https://example.com/cats", Title: "Cats"}}))
	out, code := r.call(t, "get_tag", map[string]any{"name": "cat"})
	if code != "" {
		t.Fatalf("get_tag: %s", code)
	}
	links, _ := out["links"].([]any)
	if len(links) != 1 {
		t.Fatalf("links %v; want the one link", out["links"])
	}
	if l, _ := links[0].(map[string]any); l["url"] != "https://example.com/cats" || l["title"] != "Cats" {
		t.Errorf("link %v", l)
	}
}

func TestNoFaceLeavesThroughAnAssistant(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	file := r.ids["a.png"]
	vecs := vectors.NewMemory()
	r.k.Vectors = vecs
	putFaces(t, vecs, "yunet", "sface", file, c.FileFaces{Width: 640, Height: 480, Faces: []c.Face{modeltest.FaceAt(0.123456, 0.2, 0.25, 0.9)}},
		[][]float32{{0.6, 0.8}})
	anna, err := r.k.Lib.PutTag(tctx, 0, c.Tag{Type: c.TagPerson, Name: "anna"})
	must(t, err)
	must(t, r.k.Lib.SetTagByFace(tctx, 0, anna, true))
	must(t, r.k.Lib.SetTagFace(tctx, 0, c.TagFace{File: file, Tag: anna, Box: c.FaceBox{X: 0.123456, Y: 0.2, W: 0.25, H: 0.25}, Answer: c.FaceNo}))
	must(t, r.k.Lib.PutEvidence(tctx, []c.Evidence{{
		File: file, View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerFaceMatch, Model: "centroid:sface", Kind: c.EvidenceTagScores,
		Payload: fmt.Appendf(nil, `{"t":[%d],"s":[900],"b":[[0.123456,0.2,0.25,0.25]]}`, anna),
	}}))
	for tool, args := range map[string]map[string]any{
		"get_file": {"file": "Refs/a.png"}, "search": {}, "list_tags": {}, "find_similar": {"file": "Refs/a.png"},
	} {
		out, _ := r.call(t, tool, args)
		text := strings.ToLower(fmt.Sprint(out))
		for _, part := range []string{"0.123456", "box", "face", "0.6 0.8"} {
			if strings.Contains(text, part) {
				t.Errorf("%s names %q: %v", tool, part, out)
			}
		}
	}
}

// slowSettings reads a setting slowly, as a busy disk does.
type slowSettings struct{ c.Library }

func (s slowSettings) Setting(ctx context.Context, key string) (string, bool, error) {
	time.Sleep(5 * time.Millisecond)
	return s.Library.Setting(ctx, key)
}

// Tools switched off at once all stay off: no change is written over
// another read before it.
func TestToolsSwitchedOffAtOnceAllStayOff(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	r.k.Lib = slowSettings{r.k.Lib}
	svc := NewAssistantService(r.k)
	var wg sync.WaitGroup
	for _, tool := range mcp.Tools {
		wg.Go(func() { must(t, svc.SetTool(tool.Name, false)) })
	}
	wg.Wait()
	a, err := r.k.assistantAccess(tctx)
	must(t, err)
	if len(a.Off) != len(mcp.Tools) {
		t.Errorf("%d of %d tools off: %v", len(a.Off), len(mcp.Tools), a.Off)
	}
}

// A program refused while access was off shows in the banner of Settings ›
// Assistants, sent at once, until the owner dismisses it.
func TestARefusedProgramShowsUntilDismissed(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	var ev testkit.Events
	core.Emit = ev.Add
	at := time.UnixMilli(1_765_000_000_000)
	core.AssistantRefused("other-client", at)
	want := api.AssistantAttempt{Client: "other-client", AtMs: at.UnixMilli()}
	sent, ok := ev.Last(api.EvAssistantChanged).(api.AssistantState)
	if !ok || sent.Refused != want {
		t.Fatalf("sent %+v, want the refused attempt %+v", ev.Last(api.EvAssistantChanged), want)
	}
	svc := NewAssistantService(core)
	if st, err := svc.State(); err != nil || st.Refused != want || st.Rev != sent.Rev {
		t.Errorf("state %+v, %v; want the attempt at the revision sent %v", st, err, sent.Rev)
	}
	must(t, svc.DismissRefused())
	if st, err := svc.State(); err != nil || st.Refused != (api.AssistantAttempt{}) {
		t.Errorf("after the dismissal: %+v, %v", st.Refused, err)
	}
	if n := ev.Count(api.EvAssistantChanged); n != 2 {
		t.Errorf("%d events, want one for the refusal and one for the dismissal", n)
	}
}

// A write never reaches a file the assistant cannot see: adding or taking
// off a tag, or asking for a description, of a file under a never-send
// tag or folder is not found, and the file's tags stay as they were.
func TestAnAssistantsWriteNeverReachesAHiddenFile(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	cat, dog := r.tag(t, "cat"), r.tag(t, "dog")
	before, err := r.k.Lib.TagsOf(tctx, []c.FileID{r.ids["b.png"], r.ids["c.png"]})
	must(t, err)
	for _, hidden := range []string{"Refs/b.png", "Refs/private/c.png"} {
		for tool, tag := range map[string]string{"add_tags": "cat", "remove_tags": "dog"} {
			if _, code := r.call(t, tool, map[string]any{"files": []string{hidden}, "tags": []string{tag}}); code != mcp.CodeNotFound {
				t.Errorf("%s %s: %q, want not_found", tool, hidden, code)
			}
		}
		if _, code := r.call(t, "request_description", map[string]any{"files": []string{hidden}}); code != mcp.CodeNotFound {
			t.Errorf("request_description %s: %q, want not_found", hidden, code)
		}
	}
	after, err := r.k.Lib.TagsOf(tctx, []c.FileID{r.ids["b.png"], r.ids["c.png"]})
	must(t, err)
	if fmt.Sprint(after) != fmt.Sprint(before) || slices.Contains(after[r.ids["b.png"]], cat) || !slices.Contains(after[r.ids["c.png"]], dog) {
		t.Errorf("the hidden files' tags %v, were %v", after, before)
	}
}

// A description asked of a file the assistant sees waits for a model in
// use, and more files than one write takes are refused.
func TestAnAssistantsDescriptionNeedsAModelAndAFewFiles(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	if _, code := r.call(t, "request_description", map[string]any{"files": []string{"Refs/a.png"}}); code != mcp.CodeUnavailable {
		t.Errorf("no description model: %q, want unavailable", code)
	}
	many := make([]string, writeMax+1)
	for i := range many {
		many[i] = "Refs/a.png"
	}
	if _, code := r.call(t, "request_description", map[string]any{"files": many}); code != mcp.CodeInvalid {
		t.Errorf("%d files: %q, want invalid", len(many), code)
	}
}

// A search that finds nothing says which term made it so, in search and in
// the lists kept to a search line; a tag never sent is unknown like any
// other; a sentence needs a model.
func TestAnAssistantIsToldWhyASearchFindsNothing(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	for query, want := range map[string]string{
		"tag:nothing": "unknownTags", "tag:secret": "unknownTags", "-tag:secret": "unknownTags", "batch:nothing": "unknownBatches",
		"kind:picture": "unknownKinds", "color:redd": "unknownColours", "width:big": "unknownSizes",
	} {
		_, value, _ := strings.Cut(query, ":")
		for _, tool := range []string{"search", "list_tags", "list_suggestions"} {
			out, code := r.call(t, tool, map[string]any{"query": query})
			if code != "" || fmt.Sprint(out[want]) != "["+value+"]" {
				t.Errorf("%s %s: %q %v, want %s", tool, query, code, out, want)
			}
		}
	}
	for _, query := range []string{"", "-tag:nsfw", "tag:cat"} {
		if out, _ := r.call(t, "search", map[string]any{"query": query}); out["total"] != 1.0 || out["unknownTags"] != nil {
			t.Errorf("search %q: %v, want the one file", query, out)
		}
	}
	if _, code := r.call(t, "search", map[string]any{"query": `like:"a cat"`}); code != mcp.CodeUnavailable {
		t.Errorf("a sentence without a model: %q, want unavailable", code)
	}
}

// A write says how many files it changed, not how many it named.
func TestAWriteSaysHowManyFilesItChanged(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	a := NewCommandLine(r.k).a
	both := []string{filepath.Join(r.root, "a.png"), filepath.Join(r.root, "b.png")}
	write := func(what string, want int, got mcp.WriteAnswer, err error) {
		t.Helper()
		must(t, err)
		if got.Files != 2 || got.Changed != want {
			t.Errorf("%s: %+v, want %d of 2 changed", what, got, want)
		}
	}
	cat := mcp.TagWriteArgs{Files: both, Tags: []string{"cat"}}
	got, err := a.AddTags(tctx, cat)
	write("add, one has it", 1, got, err)
	got, err = a.AddTags(tctx, cat)
	write("add again", 0, got, err)
	got, err = a.RemoveTags(tctx, mcp.TagWriteArgs{Files: both, Tags: []string{"secret"}})
	write("remove, one has it", 1, got, err)
	got, err = a.AnswerSuggestions(tctx, mcp.AnswerArgs{Files: both, Tag: "dog", Accept: true})
	write("accept", 2, got, err)
	got, err = a.AnswerSuggestions(tctx, mcp.AnswerArgs{Files: both, Tag: "secret"})
	write("reject what neither has", 0, got, err)
}

// A connected client is told when the tools it may use change.
func TestAChangeOfAccessReachesTheSessions(t *testing.T) {
	t.Parallel()
	k := newBareCore(t)
	told := &toldSessions{}
	k.Assistants.Sessions = told
	svc := NewAssistantService(k)
	must(t, svc.SetAccess(mcp.AccessRead))
	must(t, svc.SetTool("search", false))
	if told.times != 2 {
		t.Errorf("told %d times, want 2", told.times)
	}
}

type toldSessions struct{ times int }

func (*toldSessions) Connected() []mcp.Connected { return nil }
func (s *toldSessions) AccessChanged()           { s.times++ }

// A site or a sequence no file has is named as unknown.
func TestAnAssistantIsToldOfASiteOrSequenceNoFileHas(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	for query, want := range map[string]string{"site:nowhere": "unknownSites", `sequence:"knight"`: "unknownSequences"} {
		out, code := r.call(t, "search", map[string]any{"query": query})
		if code != "" || out[want] == nil || out["total"] != 0.0 {
			t.Errorf("search %s: %q %v, want %s", query, code, out, want)
		}
	}
	if out, _ := r.call(t, "search", map[string]any{"query": "sequence:any"}); out["unknownSequences"] != nil {
		t.Errorf("sequence:any is a state, not a name: %v", out)
	}
}

// An assistant lists the collections, searches one, and puts files in one
// the owner made; a name the owner did not make is refused.
func TestAnAssistantUsesTheCollections(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	cols := browse.NewCollectionService(r.k.Browser)
	_, err := cols.Create("Coats", []int64{int64(r.ids["b.png"])})
	must(t, err)
	out, code := r.call(t, "list_collections", map[string]any{})
	if code != "" || fmt.Sprint(out["collections"]) != "[map[favourites:true files:0 name:Favourites] map[files:0 name:Coats]]" {
		t.Fatalf("list_collections: %q %v; the never-sent b.png is not counted", code, out)
	}
	out, code = r.call(t, "add_to_collection", map[string]any{"collection": "coats", "files": []string{"Refs/a.png"}})
	if code != "" || out["changed"] != 1.0 || out["collection"] != "Coats" {
		t.Fatalf("add_to_collection: %q %v", code, out)
	}
	hist, err := newUndo(r.k).History(10)
	if err != nil || hist.Undo.Args[StepBy] != StepByMCP {
		t.Errorf("the step: %+v, %v", hist.Undo, err)
	}
	out, _ = r.call(t, "search", map[string]any{"collection": "Coats"})
	if out["total"] != 1.0 {
		t.Errorf("search in Coats: %v", out)
	}
	if _, code := r.call(t, "add_to_collection", map[string]any{"collection": "Boots", "files": []string{"Refs/a.png"}}); code != mcp.CodeNotFound {
		t.Errorf("a collection the owner did not make: %q", code)
	}
}

// get_status gives the library and the queue; similar by layout without a
// layout read is not available yet; a file of no group has no group.
func TestAnAssistantReadsTheStatusLayoutAndGroups(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	out, code := r.call(t, "get_status", map[string]any{})
	if lib, _ := out["library"].(map[string]any); code != "" || lib["files"] != 1.0 || out["jobs"] == nil {
		t.Errorf("get_status: %q %v; the library as the assistant sees it", code, out)
	}
	if _, code := r.call(t, "find_similar", map[string]any{"file": "Refs/a.png", "by": "layout"}); code != mcp.CodeUnavailable {
		t.Errorf("by layout, none read: %q", code)
	}
	if out, code := r.call(t, "get_file", map[string]any{"file": "Refs/a.png", "parts": []string{"group"}}); code != "" || out["group"] != nil {
		t.Errorf("a file of no group: %q %v", code, out)
	}
}

// A character's series that is never sent is not named with the character,
// on a file that does not carry the series itself. The owner's command line
// is told all.
func TestANeverSentSeriesIsNotNamedWithItsCharacter(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	hidden, err := r.k.Lib.PutTag(tctx, 0, c.Tag{Type: c.TagSeries, Name: "hidden saga"})
	must(t, err)
	open, err := r.k.Lib.PutTag(tctx, 0, c.Tag{Type: c.TagSeries, Name: "open saga"})
	must(t, err)
	alice, err := r.k.Lib.PutTag(tctx, 0, c.Tag{Type: c.TagCharacter, Name: "alice"})
	must(t, err)
	must(t, r.k.Lib.SetSeries(tctx, 0, alice, []c.TagID{hidden, open}))
	must(t, r.k.Lib.SetState(tctx, 0, []c.FileID{r.ids["a.png"]}, alice, c.TagConfirmed))
	must(t, NewPrivacyService(r.k).AddNeverSendTag(int64(hidden)))
	out, code := r.call(t, "get_file", map[string]any{"file": "Refs/a.png"})
	if text := fmt.Sprint(out); code != "" || strings.Contains(text, "hidden saga") || !strings.Contains(text, "open saga") {
		t.Errorf("get_file: %q %v", code, out)
	}
	info := runCmd[mcp.FileAnswer](t, NewCommandLine(r.k), instance.Request{Command: instance.CmdInfo, Path: filepath.Join(r.root, "a.png")})
	if text := fmt.Sprint(info.Tags); !strings.Contains(text, "hidden saga") {
		t.Errorf("the owner's info: %v", info.Tags)
	}
}

// Every other file an answer names, of the file's group and of its
// sequence, has the program in its own sent list; one never sent, which is
// not named, has not.
func TestTheFilesOfAGroupAndASequenceAreInTheSentList(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	r.scan(t, r.root, "a.png", "b.png", "a.en.srt", "step.png")
	must(t, r.k.Lib.SetFoundGroups(tctx, r.dirID(t, r.root), []c.FoundGroup{{
		Lead: "a.png", Parts: []c.FoundPart{{Name: "a.en.srt", Role: c.PartSubtitle, Label: "en", FoundBy: "subtitles@1"}},
	}}))
	_, err := r.k.Lib.MakeSequence(tctx, 0, c.Sequence{
		UID: "uid-knight", Name: "knight", State: c.SequenceConfirmed, FoundBy: c.FoundByOwner,
		Steps: []c.SequenceStep{{File: r.ids["a.png"]}, {File: r.ids["step.png"]}, {File: r.ids["b.png"]}},
	})
	must(t, err)
	out, code := r.call(t, "get_file", map[string]any{"file": "Refs/a.png"})
	if text := fmt.Sprint(out["group"], out["sequence"]); code != "" || !strings.Contains(text, "a.en.srt") || !strings.Contains(text, "step.png") {
		t.Fatalf("get_file: %q %v", code, out)
	}
	for name, want := range map[string]string{"a.en.srt": "[facts]", "step.png": "[facts]", "b.png": ""} {
		sent, err := r.k.sentLines(tctx, r.ids[name])
		must(t, err)
		got := ""
		if len(sent) > 0 {
			got = fmt.Sprint(sent[0].What)
		}
		if len(sent) > 1 || got != want {
			t.Errorf("%s: sent %+v, want %q once", name, sent, want)
		}
	}
}

// With two library folders of one name, a path an answer gives leads back
// to its own file, for an assistant and for an extension kept to one.
func TestAPathNamesOneFileOfTwoFoldersOfOneName(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	first := r.ids["a.png"]
	dir := filepath.Join(t.TempDir(), "Refs")
	d, err := r.k.Lib.EnsureDir(tctx, dir)
	must(t, err)
	must(t, r.k.Lib.SetLibrary(tctx, d.ID, true))
	r.scan(t, dir, "a.png")
	second := r.ids["a.png"]
	for path, id := range map[string]c.FileID{"Refs/a.png": first, "Refs (2)/a.png": second} {
		out, code := r.call(t, "get_file", map[string]any{"file": path, "parts": []string{"tags"}})
		if f, _ := out["file"].(map[string]any); code != "" || f["ref"] != float64(id) || f["path"] != path {
			t.Errorf("get_file %s: %q %v, want the file %d", path, code, out, id)
		}
	}
	if out, code := r.call(t, "search", map[string]any{"folder": "Refs (2)"}); code != "" || out["total"] != 1.0 {
		t.Errorf("search in the second folder: %q %v", code, out)
	}
	value, files, err := r.k.extensionBridgeRead(tctx, []c.DirID{d.ID}, canvas.OpSearch, nil)
	must(t, err)
	if ans, ok := value.(mcp.SearchAnswer); !ok || len(files) != 1 || ans.Files[0].Path != "Refs (2)/a.png" {
		t.Errorf("kept to the second folder: %+v", value)
	}
	page, err := r.k.extensionChooser(tctx, nil, extensions.ChooserAsk{Pick: api.ChooserFolder})
	must(t, err)
	if got := chooserNames(page); !slices.Equal(got, []string{"Refs", "Refs (2)"}) {
		t.Errorf("the chooser's top: %v", got)
	}
}

// A sort a search does not know is refused, not answered in another order.
func TestASearchRefusesAnOrderItDoesNotKnow(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	cl := NewCommandLine(r.k)
	for _, sort := range []string{"kind", "colour"} {
		if _, code := r.call(t, "search", map[string]any{"sort": sort}); code != mcp.CodeInvalid {
			t.Errorf("search by %s: %q, want invalid", sort, code)
		}
		if _, err := cl.Run(tctx, instance.Request{Command: instance.CmdFind, Sort: sort}); mcp.ErrorOf(err).Code != mcp.CodeInvalid {
			t.Errorf("find --sort %s: %v", sort, err)
		}
	}
	for _, sort := range []string{"", "added", "modified", "name", "size", "match"} {
		if _, code := r.call(t, "search", map[string]any{"sort": sort}); code != "" {
			t.Errorf("search by %q: %q", sort, code)
		}
	}
}

// A minus before a key that takes none is named back, never read as if it
// were not there.
func TestAnAssistantIsToldOfAMinusThatDoesNotWork(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	for _, tool := range []string{"search", "list_tags", "list_suggestions"} {
		out, code := r.call(t, tool, map[string]any{"query": "-kind:image"})
		if code != "" || out["total"] != 0.0 || fmt.Sprint(out["noMinus"]) != "[-kind:image]" {
			t.Errorf("%s: %q %v", tool, code, out)
		}
	}
}

// A site or a sequence only files the assistant may not see have is
// unknown to it, as one no file has: never-sent by folder (c.png), by tag
// (b.png) or marked NSFW (d.png). The owner is told as it is.
func TestASiteOrSequenceSeenOnlyInHiddenFilesIsUnknown(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	r.scan(t, r.root, "a.png", "b.png", "d.png")
	r.k.ShowNsfw(false)
	nsfw, err := r.k.Lib.NsfwTag(tctx)
	must(t, err)
	must(t, r.k.Lib.SetState(tctx, 0, []c.FileID{r.ids["d.png"]}, nsfw, c.TagConfirmed))
	for file, site := range map[string]string{"a.png": "pixiv", "b.png": "artstation", "c.png": "deviantart", "d.png": "danbooru"} {
		src, err := r.k.Lib.PutSource(tctx, c.Source{Site: site, PostURL: "https://" + site + "/post/" + file})
		must(t, err)
		must(t, r.k.Lib.LinkSource(tctx, r.ids[file], src))
	}
	_, err = r.k.Lib.MakeSequence(tctx, 0, c.Sequence{
		UID: "uid-knight", Name: "knight", State: c.SequenceConfirmed, FoundBy: c.FoundByOwner,
		Steps: []c.SequenceStep{{File: r.ids["b.png"]}, {File: r.ids["c.png"]}, {File: r.ids["d.png"]}},
	})
	must(t, err)
	files, err := r.k.Lib.Files(tctx, []c.FileID{r.ids["c.png"]})
	must(t, err)
	_, err = r.k.Lib.CreateBatch(tctx, c.Batch{Dir: files[0].Dir, Label: "secret refs", StartedAt: time.Now()}, []c.FileID{files[0].ID})
	must(t, err)
	for _, query := range []string{"site:artstation", "site:deviantart", "site:danbooru", `sequence:"knight"`, `batch:"secret refs"`} {
		out, code := r.call(t, "search", map[string]any{"query": query})
		if code != "" || (out["unknownSites"] == nil && out["unknownSequences"] == nil && out["unknownBatches"] == nil) || out["total"] != 0.0 {
			t.Errorf("search %s: %q %v; only hidden files have it, so it is unknown", query, code, out)
		}
	}
	if out, _ := r.call(t, "search", map[string]any{"query": "site:pixiv"}); out["total"] != 1.0 || out["unknownSites"] != nil {
		t.Errorf("site:pixiv, which a.png has: %v", out)
	}
	cl := NewCommandLine(r.k)
	for _, query := range []string{"site:deviantart", `sequence:"knight"`, `batch:"secret refs"`} {
		hits := runCmd[mcp.SearchAnswer](t, cl, instance.Request{Command: instance.CmdFind, Query: query})
		if len(hits.UnknownSites)+len(hits.UnknownSequences)+len(hits.UnknownBatches) != 0 {
			t.Errorf("the owner's %s: %+v; it is there", query, hits)
		}
	}
}
