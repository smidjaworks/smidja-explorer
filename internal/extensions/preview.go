package extensions

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
)

// PreviewSide is the longest side, in pixels, of the picture file.preview
// is asked for and may answer.
const PreviewSide = 2560

// Why file.preview has no picture of a file.
const (
	// NoPreview: the file is of the format and holds no picture.
	NoPreview = "no-preview"
	// Unreadable: it is not of the format, or is broken.
	Unreadable = "unreadable"
)

// Previews are the formats whose pictures the tool makes (file.preview):
// the endings with their dots, and the version that makes the app ask
// again for every file when it grows.
type Previews struct {
	Version int      `json:"version"`
	Formats []string `json:"formats"`
}

// FilePreviewRequest is file.preview's data: the file with its full path,
// and the longest side the picture may have.
type FilePreviewRequest struct {
	File    GivenFile `json:"file"`
	MaxSide int       `json:"maxSide"`
}

// FilePreviewReply is file.preview's ok: the picture, with the original's
// own size when known, or why there is none (NoPreview, Unreadable).
type FilePreviewReply struct {
	Picture *Picture   `json:"picture,omitempty"`
	Size    *ImageSize `json:"size,omitempty"`
	None    string     `json:"none,omitempty"`
}

// pictureData is where a reply holds its picture's bytes.
const pictureData = "ok.picture.data"

// ImageSize is a picture's size in pixels.
type ImageSize struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// CheckPreview checks what the schema cannot of file.preview's reply, the
// whole body: the picture is a PNG or a JPEG by its bytes, and those say a
// size no larger than PreviewSide and as the reply names it.
func CheckPreview(reply []byte) []Problem {
	var rep Reply[FilePreviewReply]
	if err := json.Unmarshal(reply, &rep); err != nil {
		return []Problem{{Path: pictureData, Message: "not base64"}}
	}
	if rep.OK == nil || rep.OK.Picture == nil {
		return nil
	}
	p := rep.OK.Picture
	cfg, err := sizeOf(p.Data)
	switch {
	case err != nil:
		return []Problem{{Path: pictureData, Message: err.Error()}}
	case cfg.Width < 1 || cfg.Height < 1 || max(cfg.Width, cfg.Height) > PreviewSide:
		return []Problem{{Path: pictureData, Message: fmt.Sprintf("%d x %d pixels, at most %d a side", cfg.Width, cfg.Height, PreviewSide)}}
	case cfg.Width != p.Width || cfg.Height != p.Height:
		return []Problem{{Path: "ok.picture", Message: fmt.Sprintf("says %d x %d, holds %d x %d", p.Width, p.Height, cfg.Width, cfg.Height)}}
	}
	return nil
}

// sizeOf reads the size of a PNG or a JPEG from its bytes.
func sizeOf(data []byte) (image.Config, error) {
	switch {
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return png.DecodeConfig(bytes.NewReader(data))
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8}):
		return jpeg.DecodeConfig(bytes.NewReader(data))
	}
	return image.Config{}, fmt.Errorf("neither a PNG nor a JPEG")
}
