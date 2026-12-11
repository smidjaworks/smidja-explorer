package winsandbox

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/livecheck"
)

var update = flag.Bool("update", false, "write the golden files")

func setup(recorder, network bool) livecheck.Setup {
	s := livecheck.Setup{
		App:     livecheck.Mount{Host: `C:\work\bin\portable\smidja-explorer`},
		Driver:  livecheck.Mount{Host: `C:\work\build\livecheck\windows`},
		Library: livecheck.Mount{Host: `C:\work\bin\livecheck\library & more`},
		Results: livecheck.Mount{Host: `C:\work\bin\livecheck\run`, Write: true},
		Network: network,
	}
	if recorder {
		s.Recorder = livecheck.Mount{Host: `C:\tools\ffmpeg\bin`}
	}
	return s
}

func TestWSBMatchesTheGoldenFiles(t *testing.T) {
	cases := map[string]livecheck.Setup{
		"plain.wsb":    setup(false, false),
		"recorded.wsb": setup(true, true),
	}
	for name, s := range cases {
		got, err := WSB(s)
		if err != nil {
			t.Fatal(err)
		}
		golden := filepath.Join("testdata", name)
		if *update {
			if err := os.WriteFile(golden, got, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(golden)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(want) {
			t.Errorf("%s differs; got:\n%s", name, got)
		}
	}
}

func TestWSBRefusesMissingOrRelativeFolders(t *testing.T) {
	s := setup(false, false)
	s.Library.Host = ""
	if _, err := WSB(s); err == nil {
		t.Error("a missing library was accepted")
	}
	s = setup(false, false)
	s.App.Host = `bin\portable`
	if _, err := WSB(s); err == nil {
		t.Error("a relative folder was accepted")
	}
}

func TestListsAny(t *testing.T) {
	csv := "\"explorer.exe\",\"123\",\"Console\"\r\n\"WindowsSandboxRemoteSession.exe\",\"9\",\"Console\"\r\n"
	if !listsAny(csv, processes) {
		t.Error("the running sandbox was not seen")
	}
	if listsAny("\"MyWindowsSandbox.exe.bak\",\"1\"\r\n", processes) {
		t.Error("a name containing a sandbox's was taken for it")
	}
}

func TestWSBMapsTheFixtureReadOnly(t *testing.T) {
	s := setup(false, false)
	s.Fixture = livecheck.Mount{Host: `C:\work\bin\livecheck\market`}
	got, err := WSB(s)
	if err != nil {
		t.Fatal(err)
	}
	want := "<HostFolder>C:\\work\\bin\\livecheck\\market</HostFolder>\n" +
		"      <SandboxFolder>" + FixtureFolder + "</SandboxFolder>\n      <ReadOnly>true</ReadOnly>"
	if !strings.Contains(string(got), want) {
		t.Errorf("the fixture is not mapped read only:\n%s", got)
	}
}
