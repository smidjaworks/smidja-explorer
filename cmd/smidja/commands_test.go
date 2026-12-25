package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/capabilities"
	"reflib/internal/instance"
	"reflib/internal/shape"
	"reflib/internal/testkit"
)

// fakeCommands is an app that answers one command with reply and hands
// the request it got to the test.
func fakeCommands(t *testing.T, reply shape.Reply) (reach, chan instance.Request) {
	t.Helper()
	got := make(chan instance.Request, 1)
	dial := func(string) (io.ReadWriteCloser, error) {
		smidja, app := net.Pipe()
		go func() {
			defer app.Close()
			r := bufio.NewReader(app)
			var h instance.Hello
			if instance.ReadLine(r, &h) != nil || h.Mode != instance.ModeCLI {
				return
			}
			if instance.WriteLine(app, instance.Answer{OK: true}) != nil {
				return
			}
			var req instance.Request
			if json.NewDecoder(r).Decode(&req) != nil {
				return
			}
			got <- req
			_ = instance.WriteLine(app, reply)
		}()
		return smidja, nil
	}
	return reach{dataDir: func() (string, error) { return t.TempDir(), nil }, dial: dial, start: func() error { return nil }}, got
}

// cliRun runs smidja with args against an app answering reply.
func cliRun(t *testing.T, reply shape.Reply, stdin string, args ...string) (int, string, string, instance.Request) {
	t.Helper()
	r, got := fakeCommands(t, reply)
	var out, errs bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errs, r)
	var req instance.Request
	select {
	case req = <-got:
	default:
	}
	return code, out.String(), errs.String(), req
}

var sample = shape.File{
	Ref: 7, Path: "Refs/cats/a.png", Name: "a.png", Folder: "Refs/cats", FullPath: `C:\Refs\cats\a.png`,
	Kind: "image", Size: 1234, Added: "2026-12-01T10:00:00Z", Modified: "2026-12-01T10:00:00Z", Tags: []string{"cat", "sketch"},
}

func TestLsAsksForTheFolderBelowAndPrintsPathsWithTags(t *testing.T) {
	t.Parallel()
	listing := shape.Listing{Folder: shape.Folder{Path: "Refs"}, Below: true, Folders: []shape.Folder{}, Files: []shape.File{sample}}
	code, out, errs, req := cliRun(t, shape.Reply{Shape: shape.Version, Data: listing}, "", "ls", "somewhere", "-r", "--tags")
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if want, _ := filepath.Abs("somewhere"); req.Command != instance.CmdList || req.Path != want || !req.Below {
		t.Fatalf("request %+v", req)
	}
	if want := sample.FullPath + "\tcat, sketch\n"; out != want {
		t.Fatalf("printed %q, want %q", out, want)
	}
}

