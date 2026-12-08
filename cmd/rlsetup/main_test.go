package main

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"reflib/internal/instance"
	"reflib/internal/platform/platformtest"
	"reflib/internal/uninstall"
)

// newEnv is the helper on a fake system with its own data folder.
func newEnv(t *testing.T) (env, *platformtest.Fake, *bytes.Buffer) {
	t.Helper()
	plat := platformtest.NewFake()
	data := t.TempDir()
	var out bytes.Buffer
	e := env{
		plat: plat, out: &out, errs: &out, wait: time.Second, poll: time.Millisecond,
		now:     time.Now,
		folders: func() (instance.Folders, error) { return instance.Folders{Data: data, Default: data}, nil },
	}
	sleep = func(time.Duration) {}
	return e, plat, &out
}

// serve answers the data folder's pipe with answer, once; ended is
// called after the answer.
func serve(t *testing.T, e env, answer instance.Answer, ended func()) {
	t.Helper()
	f, _ := e.folders()
	l, err := e.plat.ListenLocal(instance.PipeName(f.Data))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		var h instance.Hello
		if instance.ReadLine(bufio.NewReader(conn), &h) != nil || h.Mode != instance.ModeQuit {
			return
		}
		_ = instance.WriteLine(conn, answer)
		ended()
	}()
}

func TestNotRunning(t *testing.T) {
	e, _, _ := newEnv(t)
	if code := e.run([]string{"running"}); code != exitFailed {
		t.Fatalf("running = %d, want %d", code, exitFailed)
	}
	if code := e.run([]string{"quit"}); code != exitOK {
		t.Fatalf("quit = %d, want %d", code, exitOK)
	}
}

func TestQuitWaitsForTheProcess(t *testing.T) {
	e, plat, out := newEnv(t)
	plat.Running = map[int]bool{4242: true}
	looks := 0
	sleep = func(time.Duration) {
		if looks++; looks == 3 {
			plat.Running = map[int]bool{}
		}
	}
	serve(t, e, instance.Answer{OK: true, PID: 4242}, func() {})
	if code := e.run([]string{"quit"}); code != exitOK {
		t.Fatalf("quit = %d: %s", code, out)
	}
	if looks < 3 {
		t.Fatalf("it did not wait for the process: %d looks", looks)
	}
}

func TestQuitGivesUpOnAProcessThatStays(t *testing.T) {
	e, plat, out := newEnv(t)
	plat.Running = map[int]bool{4242: true}
	start := time.Now()
	e.now = func() time.Time { start = start.Add(time.Second); return start }
	serve(t, e, instance.Answer{OK: true, PID: 4242}, func() {})
	if code := e.run([]string{"quit"}); code != exitFailed {
		t.Fatalf("quit = %d: %s", code, out)
	}
}

func TestQuitRefusedByAnOlderApp(t *testing.T) {
	e, _, out := newEnv(t)
	serve(t, e, instance.Answer{Code: "invalid"}, func() {})
	if code := e.run([]string{"quit"}); code != exitFailed || !strings.Contains(out.String(), "refused") {
		t.Fatalf("quit = %d: %s", code, out)
	}
}

