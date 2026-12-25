package app

import (
	"bufio"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/capabilities"
	"reflib/internal/conv"
	"reflib/internal/instance"
	"reflib/internal/mcp"
	"reflib/internal/shape"

	c "reflib/internal/contracts"
)

// The command line is the owner at a terminal: the assistant rig's
// never-send folder and tag are there for it, files are named by their
// full paths, and the access level does not concern it.

func runCmd[T any](t *testing.T, cl *CommandLine, req instance.Request) T {
	t.Helper()
	got, err := cl.Run(tctx, req)
	if err != nil {
		t.Fatalf("%s: %v", req.Command, err)
	}
	out, ok := got.(T)
	if !ok {
		t.Fatalf("%s answered %T", req.Command, got)
	}
	return out
}

func fullPaths(files []shape.File) []string {
	out := make([]string, len(files))
	for i, f := range files {
		out[i] = f.FullPath
	}
	return out
}

func TestLsBelowMatchesWhatTheBrowserShows(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	must(t, NewAssistantService(r.k).SetAccess(mcp.AccessOff))
	cl := NewCommandLine(r.k)
	l := runCmd[shape.Listing](t, cl, instance.Request{Command: instance.CmdList, Path: r.root, Below: true})
	lib := NewLibraryService(r.k)
	res, err := lib.Query(tctx, api.Filter{Dirs: []int64{int64(r.dirID(t, r.root))}, Recursive: true, Order: browse.OrderOut(c.DefaultOrder)})
	must(t, err)
	rows, err := lib.Rows(res.IDs)
	must(t, err)
	if len(rows) != 3 || len(l.Files) != len(rows) {
		t.Fatalf("ls -r gave %v; the browser %d files", fullPaths(l.Files), len(rows))
	}
	vocab, err := r.k.Vocabulary(tctx)
	must(t, err)
	for i, row := range rows {
		f := l.Files[i]
		names := []string{}
		for _, id := range row.Tags {
			names = append(names, vocab[c.TagID(id)].Name)
		}
		if f.Ref != row.ID || fmt.Sprint(f.Tags) != fmt.Sprint(names) || !filepath.IsAbs(f.FullPath) {
			t.Errorf("file %d: ls %+v, browser %d %v", i, f, row.ID, names)
		}
	}
}

func TestLsOfAFolderListsItsSubfoldersAndRefusesOneOutsideTheLibrary(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	cl := NewCommandLine(r.k)
	l := runCmd[shape.Listing](t, cl, instance.Request{Command: instance.CmdList, Path: r.root, Sort: "name"})
	if len(l.Folders) != 1 || l.Folders[0].Name != "private" || fmt.Sprint(fullPaths(l.Files)) != fmt.Sprint([]string{
		filepath.Join(r.root, "a.png"), filepath.Join(r.root, "b.png"),
	}) {
		t.Fatalf("ls: %+v", l)
	}
	if _, err := cl.Run(tctx, instance.Request{Command: instance.CmdList, Path: filepath.Dir(r.root)}); mcp.ErrorOf(err).Code != mcp.CodeNotFound {
		t.Fatalf("a folder outside the library: %v", err)
	}
	if _, err := cl.Run(tctx, instance.Request{Command: instance.CmdList, Path: r.root, Sort: "colour"}); mcp.ErrorOf(err).Code != mcp.CodeInvalid {
		t.Fatalf("an unknown order: %v", err)
	}
}

func TestTheCommandLineSeesWhatIsNeverSentAndTagsAsTheOwner(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	must(t, NewAssistantService(r.k).SetAccess(mcp.AccessRead))
	cl := NewCommandLine(r.k)
	hits := runCmd[mcp.SearchAnswer](t, cl, instance.Request{Command: instance.CmdFind, Query: "tag:secret"})
	if len(hits.Files) != 1 || hits.Files[0].FullPath != filepath.Join(r.root, "b.png") {
		t.Fatalf("find tag:secret: %+v", hits)
	}
	c := filepath.Join(r.root, "private", "c.png")
	w := runCmd[mcp.WriteAnswer](t, cl, instance.Request{Command: instance.CmdTagAdd, Tag: "secret", Files: []string{c}})
	if w.Files != 1 {
		t.Fatalf("tag add: %+v", w)
	}
	hist, err := newUndo(r.k).History(10)
	if err != nil || hist.Undo.Args[StepBy] != "" {
		t.Fatalf("the step is the owner's: %+v, %v", hist.Undo, err)
	}
	d := runCmd[mcp.FileAnswer](t, cl, instance.Request{Command: instance.CmdInfo, Path: c})
	if fmt.Sprint(d.File.Tags) != "[dog secret]" {
		t.Fatalf("info: %+v", d.File)
	}
	runCmd[mcp.WriteAnswer](t, cl, instance.Request{Command: instance.CmdTagRm, Tag: "secret", Files: []string{c}})
	tf := runCmd[shape.TagFiles](t, cl, instance.Request{Command: instance.CmdTags, Tag: "secret"})
	if tf.Tag.Name != "secret" || len(tf.Files) != 1 {
		t.Fatalf("tags secret: %+v", tf)
	}
	detail, err := NewLibraryService(r.k).Detail(int64(r.ids["c.png"]))
	if err != nil || len(detail.Sent) != 0 {
		t.Fatalf("the command line sends nothing: %+v, %v", detail.Sent, err)
	}
}