func TestJSONPrintsTheReplyAsItCame(t *testing.T) {
	t.Parallel()
	code, out, _, _ := cliRun(t, shape.Reply{Shape: shape.Version, Data: shape.Hits{Total: 1, Files: []shape.File{sample}}}, "", "find", "cat", "-sketch", "--json")
	if code != exitOK {
		t.Fatalf("exit %d", code)
	}
	var back struct {
		Shape int        `json:"shape"`
		Data  shape.Hits `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &back); err != nil || back.Shape != shape.Version || back.Data.Files[0].FullPath != sample.FullPath {
		t.Fatalf("printed %q: %v", out, err)
	}
}

func TestFindKeepsALeftOutTermAsAWord(t *testing.T) {
	t.Parallel()
	_, _, _, req := cliRun(t, shape.Reply{Shape: shape.Version, Data: shape.Hits{}}, "", "find", "cat", "-tag:sketch", "--sort", "name")
	if req.Query != "cat -tag:sketch" || req.Sort != "name" {
		t.Fatalf("request %+v", req)
	}
}

func TestTagAddReadsFilesFromStandardInput(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	stdin := "C:\\Refs\\a.png\tcat\n\nC:\\Refs\\b.png\n"
	code, out, errs, req := cliRun(t, shape.Reply{Shape: shape.Version, Data: shape.Write{Files: 2, Tags: []string{"cat"}, Changed: 2}}, stdin, "tag", "add", "cat", "-")
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if req.Command != instance.CmdTagAdd || req.Tag != "cat" || len(req.Files) != 2 || req.Files[0] != `C:\Refs\a.png` {
		t.Fatalf("request %+v", req)
	}
	if !strings.Contains(out, "cat: added to 2 files, 2 changed") {
		t.Fatalf("printed %q", out)
	}
}

func TestAFileOfDigitsAloneIsARef(t *testing.T) {
	t.Parallel()
	code, _, errs, req := cliRun(t, shape.Reply{Shape: shape.Version, Data: shape.Write{Files: 2, Tags: []string{"cat"}, Changed: 2}}, "", "tag", "add", "cat", "42", "./42")
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if len(req.Files) != 2 || req.Files[0] != "42" || !filepath.IsAbs(req.Files[1]) {
		t.Fatalf("files %q: want the ref 42, then a full path", req.Files)
	}
}

func TestARefusalGivesItsExitCode(t *testing.T) {
	t.Parallel()
	for code, e := range map[int]*shape.Error{
		exitNotFound:    {Code: shape.CodeUnknownTag, Message: "no tag of that name", Name: "dogs", Closest: []string{"dog"}},
		exitUsage:       {Code: shape.CodeInvalid, Message: "sort by"},
		exitUnavailable: {Code: shape.CodeUnavailable, Message: "no image model"},
		exitFailed:      {Code: shape.CodeInternal, Message: "internal"},
	} {
		got, out, errs, _ := cliRun(t, shape.Reply{Shape: shape.Version, Error: e}, "", "tag", "rm", "dogs", "a.png")
		if got != code || out != "" || !strings.Contains(errs, e.Message) {
			t.Errorf("%s: exit %d, out %q, errs %q; want exit %d", e.Code, got, out, errs, code)
		}
	}
}

func TestAnAnswerInAnotherShapeIsRefused(t *testing.T) {
	t.Parallel()
	code, _, errs, _ := cliRun(t, shape.Reply{Shape: shape.Version + 1, Data: shape.Status{}}, "", "status")
	if code != exitFailed || !strings.Contains(errs, "shape") {
		t.Fatalf("exit %d: %s", code, errs)
	}
}

func TestHelpListsEveryCommand(t *testing.T) {
	t.Parallel()
	var out, errs bytes.Buffer
	if code := run([]string{"help"}, strings.NewReader(""), &out, &errs, reach{}); code != exitOK {
		t.Fatalf("exit %d", code)
	}
	for _, name := range []string{"ls", "find", "info", "tags", "similar", "tag add", "tag rm", "status", "mcp", "--json"} {
		if !strings.Contains(out.String(), "smidja "+name) && !strings.Contains(out.String(), name) {
			t.Errorf("help lacks %s", name)
		}
	}
}

func TestFindOfATagTheLibraryLacksSaysSo(t *testing.T) {
	t.Parallel()
	code, out, errs, _ := cliRun(t, shape.Reply{Shape: shape.Version, Data: shape.Hits{Files: []shape.File{}, Unknown: shape.Unknown{UnknownTags: []string{"dogs"}}}}, "", "find", "tag:dogs")
	if code != exitNotFound || out != "" || !strings.Contains(errs, "dogs") {
		t.Fatalf("exit %d, out %q, errs %q", code, out, errs)
	}
}

func TestFindWithAValueThatCannotBeReadIsWrongUse(t *testing.T) {
	t.Parallel()
	code, out, errs, _ := cliRun(t, shape.Reply{Shape: shape.Version, Data: shape.Hits{Files: []shape.File{}, Unknown: shape.Unknown{UnknownKinds: []string{"picture"}}}}, "", "find", "kind:picture")
	if code != exitUsage || out != "" || !strings.Contains(errs, "picture") {
		t.Fatalf("exit %d, out %q, errs %q", code, out, errs)
	}
}

// With --json a search that names what the library lacks, or what cannot be
// read, ends with the code it has without.
func TestFindWithJSONGivesTheSameExitCode(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		unknown shape.Unknown
		code    int
	}{
		"dogs":        {shape.Unknown{UnknownTags: []string{"dogs"}}, exitNotFound},
		"picture":     {shape.Unknown{UnknownKinds: []string{"picture"}}, exitUsage},
		"-site:pixiv": {shape.Unknown{NoMinus: []string{"-site:pixiv"}}, exitUsage},
	} {
		reply := shape.Reply{Shape: shape.Version, Data: shape.Hits{Files: []shape.File{}, Unknown: tc.unknown}}
		for _, args := range [][]string{{"find", "x"}, {"find", "x", "--json"}} {
			code, out, errs, _ := cliRun(t, reply, "", args...)
			if code != tc.code || !strings.Contains(errs, name) || (out != "") != (len(args) == 3) {
				t.Errorf("%s, %v: exit %d, out %q, errs %q; want exit %d", name, args, code, out, errs, tc.code)
			}
		}
	}
}

// A phrase and a name with a space, which a shell hands on without their
// quotes, are searched as one.
func TestFindKeepsAPhraseTogether(t *testing.T) {
	t.Parallel()
	_, _, _, req := cliRun(t, shape.Reply{Shape: shape.Version, Data: shape.Hits{}}, "", "find", "red cloak", "-tag:rim light", "armor")
	if want := `"red cloak" -tag:"rim light" armor`; req.Query != want {
		t.Errorf("searched %q, want %q", req.Query, want)
	}
}

// What smidja ls prints can be piped into a write: its folders, which end
// in a separator, are no files of it.
func TestAWritePassesOverTheFoldersLsPrints(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	folder, file := filepath.Join(root, "sub"), filepath.Join(root, "a.png")
	listing := shape.Listing{Folders: []shape.Folder{{Name: "sub", FullPath: folder}}, Files: []shape.File{{Name: "a.png", FullPath: file}}}
	_, printed, _, _ := cliRun(t, shape.Reply{Shape: shape.Version, Data: listing}, "", "ls", root)
	if !strings.Contains(printed, folder) {
		t.Fatalf("ls printed %q", printed)
	}
	code, _, errs, req := cliRun(t, shape.Reply{Shape: shape.Version, Data: shape.Write{Files: 1, Tags: []string{"cat"}, Changed: 1}}, printed, "tag", "add", "cat", "-")
	if code != exitOK || len(req.Files) != 1 || req.Files[0] != file {
		t.Errorf("exit %d: %s, files %q; want %s alone", code, errs, req.Files, file)
	}
}

// smidja's commands are exactly those capabilities.json gives smidja, and smidja help
// lists each with its line from the file.
func TestTheCommandsAreThoseTheCapabilitiesGiveCLI(t *testing.T) {
	t.Parallel()
	help := usage()
	for _, cmd := range commands {
		c, ok := capabilities.Named(capabilities.CLI, cmd.name)
		if !ok {
			t.Errorf("smidja %s is not declared for smidja in capabilities.json", cmd.name)
			continue
		}
		if !strings.Contains(help, c.About) {
			t.Errorf("smidja help lacks the line of %s", cmd.name)
		}
	}
	for _, c := range capabilities.For(capabilities.CLI) {
		name := c.Surfaces[capabilities.CLI]
		if _, _, ok := commandOf(strings.Fields(name)); !ok {
			t.Errorf("capabilities.json gives smidja %q (%s), which is no command", name, c.Name)
		}
	}
}

// A word of digits alone that names a file here too is refused: it could
// be the ref or the file.
func TestADigitsWordThatIsAFileHereIsRefused(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("2024", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"info", "2024"}, {"tag", "add", "cat", "2024"}} {
		code, _, errs, req := cliRun(t, shape.Reply{Shape: shape.Version, Data: shape.Write{}}, "", args...)
		if code != exitUsage || !strings.Contains(errs, "./2024") || req.Command != "" {
			t.Errorf("%v: exit %d, %q, sent %+v", args, code, errs, req)
		}
	}
	code, _, errs, req := cliRun(t, shape.Reply{Shape: shape.Version, Data: shape.Write{Files: 1, Tags: []string{"cat"}, Changed: 1}}, "", "tag", "add", "cat", "./2024", "42")
	if code != exitOK || len(req.Files) != 2 || !filepath.IsAbs(req.Files[0]) || req.Files[1] != "42" {
		t.Fatalf("exit %d: %s, files %q", code, errs, req.Files)
	}
}

// The later commands send what they were given: several tags split by
// commas, a page of find, a rejection, a collection.
func TestTheLaterCommandsSendWhatTheyWereGiven(t *testing.T) {
	t.Parallel()
	write := shape.Reply{Shape: shape.Version, Data: shape.Write{Files: 1, Tags: []string{"cat", "sketch"}, Changed: 1}}
	code, out, _, req := cliRun(t, write, "", "tag", "add", "cat, sketch", "./a.png")
	if code != exitOK || fmt.Sprint(req.Tags) != "[cat sketch]" || !strings.Contains(out, "1 changed") {
		t.Errorf("tag add cat,sketch: exit %d, %q, %+v", code, out, req)
	}
	_, _, _, req = cliRun(t, shape.Reply{Shape: shape.Version, Data: shape.Hits{}}, "", "find", "cat", "-n", "10", "--offset", "20", "--collection", "Coats")
	if req.Limit != 10 || req.Offset != 20 || req.Collection != "Coats" || req.Query != "cat" {
		t.Errorf("find with a page: %+v", req)
	}
	code, out, _, req = cliRun(t, write, "", "answer", "cat", "./a.png", "--reject")
	if code != exitOK || !req.Reject || req.Tag != "cat" || !strings.Contains(out, "rejected") {
		t.Errorf("answer --reject: exit %d, %q, %+v", code, out, req)
	}
	cw := shape.Reply{Shape: shape.Version, Data: shape.CollectionWrite{Files: 1, Collection: "Coats", Changed: 1}}
	code, out, _, req = cliRun(t, cw, "", "collection", "add", "Coats", "./a.png")
	if code != exitOK || req.Collection != "Coats" || len(req.Files) != 1 || !strings.Contains(out, "Coats") {
		t.Errorf("collection add: exit %d, %q, %+v", code, out, req)
	}
	if code, _, _, _ := cliRun(t, write, "", "find", "cat", "-n", "0"); code != exitUsage {
		t.Errorf("find -n 0: exit %d", code)
	}
}

// A describe line of a role no model holds names the role.
func TestStatusNamesTheRoleOfALineWithNoModel(t *testing.T) {
	t.Parallel()
	st := shape.Status{Jobs: []shape.Job{
		{Kind: "describe", Model: "pixai", State: "idle"},
		{Kind: "describe", Role: "tagger", State: "idle", Reason: "not_in_use"},
	}}
	code, out, _, _ := cliRun(t, shape.Reply{Shape: shape.Version, Data: st}, "", "status")
	if code != exitOK || !strings.Contains(out, "describe pixai\t") || !strings.Contains(out, "describe tagger\tidle not_in_use") {
		t.Errorf("exit %d:\n%s", code, out)
	}
}
