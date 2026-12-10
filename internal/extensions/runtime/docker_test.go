package runtime

import (
	"context"
	"slices"
	"strings"
	"testing"

	"reflib/internal/contracts"
	"reflib/internal/platform/platformtest"
)

const (
	pinnedImage  = "ghcr.io/smidja/dead-links@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	dockerPath   = `C:\docker\docker`
	dockerVerKey = dockerPath + " version --format {{.Client.Version}}|{{.Server.Version}}"
)

// dockerMachine is a fake platform whose docker answers its version with out.
func dockerMachine(out string) *platformtest.Fake {
	f := platformtest.NewFake()
	f.Found = map[string]contracts.FoundProgram{"docker": {Path: dockerPath}}
	f.Outputs = map[string]string{dockerVerKey: out}
	return f
}

func dockerRun() Run {
	return Run{Runtime: Docker, Image: pinnedImage, Port: 8080, Requires: ">=24", Args: []string{"--verbose"}}
}

func TestDockerEngineUp(t *testing.T) {
	got := Check(context.Background(), dockerMachine("27.3.1|27.3.1\n"), dockerRun(), Where{})
	if !got.OK() || got.Version != "27.3.1" || got.Engine != "27.3.1" || !got.Pinned {
		t.Fatalf("got %+v", got)
	}
}

func TestDockerEngineDown(t *testing.T) {
	got := Check(context.Background(), dockerMachine("27.3.1|\nerror during connect: the engine is not running"), dockerRun(), Where{})
	if got.Status != EngineDown || got.Program != dockerPath || got.Version != "27.3.1" {
		t.Fatalf("got %+v", got)
	}
}

func TestDockerClientTooOld(t *testing.T) {
	got := Check(context.Background(), dockerMachine("20.10.24+dfsg1|20.10.24+dfsg1"), dockerRun(), Where{})
	if got.Status != TooOld || got.Version != "20.10.24" {
		t.Fatalf("got %+v", got)
	}
}

func TestDockerMissing(t *testing.T) {
	f := platformtest.NewFake()
	got := Check(context.Background(), f, dockerRun(), Where{})
	if got.Status != Missing || got.Download == "" {
		t.Fatalf("got %+v", got)
	}
}

func TestDockerImageAndPort(t *testing.T) {
	f := dockerMachine("27.0.0|27.0.0")
	run := dockerRun()
	run.Image = "smidja/dead-links:1.2"
	if got := Check(context.Background(), f, run, Where{}); !got.OK() || got.Pinned {
		t.Fatalf("a tag: %+v", got)
	}
	for _, bad := range []string{"", "--privileged", "img -v /:/host", "Upper/Case", "a@sha256:short"} {
		run.Image = bad
		if got := Check(context.Background(), f, run, Where{}); got.Status != BadRun {
			t.Errorf("image %q: %+v", bad, got)
		}
	}
	run = dockerRun()
	run.Port = 0
	if got := Check(context.Background(), f, run, Where{}); got.Status != BadRun {
		t.Errorf("no port: %+v", got)
	}
}

func TestDockerArgs(t *testing.T) {
	run := dockerRun()
	checked := Check(context.Background(), dockerMachine("27.3.1|27.3.1"), run, Where{})
	launch, err := Start(run, checked, Where{Dir: `C:\ext`}, Tool{ID: "smidja.dead links", Port: 51234})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(launch.Container, "smidja-ext-smidja.dead-links-") || len(launch.Container) <= len("smidja-ext-smidja.dead-links-") {
		t.Fatalf("container %q", launch.Container)
	}
	want := []string{
		"run", "--rm", "--name", launch.Container,
		"-p", "127.0.0.1:51234:8080",
		"-e", "SMIDJA_PORT=8080", "-e", "SMIDJA_KEY",
		pinnedImage, "--verbose",
	}
	if launch.Program != dockerPath || !slices.Equal(launch.Args, want) {
		t.Fatalf("args %q", launch.Args)
	}
	for _, a := range launch.Args {
		if a == "--privileged" || a == "-v" || a == "--volume" || a == "--mount" || strings.HasPrefix(a, "--network") || strings.Contains(a, "SMIDJA_KEY=") {
			t.Errorf("forbidden argument %q", a)
		}
	}
	stops := [][]string{{"stop", "--time", "5", launch.Container}, {"rm", "-f", launch.Container}}
	if !slices.EqualFunc(launch.Stops, stops, slices.Equal) {
		t.Fatalf("stops %q", launch.Stops)
	}
	again, _ := Start(run, checked, Where{}, Tool{ID: "smidja.dead links", Port: 51234})
	if again.Container == launch.Container {
		t.Error("two starts share a container name")
	}
}

// Shown is the same line at every start: {port} and {random} stand for
// what each start chooses, and a path with a space is quoted.
func TestShownIsTheCommandAgreedTo(t *testing.T) {
	run := dockerRun()
	checked := Check(context.Background(), dockerMachine("27.3.1|27.3.1"), run, Where{})
	shown, err := Shown(run, checked, Where{}, "dead-links")
	if err != nil {
		t.Fatal(err)
	}
	want := quoted(dockerPath) + " run --rm --name smidja-ext-dead-links-{random} -p 127.0.0.1:{port}:8080 -e SMIDJA_PORT=8080 -e SMIDJA_KEY " +
		pinnedImage + " --verbose"
	if again, _ := Shown(run, checked, Where{}, "dead-links"); shown != want || again != shown {
		t.Errorf("shown %q, want %q", shown, want)
	}
	if got := quoted(`C:\Program Files\node.exe`); got != `"C:\\Program Files\\node.exe"` {
		t.Errorf("quoted %s", got)
	}
	if _, err := Shown(run, Result{Status: Missing}, Where{}, "x"); err == nil {
		t.Error("shown for a runtime not ready")
	}
}