func TestAWriteNamesOnlyTagsTheLibraryHas(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	cl := NewCommandLine(r.k)
	_, err := cl.Run(tctx, instance.Request{Command: instance.CmdTagAdd, Tag: "dogs", Files: []string{filepath.Join(r.root, "a.png")}})
	if e := mcp.ErrorOf(err); e.Code != mcp.CodeUnknownTag || !slices.Contains(e.Closest, "dog") {
		t.Fatalf("an unknown tag: %+v", e)
	}
	_, err = cl.Run(tctx, instance.Request{Command: instance.CmdTagAdd, Tag: "dog", Files: []string{filepath.Join(r.root, "nope.png")}})
	if mcp.ErrorOf(err).Code != mcp.CodeNotFound {
		t.Fatalf("a file not in the library: %v", err)
	}
}

func TestStatusGivesTheLibraryAndTheQueue(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	s := runCmd[shape.Status](t, NewCommandLine(r.k), instance.Request{Command: instance.CmdStatus})
	if s.Library.Files != 3 || s.Library.Shape != shape.Version || s.Light == "" || s.PausedKinds == nil {
		t.Fatalf("status: %+v", s)
	}
}

func TestTheCommandLineAnswersOverThePipe(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	srv := mcp.NewServer(NewAssistant(r.k), &calls{}, "test")
	srv.Commands = NewCommandLine(r.k).Serve
	conn := servePipe(t, srv, "cli")
	br := bufio.NewReader(conn)
	must(t, instance.WriteLine(conn, instance.Hello{Mode: instance.ModeCLI}))
	var a instance.Answer
	must(t, instance.ReadLine(br, &a))
	must(t, instance.WriteLine(conn, instance.Request{Command: instance.CmdInfo, Path: filepath.Join(r.root, "a.png")}))
	var reply struct {
		Shape int              `json:"shape"`
		Data  shape.FileDetail `json:"data"`
	}
	must(t, json.NewDecoder(br).Decode(&reply))
	if !a.OK || reply.Shape != shape.Version || reply.Data.File.Path != "Refs/a.png" {
		t.Fatalf("answer %+v, reply %+v", a, reply)
	}
}

// The command line answers exactly the commands capabilities.json gives
// smidja, and refuses another surface's, whatever MCP's access is.
func TestTheCommandLineAnswersOnlyWhatCLIIsGiven(t *testing.T) {
	t.Parallel()
	cmds := []string{
		instance.CmdList, instance.CmdFind, instance.CmdInfo, instance.CmdTags, instance.CmdSimilar,
		instance.CmdTagAdd, instance.CmdTagRm, instance.CmdStatus, instance.CmdRestore,
		instance.CmdAnswer, instance.CmdDescribe, instance.CmdCollections, instance.CmdCollectionAdd,
		instance.CmdExtensions, instance.CmdExtensionsOn, instance.CmdExtensionsOff,
		"extension check", "extension pack", "extension keygen", // smidja's own, never sent to the app
	}
	given := conv.Map(capabilities.For(capabilities.CLI), func(c capabilities.Capability) string { return c.Surfaces[capabilities.CLI] })
	slices.Sort(cmds)
	slices.Sort(given)
	if !slices.Equal(cmds, given) {
		t.Fatalf("the commands %v, capabilities.json gives smidja %v", cmds, given)
	}
	r := newAssistantRig(t)
	must(t, NewAssistantService(r.k).SetAccess(mcp.AccessOff))
	cl := NewCommandLine(r.k)
	for _, cmd := range []string{"get_thumbnail", "answer_suggestions", "list_collections", "trash", ""} {
		if _, err := cl.Run(tctx, instance.Request{Command: cmd}); mcp.ErrorOf(err).Code != mcp.CodeInvalid {
			t.Errorf("%q: %v", cmd, err)
		}
	}
	s := runCmd[shape.Status](t, cl, instance.Request{Command: instance.CmdStatus})
	w := runCmd[mcp.WriteAnswer](t, cl, instance.Request{Command: instance.CmdTagAdd, Tag: "dog", Files: []string{filepath.Join(r.root, "a.png")}})
	if s.Library.Files == 0 || w.Files != 1 {
		t.Fatalf("with MCP off: status %+v, tag add %+v", s, w)
	}
}

