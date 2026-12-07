package app

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"

	"golang.org/x/image/draw"
	"golang.org/x/image/webp"

	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/mcp"

	c "reflib/internal/contracts"
)

// thumbQuality is the JPEG quality of a thumbnail made smaller for an
// assistant.
const thumbQuality = 85

// Thumbnail is a file's stored thumbnail, never the original: the normal
// size (256 to 512 px on the long side), made smaller when a smaller one
// is asked for.
func (a *Assistant) Thumbnail(ctx context.Context, args mcp.ThumbnailArgs) (mcp.Picture, error) {
	size := args.Size
	if size == 0 {
		size = mcp.ThumbnailMax
	}
	if size != mcp.ThumbnailMax && size != mcp.ThumbnailLess {
		return mcp.Picture{}, mcp.Fail(mcp.CodeInvalid, "the size is 256 or 512")
	}
	s, err := a.scope(ctx)
	if err != nil {
		return mcp.Picture{}, err
	}
	ref, err := a.fileOf(ctx, s, args.File)
	if err != nil {
		return mcp.Picture{}, err
	}
	data, err := a.storedThumb(ctx, c.FileID(ref.Ref))
	if err != nil {
		return mcp.Picture{}, err
	}
	return fitThumbnail(mcp.Picture{File: ref, MIME: "image/webp", Data: data}, size)
}

// storedThumb is the file's normal thumbnail, made now if it is not yet.
func (a *Assistant) storedThumb(ctx context.Context, id c.FileID) ([]byte, error) {
	if a.k.Thumbs == nil {
		return nil, mcp.Fail(mcp.CodeUnavailable, "thumbnails are not ready")
	}
	files, err := a.k.Lib.Files(ctx, []c.FileID{id})
	if err != nil || len(files) == 0 {
		return nil, notFoundOr(err, "")
	}
	path, err := a.k.Lib.Path(ctx, id)
	if err != nil {
		return nil, err
	}
	data, err := a.k.Thumbs.Get(ctx, files[0], path, c.ThumbNormal)
	switch {
	case len(data) > 0:
		return data, nil
	case errors.Is(err, thumbwork.ErrNoThumb):
		return nil, mcp.Fail(mcp.CodeUnavailable, "no thumbnail can be made of this file")
	}
	return nil, mcp.Fail(mcp.CodeUnavailable, "the thumbnail is not ready; try again")
}

// fitThumbnail is the picture with its long side at most size: as it is
// when it fits, else made smaller, as a JPEG.
func fitThumbnail(pic mcp.Picture, size int) (mcp.Picture, error) {
	cfg, err := webp.DecodeConfig(bytes.NewReader(pic.Data))
	if err != nil {
		return mcp.Picture{}, err
	}
	if max(cfg.Width, cfg.Height) <= size {
		return pic, nil
	}
	src, err := webp.Decode(bytes.NewReader(pic.Data))
	if err != nil {
		return mcp.Picture{}, err
	}
	w, h := size, max(1, cfg.Height*size/cfg.Width)
	if cfg.Height > cfg.Width {
		w, h = max(1, cfg.Width*size/cfg.Height), size
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: thumbQuality}); err != nil {
		return mcp.Picture{}, err
	}
	pic.MIME, pic.Data = "image/jpeg", out.Bytes()
	return pic, nil
}
