package video

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"strings"

	c "reflib/internal/contracts"
)

// Info is what ffprobe says of a video.
type Info struct {
	// Width and Height are the picture as it is shown: turned as the file
	// says, its pixels made square.
	Width, Height int
	DurationMs    int64  // 0 when the file does not say
	Format        string // the codec: "h264", "hevc"
	Stream        int    // the index of the picture's stream
}

// notFound is ffprobe's code for a file that is not there.
const notFound = -2

// probed is ffprobe's answer, as far as it is read.
type probed struct {
	Error *struct {
		Code   int    `json:"code"`
		String string `json:"string"`
	} `json:"error"`
	Streams []stream `json:"streams"`
	Format  struct {
		Duration string `json:"duration"`
	} `json:"format"`
}

// stream is one stream of a file.
type stream struct {
	Index       int    `json:"index"`
	Type        string `json:"codec_type"`
	Codec       string `json:"codec_name"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Duration    string `json:"duration"`
	PixelShape  string `json:"sample_aspect_ratio"` // "64:45"
	Disposition struct {
		Cover int `json:"attached_pic"`
	} `json:"disposition"`
	Tags struct {
		Rotate string `json:"rotate"`
	} `json:"tags"`
	SideData []struct {
		Rotation float64 `json:"rotation"`
	} `json:"side_data_list"`
}

// entries are the fields asked for; no tag a person wrote is among them.
const entries = "format=duration:stream=index,codec_type,codec_name,width,height,duration,sample_aspect_ratio" +
	":stream_disposition=attached_pic:stream_side_data=rotation:stream_tags=rotate"

// Probe reads the length, the size and the picture's stream of the video at
// path.
func (t *Tool) Probe(ctx context.Context, path string) (Info, error) {
	// -v quiet leaves the JSON alone on the output; -show_error puts the
	// reason of a failure in it.
	args := append([]string{"-hide_banner", "-v", "quiet", "-of", "json", "-show_error", "-show_entries", entries}, input(path)...)
	out, err := t.run(ctx, t.FFprobe, args)
	if ctx.Err() != nil {
		return Info{}, ctx.Err()
	}
	if errors.Is(err, errNotStarted) {
		return Info{}, err
	}
	info, readErr := infoOf(out)
	if readErr != nil && err != nil && len(out) == 0 {
		return Info{}, fail(c.ErrDecodeFailed, "ffprobe: "+err.Error())
	}
	return info, readErr
}

// infoOf reads ffprobe's answer.
func infoOf(out []byte) (Info, error) {
	var p probed
	if err := json.Unmarshal(out, &p); err != nil {
		return Info{}, fail(c.ErrDecodeFailed, "ffprobe's answer: "+err.Error())
	}
	if p.Error != nil {
		if p.Error.Code == notFound {
			return Info{}, fail(c.ErrNotFound, p.Error.String)
		}
		return Info{}, fail(c.ErrDecodeFailed, p.Error.String)
	}
	s, sound := picture(p.Streams)
	if s == nil {
		if sound {
			return Info{}, fail(c.ErrNoPreview, "the file holds sound and no picture")
		}
		return Info{}, fail(c.ErrDecodeFailed, "the file holds no picture")
	}
	info := Info{Format: s.Codec, Stream: s.Index, DurationMs: milliseconds(p.Format.Duration)}
	if info.DurationMs == 0 {
		info.DurationMs = milliseconds(s.Duration)
	}
	info.Width, info.Height = s.shown()
	return info, nil
}

// picture is the first stream that is a picture, nil for none, and whether
// the file has sound. A cover is no picture: it belongs to the sound.
func picture(streams []stream) (s *stream, sound bool) {
	for i := range streams {
		switch at := &streams[i]; {
		case at.Type == "audio":
			sound = true
		case s == nil && at.Type == "video" && at.Disposition.Cover == 0 && at.Width > 0 && at.Height > 0:
			s = at
		}
	}
	return s, sound
}

// shown is the stream's size as it is drawn.
func (s *stream) shown() (w, h int) {
	w, h = s.Width, s.Height
	if x, y, ok := strings.Cut(s.PixelShape, ":"); ok {
		num, errX := strconv.Atoi(x)
		den, errY := strconv.Atoi(y)
		if errX == nil && errY == nil && num > 0 && den > 0 && num != den {
			w = max(1, int(math.Round(float64(w)*float64(num)/float64(den))))
		}
	}
	if s.turned() {
		w, h = h, w
	}
	return w, h
}

// turned says whether the file asks for a quarter turn.
func (s *stream) turned() bool {
	turn := 0.0
	if t, err := strconv.ParseFloat(s.Tags.Rotate, 64); err == nil {
		turn = t
	}
	for _, d := range s.SideData {
		if d.Rotation != 0 {
			turn = d.Rotation
		}
	}
	quarter := math.Mod(math.Abs(turn), 180)
	return quarter > 45 && quarter < 135
}

// milliseconds reads a length in seconds, 0 for one that is not said.
func milliseconds(seconds string) int64 {
	s, err := strconv.ParseFloat(seconds, 64)
	if err != nil || s <= 0 || s > math.MaxInt32 {
		return 0
	}
	return int64(math.Round(s * 1000))
}
