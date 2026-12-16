package video

import (
	"bytes"
	"context"
	"image"
	_ "image/jpeg" // reads the frames made
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/platform"
)

// These run the ffmpeg of the machine over clips it draws itself, and are
// skipped where there is none.

// realTool is the machine's own ffmpeg.
func realTool(t *testing.T) *Tool {
	t.Helper()
	tool, err := Find(context.Background(), platform.New(), "")
	if err != nil {
		t.Skipf("no ffmpeg on this computer: %v", err)
	}
	return tool
}

// clip draws a clip with ffmpeg's own test pictures.
func clip(t *testing.T, tool *Tool, name string, args ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	args = append(append([]string{"-nostdin", "-v", "error", "-y"}, args...), path)
	if out, err := exec.Command(tool.FFmpeg, args...).CombinedOutput(); err != nil {
		t.Skipf("this ffmpeg does not draw the clip: %v %s", err, out)
	}
	return path
}

// testPicture is an input of ffmpeg's drawn test picture.
func testPicture(size, rest string) []string {
	return []string{"-f", "lavfi", "-i", "testsrc2=size=" + size + ":rate=25" + rest}
}

func TestARealVideoGivesItsLengthFrameAndPreview(t *testing.T) {
	t.Parallel()
	tool, ctx := realTool(t), context.Background()
	// A name that would be a pattern, were it not guarded.
	path := clip(t, tool, "a %03d [x] ž.mp4", append(testPicture("320x180", ":duration=20"), "-g", "50", "-pix_fmt", "yuv420p")...)

	info, err := tool.Probe(ctx, path)
	if err != nil || info.Width != 320 || info.Height != 180 || info.DurationMs != 20_000 {
		t.Fatalf("probe: %+v, %v", info, err)
	}
	dir := t.TempDir()
	jpg := filepath.Join(dir, "frame.jpg")
	if err := tool.Frame(ctx, path, info, jpg); err != nil {
		t.Fatalf("frame: %v", err)
	}
	if w, h := sizeOf(t, jpg); w != 320 || h != 180 {
		t.Errorf("the frame is %dx%d", w, h)
	}
	parts, err := tool.Moments(ctx, path, info, 160, filepath.Join(dir, "1-a-b-video1"))
	if err != nil || len(parts.files) != 4 {
		t.Fatalf("moments: %+v, %v", parts, err)
	}
	webp, err := tool.Join(ctx, parts, Qualities[0])
	if err != nil {
		t.Fatalf("join: %v", err)
	}
	// ANMF is the chunk of one frame of an animated WebP.
	data, err := os.ReadFile(webp)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range PreviewFiles(filepath.Join(dir, "1-a-b-video1")) {
		if _, err := os.Stat(f); err != nil {
			t.Errorf("a file of the preview is not among those named: %v", err)
		}
	}
	if n := bytes.Count(data, []byte("ANMF")); n != 4*frameRate {
		t.Errorf("the preview has %d frames, want %d", n, 4*frameRate)
	}
}

// A tenth of the way into one frame there is nothing: the first is taken.
func TestAVideoOfOneFrameGivesIt(t *testing.T) {
	t.Parallel()
	tool, ctx := realTool(t), context.Background()
	path := clip(t, tool, "one.mp4", append(testPicture("64x48", ""), "-frames:v", "1", "-pix_fmt", "yuv420p")...)
	info, err := tool.Probe(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	info.DurationMs = 50_000 // as a file that says more than it holds
	jpg := filepath.Join(t.TempDir(), "frame.jpg")
	if err := tool.Frame(ctx, path, info, jpg); err != nil {
		t.Fatal(err)
	}
	if w, h := sizeOf(t, jpg); w != 64 || h != 48 {
		t.Errorf("the frame is %dx%d", w, h)
	}
}

func TestAFileThatIsNoVideoIsRefused(t *testing.T) {
	t.Parallel()
	tool, ctx := realTool(t), context.Background()
	source := filepath.Join(t.TempDir(), "code.ts")
	if err := os.WriteFile(source, []byte("export const a: number = 1;\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := tool.Probe(ctx, source); code(err) != c.ErrDecodeFailed {
		t.Errorf("TypeScript: %v", err)
	}
	if _, err := tool.Probe(ctx, source+".gone"); code(err) != c.ErrNotFound {
		t.Errorf("a file not there: %v", err)
	}
}

// sizeOf is the size of a picture file.
func sizeOf(t *testing.T, path string) (w, h int) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Width, cfg.Height
}

// A short video often has one keyframe alone; its moments are four all the
// same.
func TestMomentsOfAVideoWithOneKeyframeDiffer(t *testing.T) {
	t.Parallel()
	tool, ctx := realTool(t), context.Background()
	path := clip(t, tool, "one key.mp4", append(testPicture("160x120", ":duration=8"), "-g", "1000", "-pix_fmt", "yuv420p")...)
	info, err := tool.Probe(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	parts, err := tool.Moments(ctx, path, info, 160, filepath.Join(t.TempDir(), "p"))
	if err != nil || len(parts.files) != len(moments) {
		t.Fatalf("moments: %+v, %v", parts, err)
	}
	seen := map[string]bool{}
	for _, f := range parts.files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		seen[string(data)] = true
	}
	if len(seen) != len(moments) {
		t.Errorf("%d different moments, want %d", len(seen), len(moments))
	}
}
