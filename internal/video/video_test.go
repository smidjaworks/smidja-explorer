package video

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/platform/platformtest"
	"reflib/internal/platform/program"
)

// onPath is a fake with both programs on PATH.
func onPath() *platformtest.Fake {
	f := platformtest.NewFake()
	f.Found = map[string]c.FoundProgram{"ffmpeg": {Path: `C:\bin\ffmpeg.exe`}, "ffprobe": {Path: `C:\bin\ffprobe.exe`}}
	f.Outputs = map[string]string{`C:\bin\ffmpeg.exe -version`: "ffmpeg version 8.0.1-full Copyright (c)\nbuilt with gcc"}
	return f
}

func TestFindTakesThePackBeforePath(t *testing.T) {
	t.Parallel()
	f := onPath()
	got, err := Find(context.Background(), f, "")
	if err != nil || got.Source != FromPath || got.Version != "8.0.1-full" || got.FFprobe != `C:\bin\ffprobe.exe` {
		t.Fatalf("on PATH: %+v, %v", got, err)
	}
	pack := t.TempDir()
	f.Found[filepath.Join(pack, program.File("ffmpeg"))] = c.FoundProgram{Path: "pack-ffmpeg"}
	f.Outputs["pack-ffmpeg -version"] = "ffmpeg version n8.1-9-gabc Copyright"
	// Half a pack is none: both come from one place.
	if got, err = Find(context.Background(), f, pack); err != nil || got.Source != FromPath {
		t.Fatalf("half a pack: %+v, %v", got, err)
	}
	f.Found[filepath.Join(pack, program.File("ffprobe"))] = c.FoundProgram{Path: "pack-ffprobe"}
	if got, err = Find(context.Background(), f, pack); err != nil || got.Source != FromPack || got.Version != "n8.1-9-gabc" {
		t.Fatalf("the pack: %+v, %v", got, err)
	}
}

func TestFindRefusesWhatIsNoFFmpeg(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(*platformtest.Fake){
		"no ffprobe":          func(f *platformtest.Fake) { delete(f.Found, "ffprobe") },
		"the store's program": func(f *platformtest.Fake) { f.Found["ffmpeg"] = c.FoundProgram{Path: "x", StoreAlias: true} },
		"does not run":        func(f *platformtest.Fake) { f.Outputs = nil },
		"another program":     func(f *platformtest.Fake) { f.Outputs[`C:\bin\ffmpeg.exe -version`] = "hello" },
	} {
		f := onPath()
		change(f)
		if got, err := Find(context.Background(), f, ""); !errors.Is(err, ErrNoTool) {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
	}
}

// code is the worker's code of an error.
func code(err error) string {
	var w *c.WorkerError
	if errors.As(err, &w) {
		return w.Code
	}
	return ""
}

func TestInfoOfReadsWhatFFprobeSays(t *testing.T) {
	t.Parallel()
	for file, want := range map[string]struct {
		info Info
		code string
	}{
		"plain.json":   {info: Info{Width: 640, Height: 360, DurationMs: 20_000, Format: "h264"}},
		"turned.json":  {info: Info{Width: 360, Height: 640, DurationMs: 4_080, Format: "h264"}},
		"pixels.json":  {info: Info{Width: 1024, Height: 576, DurationMs: 3_000, Format: "mpeg2video"}},
		"cover.json":   {code: c.ErrNoPreview},
		"sound.json":   {code: c.ErrNoPreview},
		"damaged.json": {code: c.ErrDecodeFailed},
		"missing.json": {code: c.ErrNotFound},
		"empty.json":   {code: c.ErrDecodeFailed},
	} {
		out, err := os.ReadFile(filepath.Join("testdata", file))
		if err != nil {
			t.Fatal(err)
		}
		got, err := infoOf(out)
		if got != want.info || code(err) != want.code {
			t.Errorf("%s: %+v, %v; want %+v %s", file, got, err, want.info, want.code)
		}
	}
}

func TestAFileIsOpenedByTheFileProtocolAlone(t *testing.T) {
	t.Parallel()
	got := input(`-i http://x.mp4`, "-ss", "1")
	if strings.Join(got, " ") != "-threads 2 -protocol_whitelist file -ss 1 -i file:-i http://x.mp4" {
		t.Errorf("got %q", got)
	}
}

func TestThePreviewShowsFourMomentsOrAShortVideoWhole(t *testing.T) {
	t.Parallel()
	for _, v := range []struct {
		ms   int64
		want []part
	}{
		{100_000, []part{{10_000, 1000}, {36_000, 1000}, {62_000, 1000}, {88_000, 1000}}},
		{6_000, []part{{0, 6000}}},
		{0, []part{{0, 6000}}},
	} {
		if got := plan(Info{DurationMs: v.ms}); !slices.Equal(got, v.want) {
			t.Errorf("%d ms: %v", v.ms, got)
		}
	}
}

func TestScaledNeverEnlarges(t *testing.T) {
	t.Parallel()
	for _, v := range []struct {
		w, h, side int
		want       string
	}{{3840, 2160, 384, "scale=384:216"}, {201, 99, 384, "scale=202:100"}, {100_000, 10, 384, "scale=384:2"}} {
		if got := scaled(Info{Width: v.w, Height: v.h}, v.side); got != v.want {
			t.Errorf("%dx%d: %s, want %s", v.w, v.h, got, v.want)
		}
	}
}

// The end of ctx ends the program, and is the error.
func TestARunEndsWithItsContext(t *testing.T) {
	t.Parallel()
	f := onPath()
	tool, err := Find(context.Background(), f, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := tool.Probe(ctx, "a.mp4"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v", err)
	}
	if len(f.Jobs) != 1 || !f.Jobs[0].Stopped() || f.Jobs[0].Start.MemoryBytes != memoryCap || f.Jobs[0].Start.Processes != 1 {
		t.Errorf("the job %+v was not ended, or not capped", f.Jobs)
	}
}

func TestReleaseLeavesOutWhatABuildAdds(t *testing.T) {
	t.Parallel()
	for version, want := range map[string]string{
		"8.0.1": "8.0.1", "8.0.1-full_build-www.gyan.dev": "8.0.1",
		"n8.1.3-1018-g945159fc5b-20261130": "8.1.3", "N-130073-g2a475454f8": "N-130073-g2a475454f8",
	} {
		if got := (&Tool{Version: version}).Release(); got != want {
			t.Errorf("the release of %q is %q, want %q", version, got, want)
		}
	}
}
