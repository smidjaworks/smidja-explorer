package extensions

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

// pictured is a file.preview reply with a picture of w x h that says it is
// saysW x saysH.
func pictured(t *testing.T, data []byte, saysW, saysH int) []byte {
	t.Helper()
	b, err := json.Marshal(Reply[FilePreviewReply]{Protocol: Protocol, OK: &FilePreviewReply{
		Picture: &Picture{MIME: "image/png", Width: saysW, Height: saysH, Data: data},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestCheckPreviewReadsThePictureItself(t *testing.T) {
	pngOf := func(w, h int) []byte {
		var b bytes.Buffer
		if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, image.NewGray(image.Rect(0, 0, 8, 4)), nil); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		body []byte
		want string // part of the problem; "" for none
	}{
		"a PNG":            {pictured(t, pngOf(8, 4), 8, 4), ""},
		"a JPEG":           {pictured(t, jpg.Bytes(), 8, 4), ""},
		"the largest":      {pictured(t, pngOf(PreviewSide, 1), PreviewSide, 1), ""},
		"too large":        {pictured(t, pngOf(PreviewSide+1, 1), PreviewSide+1, 1), "at most 2560 a side"},
		"another size":     {pictured(t, pngOf(8, 4), 4, 8), "says 4 x 8, holds 8 x 4"},
		"another type":     {pictured(t, []byte("GIF89a"), 8, 4), "neither a PNG nor a JPEG"},
		"cut short":        {pictured(t, pngOf(8, 4)[:12], 8, 4), "unexpected EOF"},
		"not base64":       {[]byte(`{"protocol":1,"ok":{"picture":{"data":"***"}}}`), "not base64"},
		"no picture":       {[]byte(`{"protocol":1,"ok":{"none":"no-preview"}}`), ""},
		"the tool's error": {[]byte(`{"protocol":1,"error":{"code":"not_found","message":"gone"}}`), ""},
	} {
		t.Run(name, func(t *testing.T) {
			ps := CheckPreview(c.body)
			if (len(ps) > 0) != (c.want != "") || (len(ps) > 0 && !strings.Contains(ps[0].Message, c.want)) {
				t.Errorf("problems %v, want %q", ps, c.want)
			}
		})
	}
}
