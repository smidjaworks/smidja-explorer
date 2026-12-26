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
	if w, ok := errors.AsType[*c.WorkerError](err); ok {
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

// ending is a fake whose programs write out and end with err at once.
type ending struct {
	*platformtest.Fake
	out string
	err error
}

func (e ending) StartInJob(start c.JobStart) (c.JobProcess, error) {
	job, err := e.Fake.StartInJob(start)
	if err != nil {
		return nil, err
	}
	_, _ = start.Out.Write([]byte(e.out))
	job.(*platformtest.FakeJob).Exit(e.err)
	return job, nil
}

// What went wrong on the computer is not the video's fault: only a program
// that ran and could not read the file makes it a damaged one.
func TestOnlyWhatFFmpegCouldNotReadIsTheFilesFault(t *testing.T) {
	t.Parallel()
	exit := errors.New("exit status 1")
	for name, v := range map[string]struct {
		out         string
		start       error
		probe, make string
	}{
		"does not start": {start: errors.New("out of handles")},
		"the disk full":  {out: "av_interleaved_write_frame(): No space left on device\n", probe: c.ErrDecodeFailed},
		"a damaged file": {out: "moov atom not found\n", probe: c.ErrDecodeFailed, make: c.ErrDecodeFailed},
		"nothing said":   {probe: c.ErrDecodeFailed, make: c.ErrDecodeFailed},
	} {
		f := ending{Fake: onPath(), out: v.out, err: exit}
		tool, err := Find(context.Background(), f, "")
		if err != nil {
			t.Fatal(err)
		}
		f.Err = v.start
		_, err = tool.Probe(context.Background(), "a.mp4")
		if err == nil || code(err) != v.probe || v.start != nil && !errors.Is(err, v.start) {
			t.Errorf("%s: probe: %v, want the code %q", name, err, v.probe)
		}
		err = tool.Frame(context.Background(), "a.mp4", Info{Width: 64, Height: 48, DurationMs: 1000}, "a.jpg")
		if err == nil || code(err) != v.make || v.start != nil && !errors.Is(err, v.start) {
			t.Errorf("%s: frame: %v, want the code %q", name, err, v.make)
		}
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
