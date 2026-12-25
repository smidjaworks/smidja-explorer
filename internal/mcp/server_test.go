package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"reflib/internal/capabilities"
	"reflib/internal/contracts"
	"reflib/internal/instance"
	"reflib/internal/search"
)

// fakeLib answers every tool with a little, and records what the server
// asked of it.
type fakeLib struct {
	mu     sync.Mutex
	access Access
	sent   map[int64][]string
	client string // the client the last write named
	added  [][]string
}

func (f *fakeLib) Access(context.Context) (Access, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.access, nil
}

func (f *fakeLib) setAccess(a Access) {
	f.mu.Lock()
	f.access = a
	f.mu.Unlock()
}

var refA = FileRef{Ref: 7, Path: "Refs/a.png", Name: "a.png", Folder: "Refs", Kind: "image", Tags: []string{"cat"}}

func (f *fakeLib) Info(context.Context) (LibraryInfo, error) {
	return LibraryInfo{App: "smidja-explorer", Folders: []FolderCount{{Name: "Refs", Files: 1}}}, nil
}

func (f *fakeLib) Search(context.Context, SearchArgs) (SearchAnswer, error) {
	return SearchAnswer{Total: 1, Files: []FileRef{refA}}, nil
}

func (f *fakeLib) File(_ context.Context, a FileArgs) (FileAnswer, error) {
	if a.File != refA.Path {
		return FileAnswer{}, NotFound(a.File)
	}
	out := FileAnswer{File: refA, Tags: []FileTag{{Name: "cat", Kind: "general", By: "hand"}}}
	if slices.Contains(a.Parts, PartGroup) {
		out.Named = []int64{8, 9}
	}
	return out, nil
}

func (f *fakeLib) Thumbnail(context.Context, ThumbnailArgs) (Picture, error) {
	return Picture{File: refA, MIME: "image/webp", Data: []byte("RIFF")}, nil
}

func (f *fakeLib) Tags(context.Context, ListTagsArgs) (TagPage, error) {
	return TagPage{Total: 1, Tags: []TagInfo{{Name: "cat", Kind: "general", Uses: 1}}}, nil
}

func (f *fakeLib) Tag(context.Context, TagArgs) (TagAnswer, error) { return TagAnswer{}, nil }

func (f *fakeLib) Similar(context.Context, SimilarArgs) (SimilarAnswer, error) {
	return SimilarAnswer{By: "look"}, nil
}

func (f *fakeLib) Suggestions(context.Context, SuggestionArgs) (SuggestionPage, error) {
	return SuggestionPage{}, nil
}

func (f *fakeLib) AddTags(ctx context.Context, a TagWriteArgs) (WriteAnswer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if slices.Contains(a.Tags, "kitty") {
		return WriteAnswer{}, &Error{Code: CodeUnknownTag, Message: "no tag of that name", Name: "kitty", Closest: []string{"cat"}}
	}
	f.client, f.added = contracts.MCPClientOf(ctx), append(f.added, a.Tags)
	return WriteAnswer{Files: len(a.Files), Tags: a.Tags, Changed: len(a.Files)}, nil
}

func (f *fakeLib) RemoveTags(context.Context, TagWriteArgs) (WriteAnswer, error) {
	return WriteAnswer{}, nil
}

func (f *fakeLib) AnswerSuggestions(context.Context, AnswerArgs) (WriteAnswer, error) {
	return WriteAnswer{}, nil
}

func (f *fakeLib) RequestDescription(context.Context, DescribeArgs) (DescribeAnswer, error) {
	return DescribeAnswer{}, nil
}

func (f *fakeLib) Status(context.Context) (StatusAnswer, error) { return StatusAnswer{}, nil }

func (f *fakeLib) Collections(context.Context) (Collections, error) { return Collections{}, nil }

func (f *fakeLib) AddToCollection(context.Context, CollectionArgs) (CollectionOut, error) {
	return CollectionOut{}, nil
}

func (f *fakeLib) RecordSent(_ context.Context, client string, files []int64, what []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, id := range files {
		f.sent[id] = append(f.sent[id], client+":"+strings.Join(what, ","))
	}
	return nil
}