// The command line lists as many files as -n asks for, above an assistant's
// page of 100.
func TestTheCommandLineHasNoMostOfAPage(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	names := []string{"a.png", "b.png"}
	for i := range mcp.PageMax + 10 {
		names = append(names, fmt.Sprintf("more-%03d.png", i))
	}
	r.scan(t, r.root, names...)
	for _, name := range names {
		must(t, r.k.Lib.SetPalette(tctx, r.ids[name], c.Palette{
			Version: 1, Swatches: []c.Swatch{{Lab: c.Lab{L: 600, A: 200, B: 100}, Share: 1000}},
		}))
	}
	cl := NewCommandLine(r.k)
	want := mcp.PageMax + 5
	hits := runCmd[mcp.SearchAnswer](t, cl, instance.Request{Command: instance.CmdFind, Limit: want})
	if len(hits.Files) != want {
		t.Errorf("find -n %d lists %d", want, len(hits.Files))
	}
	ask := instance.Request{Command: instance.CmdSimilar, Path: filepath.Join(r.root, "a.png"), By: "palette", Limit: want}
	if s := runCmd[mcp.SimilarAnswer](t, cl, ask); len(s.Files) != want {
		t.Errorf("similar -n %d lists %d", want, len(s.Files))
	}
	got, err := NewAssistant(r.k).Search(tctx, mcp.SearchArgs{Limit: want})
	if err != nil || len(got.Files) != mcp.PageMax {
		t.Errorf("an assistant's page: %d files, %v", len(got.Files), err)
	}
}

// dirID is the folder of a path.
func (r *assistantRig) dirID(t *testing.T, path string) c.DirID {
	t.Helper()
	d, err := r.k.Lib.DirByPath(tctx, path)
	must(t, err)
	return d.ID
}

// The commands that came after the first set: several tags in one write,
// a page of find, the tags of one kind, an answer, and the collections.
func TestTheLaterCommandsAnswer(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	cl := NewCommandLine(r.k)
	a, b := filepath.Join(r.root, "a.png"), filepath.Join(r.root, "b.png")
	w := runCmd[mcp.WriteAnswer](t, cl, instance.Request{Command: instance.CmdTagAdd, Tags: []string{"dog", "secret"}, Files: []string{a}})
	if fmt.Sprint(w.Tags) != "[dog secret]" || w.Changed != 1 {
		t.Errorf("tag add of two tags: %+v", w)
	}
	hits := runCmd[mcp.SearchAnswer](t, cl, instance.Request{Command: instance.CmdFind, Limit: 1, Offset: 1})
	if hits.Total != 3 || len(hits.Files) != 1 || hits.Offset != 1 {
		t.Errorf("find -n 1 --offset 1: %+v", hits)
	}
	tags := runCmd[mcp.TagPage](t, cl, instance.Request{Command: instance.CmdTags, Kind: "artist"})
	if len(tags.Tags) != 0 {
		t.Errorf("tags --kind artist: %+v", tags)
	}
	w = runCmd[mcp.WriteAnswer](t, cl, instance.Request{Command: instance.CmdAnswer, Tag: "cat", Files: []string{b}, Reject: true})
	if w.Changed != 0 {
		t.Errorf("rejecting what b.png lacks: %+v", w)
	}
	cw := runCmd[shape.CollectionWrite](t, cl, instance.Request{Command: instance.CmdCollectionAdd, Collection: "favourites", Files: []string{a, b}})
	if cw.Changed != 2 || cw.Collection != "Favourites" {
		t.Errorf("collection add: %+v", cw)
	}
	in := runCmd[mcp.SearchAnswer](t, cl, instance.Request{Command: instance.CmdCollections, Collection: "Favourites"})
	if in.Total != 2 {
		t.Errorf("collections Favourites: %+v; the owner sees b.png too", in)
	}
}
