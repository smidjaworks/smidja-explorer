package app

import (
	"bytes"
	"errors"
	"image"
	_ "image/jpeg" // a thumbnail made smaller
	"testing"

	"reflib/internal/app/apptest"
	"reflib/internal/mcp"

	c "reflib/internal/contracts"
)

// mcpCode is the code of an assistant's refusal, or "".
func mcpCode(err error) string {
	if e, ok := errors.AsType[*mcp.Error](err); ok {
		return e.Code
	}
	return ""
}

// An assistant is given the thumbnail of a file it may see, and of no
// other: not of one held back by its folder or by a tag.
func TestAnAssistantIsGivenOnlyTheThumbnailsItMaySee(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	pic := aWebP(t)
	memThumbs(r.k, webpMaker{data: pic})
	a := NewAssistant(r.k)
	for _, size := range []int{0, 256, 512} {
		got, err := a.Thumbnail(tctx, mcp.ThumbnailArgs{File: "Refs/a.png", Size: size})
		if err != nil || got.MIME != "image/webp" || !bytes.Equal(got.Data, pic) || got.File.Ref != int64(r.ids["a.png"]) {
			t.Errorf("size %d: %s of %d bytes, %v; want the thumbnail as it is", size, got.MIME, len(got.Data), err)
		}
	}
	for _, name := range []string{"Refs/b.png", "Refs/private/c.png"} {
		if got, err := a.Thumbnail(tctx, mcp.ThumbnailArgs{File: name}); mcpCode(err) != mcp.CodeNotFound || len(got.Data) != 0 {
			t.Errorf("%s: %d bytes, %v; want not found", name, len(got.Data), err)
		}
	}
	if _, err := a.Thumbnail(tctx, mcp.ThumbnailArgs{File: "Refs/a.png", Size: 300}); mcpCode(err) != mcp.CodeInvalid {
		t.Errorf("a size of 300: %v, want invalid", err)
	}
}

// With no thumbnails, or a file none can be made of, the assistant is told
// so rather than given an empty picture.
func TestAnAssistantIsToldWhenThereIsNoThumbnail(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	a, asked := NewAssistant(r.k), mcp.ThumbnailArgs{File: "Refs/a.png"}
	if _, err := a.Thumbnail(tctx, asked); mcpCode(err) != mcp.CodeUnavailable {
		t.Errorf("before the thumbnails are ready: %v, want unavailable", err)
	}
	memThumbs(r.k, &apptest.FakeMaker{Err: &c.WorkerError{Code: c.ErrDecodeFailed, Message: "broken"}})
	if _, err := a.Thumbnail(tctx, asked); mcpCode(err) != mcp.CodeUnavailable {
		t.Errorf("of a file that does not decode: %v, want unavailable", err)
	}
}

// A picture larger than asked is made smaller as a JPEG, its long side the
// size asked and its shape kept; the same holds for what an extension is
// given. What does not decode is no picture.
func TestAPictureGivenOutFitsTheSizeAsked(t *testing.T) {
	t.Parallel()
	pic := aWebP(t) // 16 x 32
	got, err := fitThumbnail(mcp.Picture{MIME: "image/webp", Data: pic}, 8)
	must(t, err)
	cfg, format, err := image.DecodeConfig(bytes.NewReader(got.Data))
	must(t, err)
	if got.MIME != "image/jpeg" || format != "jpeg" || cfg.Width != 4 || cfg.Height != 8 {
		t.Errorf("for an assistant: %s, %s of %dx%d; want a JPEG of 4x8", got.MIME, format, cfg.Width, cfg.Height)
	}
	if _, err := fitThumbnail(mcp.Picture{Data: []byte("no picture")}, 8); err == nil {
		t.Error("bytes that are no WebP were given to an assistant")
	}
	small := fitGiven(pic, "image/webp", 8)
	if small == nil || small.MIME != "image/jpeg" || small.Width != 4 || small.Height != 8 {
		t.Errorf("for an extension: %+v; want a JPEG of 4x8", small)
	}
	whole := fitGiven(pic, "image/webp", 32)
	if whole == nil || whole.MIME != "image/webp" || whole.Width != 16 || !bytes.Equal(whole.Data, pic) {
		t.Errorf("one that fits: %+v; want it as it is", whole)
	}
	if got := fitGiven([]byte("no picture"), "image/webp", 8); got != nil {
		t.Errorf("bytes that are no picture were given: %+v", got)
	}
}