// The other files an answer names, a file's group and the steps of its
// sequence, go into their own sent lists, by name only; their refs are not
// in the answer.
func TestTheOtherFilesAnAnswerNamesAreRecorded(t *testing.T) {
	srv, lib, calls := newTestServer(AccessRead)
	cs, _ := dial(t, srv, "test")
	res := call(t, cs, "get_file", map[string]any{"file": "Refs/a.png", "parts": []string{"group"}})
	if text, ok := res.Content[0].(*sdk.TextContent); !ok || strings.Contains(strings.ToLower(text.Text), "named") {
		t.Errorf("the answer: %#v", res.Content[0])
	}
	lib.mu.Lock()
	defer lib.mu.Unlock()
	for id, want := range map[int64]string{7: "test:facts,group", 8: "test:facts", 9: "test:facts"} {
		if !slices.Equal(lib.sent[id], []string{want}) {
			t.Errorf("file %d: %v, want %s", id, lib.sent[id], want)
		}
	}
	if got := calls.all(); len(got) != 1 || got[0].Files != 1 {
		t.Errorf("the call is about the one file: %+v", got)
	}
}

// memLog keeps the calls.
type memLog struct {
	mu    sync.Mutex
	calls []Call
}

func (m *memLog) Write(c Call) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = append(m.calls, c)
	return nil
}

func (m *memLog) all() []Call {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.calls)
}

// dial connects a client named name the way smidja does: a hello, the app's
// answer, then MCP over the same connection.
func dial(t *testing.T, srv *Server, name string) (*sdk.ClientSession, instance.Answer) {
	t.Helper()
	return dialWith(t, srv, name, nil)
}

// dialWith is dial with the client's options.
func dialWith(t *testing.T, srv *Server, name string, opts *sdk.ClientOptions) (*sdk.ClientSession, instance.Answer) {
	t.Helper()
	client, server := net.Pipe()
	go srv.handle(context.Background(), server)
	if err := instance.WriteLine(client, instance.Hello{Mode: instance.ModeMCP, Client: name}); err != nil {
		t.Fatal(err)
	}
	r := bufio.NewReader(client)
	var ans instance.Answer
	if err := instance.ReadLine(r, &ans); err != nil {
		t.Fatal(err)
	}
	if !ans.OK {
		_ = client.Close()
		return nil, ans
	}
	c := sdk.NewClient(&sdk.Implementation{Name: name, Version: "1"}, opts)
	cs, err := c.Connect(context.Background(), &sdk.IOTransport{Reader: io.NopCloser(r), Writer: client}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs, ans
}

func newTestServer(level string) (*Server, *fakeLib, *memLog) {
	lib := &fakeLib{access: Access{Level: level}, sent: map[int64][]string{}}
	calls := &memLog{}
	srv := NewServer(lib, calls, "test")
	return srv, lib, calls
}

// call runs a tool and returns its result.
func call(t *testing.T, cs *sdk.ClientSession, name string, args any) *sdk.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return res
}

// refusal is the code of a tool's refusal, "" when it answered.
func refusal(res *sdk.CallToolResult) string {
	if !res.IsError || len(res.Content) == 0 {
		return ""
	}
	text, _ := res.Content[0].(*sdk.TextContent)
	var e Error
	if text == nil || json.Unmarshal([]byte(text.Text), &e) != nil {
		return "unreadable"
	}
	return e.Code
}

// While access is off the session is refused before MCP starts, the app
// hears who tried, and the call log keeps the attempt.
func TestOffRefusesTheSession(t *testing.T) {
	srv, _, calls := newTestServer(AccessOff)
	var who string
	srv.Refused = func(client string, _ time.Time) { who = client }
	_, ans := dial(t, srv, "Claude Desktop")
	if ans.OK || ans.Code != CodeOff {
		t.Fatalf("answer while off: %+v", ans)
	}
	if who != "Claude Desktop" {
		t.Errorf("the attempt named %q", who)
	}
	if got := calls.all(); len(got) != 1 || got[0].Result != CodeOff {
		t.Errorf("the call log: %+v", got)
	}
}

