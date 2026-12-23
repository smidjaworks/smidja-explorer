package winsandbox

import (
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/livecheck"
	"reflib/internal/testkit"
	"reflib/internal/testkit/golden"
)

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
	testkit.Windows(t)
	cases := map[string]livecheck.Setup{
		"plain.wsb":    setup(false, false),
		"recorded.wsb": setup(true, true),
	}
	for name, s := range cases {
		got, err := WSB(s, "")
		if err != nil {
			t.Fatal(err)
		}
		golden.Compare(t, filepath.Join("testdata", name), got)
	}
}

func TestWSBRefusesMissingOrRelativeFolders(t *testing.T) {
	s := setup(false, false)
	s.Library.Host = ""
	if _, err := WSB(s, ""); err == nil {
		t.Error("a missing library was accepted")
	}
	s = setup(false, false)
	s.App.Host = `bin\portable`
	if _, err := WSB(s, ""); err == nil {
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
	testkit.Windows(t)
	s := setup(false, false)
	s.Fixture = livecheck.Mount{Host: `C:\work\bin\livecheck\market`}
	got, err := WSB(s, "")
	if err != nil {
		t.Fatal(err)
	}
	want := "<HostFolder>C:\\work\\bin\\livecheck\\market</HostFolder>\n" +
		"      <SandboxFolder>" + FixtureFolder + "</SandboxFolder>\n      <ReadOnly>true</ReadOnly>"
	if !strings.Contains(string(got), want) {
		t.Errorf("the fixture is not mapped read only:\n%s", got)
	}
}

func TestWSBLendsTheWebViewReadOnly(t *testing.T) {
	testkit.Windows(t)
	got, err := WSB(setup(false, false), `C:\runtime`)
	if err != nil {
		t.Fatal(err)
	}
	want := "<HostFolder>C:\\runtime</HostFolder>\n" +
		"      <SandboxFolder>" + WebViewFolder + "</SandboxFolder>\n      <ReadOnly>true</ReadOnly>"
	if !strings.Contains(string(got), want) {
		t.Errorf("the runtime is not mapped read only:\n%s", got)
	}
}