func TestPathAddAndRemoveKeepTheRest(t *testing.T) {
	e, plat, _ := newEnv(t)
	plat.PathOfUser = `%USERPROFILE%\bin;C:\Tools\`
	dir := `C:\Users\me\AppData\Local\Programs\smidja explorer`
	for range 2 {
		if code := e.run([]string{"path", "add", dir}); code != exitOK {
			t.Fatal(code)
		}
	}
	if want := `%USERPROFILE%\bin;C:\Tools\;` + dir; plat.PathOfUser != want {
		t.Fatalf("after add %q, want %q", plat.PathOfUser, want)
	}
	if code := e.run([]string{"path", "remove", strings.ToUpper(dir) + `\`}); code != exitOK {
		t.Fatal(code)
	}
	if want := `%USERPROFILE%\bin;C:\Tools\`; plat.PathOfUser != want {
		t.Fatalf("after remove %q, want %q", plat.PathOfUser, want)
	}
}

func TestPathOnAnEmptyValue(t *testing.T) {
	if got := pathWith("", `C:\a`); got != `C:\a` {
		t.Fatal(got)
	}
	if got := pathWithout(`C:\a`, `c:\A\`); got != "" {
		t.Fatal(got)
	}
}

func TestFoldersWritesBothSections(t *testing.T) {
	e, _, out := newEnv(t)
	f, _ := e.folders()
	if err := os.WriteFile(filepath.Join(f.Data, "thumbs.db"), make([]byte, 3*1024*1024+300*1024), 0o644); err != nil {
		t.Fatal(err)
	}
	program := t.TempDir()
	ini := filepath.Join(t.TempDir(), "folders.ini")
	if code := e.run([]string{"folders", "-program", program, "-lang", "cs", "-out", ini}); code != exitOK {
		t.Fatalf("folders = %d: %s", code, out)
	}
	text, err := os.ReadFile(ini)
	if err != nil {
		t.Fatal(err)
	}
	want := "[data]\npath=" + f.Data + "\nfound=1\nsize=3,3\u00a0MB\n[models]\npath=" + filepath.Join(program, "models") + "\nfound=0\nsize=0 B\n"
	if string(text) != string(utf16File(want)) {
		t.Fatalf("wrote\n%q\nwant\n%q", text, want)
	}
}

func TestRemoveDataTakesTheBootstrapThatNamesIt(t *testing.T) {
	e, _, out := newEnv(t)
	def, chosen := t.TempDir(), filepath.Join(t.TempDir(), "lib")
	if err := os.MkdirAll(chosen, 0o755); err != nil {
		t.Fatal(err)
	}
	e.folders = func() (instance.Folders, error) { return instance.Folders{Data: chosen, Default: def}, nil }
	boot := filepath.Join(def, instance.BootstrapName)
	if err := os.WriteFile(boot, []byte(`{"path":`+strconv.Quote(chosen)+`}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(chosen, "library.db"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := e.run([]string{"remove-data", chosen}); code != exitOK {
		t.Fatalf("remove-data = %d: %s", code, out)
	}
	for _, gone := range []string{boot, chosen, def} {
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Fatalf("%s stayed", gone)
		}
	}
}

func TestFormatSize(t *testing.T) {
	for _, c := range []struct {
		n    int64
		lang string
		want string
	}{{512, "en", "512 B"}, {1024, "en", "1\u00a0KB"}, {4080218931, "en", "3.8\u00a0GB"}, {4080218931, "cs", "3,8\u00a0GB"}} {
		if got := formatSize(c.n, c.lang); got != c.want {
			t.Errorf("formatSize(%d, %s) = %q, want %q", c.n, c.lang, got, c.want)
		}
	}
}

func TestWrongUse(t *testing.T) {
	e, _, _ := newEnv(t)
	for _, args := range [][]string{nil, {"nope"}, {"path", "add"}, {"remove-data"}, {"folders"}, {"result", "-code", "1"}} {
		if code := e.run(args); code != exitUsage {
			t.Errorf("%v = %d, want %d", args, code, exitUsage)
		}
	}
}

func TestTheResultIsWrittenWholeInTheDataFolder(t *testing.T) {
	e, _, out := newEnv(t)
	e.now = func() time.Time { return time.UnixMilli(1700000000000) }
	if code := e.run([]string{"result", "-code", "2", "-version", "1.4.0"}); code != exitOK {
		t.Fatalf("result = %d: %s", code, out)
	}
	f, _ := e.folders()
	text, err := os.ReadFile(filepath.Join(f.Data, uninstall.ResultName))
	if want := `{"code":2,"version":"1.4.0","atMs":1700000000000}`; err != nil || strings.TrimSpace(string(text)) != want {
		t.Errorf("wrote %q, %v", text, err)
	}
	if _, err := os.Stat(filepath.Join(f.Data, uninstall.ResultName+".new")); !os.IsNotExist(err) {
		t.Errorf("the temporary file stayed: %v", err)
	}
}

func TestTheResultIsNotWrittenOutsideTheDataFolder(t *testing.T) {
	e, _, _ := newEnv(t)
	e.folders = func() (instance.Folders, error) { return instance.Folders{Data: "relative", Default: "relative"}, nil }
	if code := e.run([]string{"result", "-code", "0", "-version", "1.4.0"}); code == exitOK {
		t.Error("a result written into a folder that is no full path")
	}
}