// Exactly the fifteen tools, each marked as reading or writing.
func TestTheToolsAreTheFifteen(t *testing.T) {
	srv, _, _ := newTestServer(AccessTag)
	cs, _ := dial(t, srv, "test")
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
		want := !slices.ContainsFunc(Tools, func(x Tool) bool { return x.Name == tool.Name && x.Write })
		if tool.Annotations == nil || tool.Annotations.ReadOnlyHint != want {
			t.Errorf("%s: read-only hint %v", tool.Name, tool.Annotations)
		}
	}
	slices.Sort(names)
	want := []string{
		"add_tags", "add_to_collection", "answer_suggestions", "find_similar", "get_file", "get_status", "get_tag", "get_thumbnail",
		"library_info", "list_collections", "list_suggestions", "list_tags", "remove_tags", "request_description", "search",
	}
	if !slices.Equal(names, want) {
		t.Errorf("tools: %v", names)
	}
}

// Read only refuses the writes; a tool switched off is refused; access
// changed while connected counts at the next call.
func TestAccessIsCheckedAtEveryCall(t *testing.T) {
	srv, lib, calls := newTestServer(AccessRead)
	cs, _ := dial(t, srv, "test")
	args := map[string]any{"files": []string{"Refs/a.png"}, "tags": []string{"cat"}}
	if code := refusal(call(t, cs, "add_tags", args)); code != CodeReadOnly {
		t.Errorf("add_tags while read only: %q", code)
	}
	if code := refusal(call(t, cs, "search", map[string]any{})); code != "" {
		t.Errorf("search while read only: %q", code)
	}
	lib.setAccess(Access{Level: AccessTag, Off: []string{"search"}})
	if code := refusal(call(t, cs, "search", map[string]any{})); code != CodeToolOff {
		t.Errorf("search switched off: %q", code)
	}
	if code := refusal(call(t, cs, "add_tags", args)); code != "" {
		t.Errorf("add_tags allowed: %q", code)
	}
	lib.setAccess(Access{Level: AccessOff})
	if code := refusal(call(t, cs, "library_info", map[string]any{})); code != CodeOff {
		t.Errorf("a call after access went off: %q", code)
	}
	results := []string{}
	for _, c := range calls.all() {
		results = append(results, c.Tool+":"+c.Result)
	}
	want := []string{"add_tags:read_only", "search:ok", "search:tool_off", "add_tags:ok", "library_info:mcp_off"}
	if !slices.Equal(results, want) {
		t.Errorf("the log: %v", results)
	}
}

// Every file an answer names goes into its sent list with the client's
// name and what was sent; a write names its client; a refusal carries
// the closest names.
func TestAnswersAreRecordedAndWritesNamed(t *testing.T) {
	srv, lib, calls := newTestServer(AccessTag)
	cs, _ := dial(t, srv, "Claude Code")
	call(t, cs, "search", map[string]any{"query": "cat"})
	call(t, cs, "get_file", map[string]any{"file": "Refs/a.png", "parts": []string{"tags"}})
	res := call(t, cs, "get_thumbnail", map[string]any{"file": "Refs/a.png"})
	if len(res.Content) == 0 {
		t.Fatal("no picture")
	}
	if img, ok := res.Content[0].(*sdk.ImageContent); !ok || img.MIMEType != "image/webp" {
		t.Errorf("the thumbnail: %#v", res.Content[0])
	}
	want := []string{"Claude Code:facts,tags", "Claude Code:facts,tags", "Claude Code:thumbnail"}
	if !slices.Equal(lib.sent[7], want) {
		t.Errorf("sent list: %v", lib.sent[7])
	}
	if code := refusal(call(t, cs, "get_file", map[string]any{"file": "Refs/hidden.png"})); code != CodeNotFound {
		t.Errorf("a file not there: %q", code)
	}
	call(t, cs, "add_tags", map[string]any{"files": []string{"Refs/a.png"}, "tags": []string{"cat"}})
	if lib.client != "Claude Code" {
		t.Errorf("the write named %q", lib.client)
	}
	res = call(t, cs, "add_tags", map[string]any{"files": []string{"Refs/a.png"}, "tags": []string{"kitty"}})
	text, _ := res.Content[0].(*sdk.TextContent)
	if refusal(res) != CodeUnknownTag || text == nil || !strings.Contains(text.Text, `"closest":["cat"]`) {
		t.Errorf("an unknown tag: %+v", res.Content)
	}
	last := calls.all()[len(calls.all())-1]
	if last.Values["name"] != "kitty" || last.Client != "Claude Code" {
		t.Errorf("the refusal's line: %+v", last)
	}
}

