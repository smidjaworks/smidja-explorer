package worker

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/metadata"
	"reflib/internal/metadata/metatest"
)

// realWorker starts the built smidja-worker.exe, or skips the test when the
// worker has not been built: `wails3 task test` builds it first.
func realWorker(t *testing.T) *Client {
	t.Helper()
	cl, err := Start(builtWorker(t), io.Discard, nil, "--log=error")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cl.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := cl.Hello(ctx, c.HelloParams{Protocol: c.ProtocolVersion}); err != nil {
		t.Fatal(err)
	}
	return cl
}

// picture writes a PNG that is red on the left half and white on the right.
func picture(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, color.RGBA{R: 255, G: uint8(255 * (2 * x / w)), B: uint8(255 * (2 * x / w)), A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestTheRealWorkerMakesAThumbnail(t *testing.T) {
	t.Parallel()
	cl := realWorker(t)
	// A name outside ASCII, with a space, as downloads have them.
	path := filepath.Join(t.TempDir(), "スクリーン ショット.png")
	picture(t, path, 800, 400)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := cl.Thumbnail(ctx, c.ThumbnailParams{Path: path, Size: 256, Quality: 80, Probe: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Width != 800 || res.Height != 400 {
		t.Errorf("the original is %dx%d, want 800x400", res.Width, res.Height)
	}
	if len(res.Data) < 12 || string(res.Data[:4]) != "RIFF" || string(res.Data[8:12]) != "WEBP" {
		t.Errorf("the thumbnail is not WebP: %q", res.Data[:min(12, len(res.Data))])
	}
	if len(res.MD5) != 32 || res.SourceFormat != "png" || len(res.Grey) != 32*32 {
		t.Errorf("probe: md5 %q, format %q, %d grey bytes", res.MD5, res.SourceFormat, len(res.Grey))
	}
	// Red is darker than white: the grey image keeps the two halves apart.
	if left, right := res.Grey[16*32+4], res.Grey[16*32+27]; left >= right {
		t.Errorf("grey: left %d, right %d", left, right)
	}
}

func TestTheRealWorkerSaysWhyAFileGivesNoThumbnail(t *testing.T) {
	t.Parallel()
	cl := realWorker(t)
	dir := t.TempDir()
	text := filepath.Join(dir, "notes.png")
	if err := os.WriteFile(text, []byte("not an image"), 0o600); err != nil {
		t.Fatal(err)
	}
	// A folder deep enough to pass the old 260-character limit of Windows.
	deep := filepath.Join(dir, strings.Repeat("a-long-folder-name/", 14))
	if err := os.MkdirAll(deep, 0o750); err != nil {
		t.Skip("this system cannot make a long path: ", err)
	}
	long := filepath.Join(deep, "long.png")
	picture(t, long, 40, 40)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for path, want := range map[string]string{
		text:                           c.ErrUnsupported,
		filepath.Join(dir, "gone.png"): c.ErrNotFound,
		"relative.png":                 c.ErrBadRequest,
		long:                           "",
	} {
		_, err := cl.Thumbnail(ctx, c.ThumbnailParams{Path: path, Size: 64, Quality: 80})
		got := ""
		if w, ok := errors.AsType[*c.WorkerError](err); ok {
			got = w.Code
		} else if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s: got %q, want %q", filepath.Base(path), got, want)
		}
	}
}

// A JPEG's GPS fields reach the app as the place of the picture: the
// position, and an altitude below sea level by its reference (ADR 0067).
// The place is the shore of the Dead Sea.
func TestTheRealWorkerHandsOverAPhotosPlace(t *testing.T) {
	t.Parallel()
	cl := realWorker(t)
	pic, err := metatest.JPEG(metatest.GPS{Lat: 31.5, Lon: 35.4667, Altitude: -430, HasAltitude: true})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "shore.jpg")
	if err := os.WriteFile(path, pic, 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	got, err := cl.Thumbnail(ctx, c.ThumbnailParams{Path: path, Size: 32, Quality: 80, Probe: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("the probe's fields: %v", got.Metadata)
	p := metadata.Read(got.Metadata, time.UTC).Place
	if !p.HasPosition || math.Abs(p.Lat-31.5) > 1e-4 || math.Abs(p.Lon-35.4667) > 1e-4 {
		t.Errorf("position: %+v", p)
	}
	if !p.HasAltitude || p.Altitude != -430 {
		t.Errorf("altitude: %+v", p)
	}
}