// Every tool has its row in ADR 0028's tables, and every row there is a
// tool.
func TestEveryToolHasItsADRRow(t *testing.T) {
	text, err := os.ReadFile("../../docs/adr/0028-command-line-and-mcp-server.md")
	if err != nil {
		t.Fatal(err)
	}
	rows := regexp.MustCompile("(?m)^\\| `([a-z_]+)` +\\|").FindAllStringSubmatch(string(text), -1)
	var named []string
	for _, r := range rows {
		named = append(named, r[1])
	}
	for _, tool := range Tools {
		if !slices.Contains(named, tool.Name) {
			t.Errorf("%s has no row in ADR 0028", tool.Name)
		}
	}
	for _, name := range named {
		if !slices.ContainsFunc(Tools, func(x Tool) bool { return x.Name == name }) {
			t.Errorf("ADR 0028 lists %s, which is no tool", name)
		}
	}
}

// The tools are exactly the capabilities declared for MCP, each reading
// or writing as declared (capabilities.json).
func TestEveryToolIsDeclaredForMCP(t *testing.T) {
	for _, tool := range Tools {
		c, ok := capabilities.Named(capabilities.MCP, tool.Name)
		if !ok {
			t.Errorf("%s is not declared for mcp in capabilities.json", tool.Name)
			continue
		}
		if c.Writes() != tool.Write {
			t.Errorf("%s: writes %v, declared %s", tool.Name, tool.Write, c.Access)
		}
	}
	for _, c := range capabilities.For(capabilities.MCP) {
		name := c.Surfaces[capabilities.MCP]
		if !slices.ContainsFunc(Tools, func(x Tool) bool { return x.Name == name }) {
			t.Errorf("capabilities.json gives mcp %s (%s), which is no tool", name, c.Name)
		}
	}
}

// The list holds only the tools the owner allows now, and a connected
// client is told to list them again when that changes.
func TestTheListHoldsOnlyTheToolsAllowed(t *testing.T) {
	srv, lib, _ := newTestServer(AccessRead)
	lib.setAccess(Access{Level: AccessRead, Off: []string{"search"}})
	changed := make(chan struct{}, 8)
	cs, _ := dialWith(t, srv, "test", &sdk.ClientOptions{
		ToolListChangedHandler: func(context.Context, *sdk.ToolListChangedRequest) { changed <- struct{}{} },
	})
	count := func() (reads, writes int) {
		res, err := cs.ListTools(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, tool := range res.Tools {
			if tool.Annotations.ReadOnlyHint {
				reads++
			} else {
				writes++
			}
		}
		return reads, writes
	}
	if reads, writes := count(); reads != 9 || writes != 0 {
		t.Errorf("read only without search: %d reads, %d writes", reads, writes)
	}
	lib.setAccess(Access{Level: AccessTag})
	srv.AccessChanged()
	select {
	case <-changed:
	case <-time.After(10 * time.Second):
		t.Fatal("the client was not told")
	}
	if reads, writes := count(); reads != 10 || writes != 5 {
		t.Errorf("read and tag: %d reads, %d writes", reads, writes)
	}
}

// What the tools say of their arguments is what the library takes: every
// kind of tag, and only keys the search line reads.
func TestTheArgumentsAreDescribedAsTheLibraryReadsThem(t *testing.T) {
	kinds, _ := reflect.TypeFor[ListTagsArgs]().FieldByName("Kind")
	_, named, _ := strings.Cut(kinds.Tag.Get("jsonschema"), ": ")
	got := strings.Split(named, ", ")
	var want []string
	for _, k := range contracts.TagKinds {
		want = append(want, string(k))
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("list_tags names the kinds %v, the library has %v", got, want)
	}
	line, _ := reflect.TypeFor[SearchArgs]().FieldByName("Query")
	keys := regexp.MustCompile(`([a-z]+):`).FindAllStringSubmatch(line.Tag.Get("jsonschema"), -1)
	for _, key := range keys[1:] { // the first is "the search line:"
		if p := search.Parse(key[1] + ":1"); len(p.Words) > 0 {
			t.Errorf("search describes %s:, which the search line does not read", key[1])
		}
	}
}
