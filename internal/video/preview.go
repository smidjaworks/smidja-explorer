package video

import (
	"context"
	"strconv"
	"strings"
)

// What a preview shows (ADR 0082 §3).
const (
	frameRate   = 12    // frames a second
	shortMs     = 6_000 // a video no longer than this plays from its start
	momentMs    = 1_000 // how long each moment of a longer one is
	shortFrames = shortMs * frameRate / 1000

	// exactMs is the longest a video is whose moments start at their exact
	// second. Keyframes are often ten seconds apart, so in one of up to 40
	// the moments could all start at the same one and show the same second.
	exactMs = 60_000
)

// moments are where a longer video's moments begin, in hundredths of it.
var moments = []int64{10, 36, 62, 88}

// Qualities are those of the WebP a preview is made at: the first, then,
// when that is too large, the second.
var Qualities = []int{60, 35}

// Moments are the pieces of a preview, read from the video as small raw
// pictures; Join makes one animation of them.
type Moments struct {
	base  string
	files []string
}

// PreviewFiles are the files the making of a preview may write, all of them
// named from base: the moments and, last, the animation.
func PreviewFiles(base string) []string {
	out := make([]string, 0, len(moments)+1)
	for i := range moments {
		out = append(out, momentFile(base, i))
	}
	return append(out, previewFile(base))
}

func momentFile(base string, i int) string { return base + "-" + strconv.Itoa(i) + ".nut" }
func previewFile(base string) string       { return base + ".webp" }

// Moments reads what a preview of the video at path shows, within a square
// of side pixels: four moments across it, or all of a short one. They are
// written beside base, a path without its extension; the caller removes
// PreviewFiles(base), also after an error.
//
// Each is a run of its own, as four inputs open at once took up to four
// times the memory. In a video longer than exactMs it starts at the keyframe
// before its second, which is several times quicker than the exact one. A moment that cannot be read is
// left out; the error is the last one's when there is none at all.
func (t *Tool) Moments(ctx context.Context, path string, info Info, side int, base string) (Moments, error) {
	out := Moments{base: base}
	var failed error
	for i, m := range plan(info) {
		to := momentFile(base, i)
		err := t.moment(ctx, path, info, m, side, to)
		if ctx.Err() != nil {
			return Moments{}, ctx.Err()
		}
		if err != nil {
			failed = err
			continue
		}
		out.files = append(out.files, to)
	}
	if len(out.files) == 0 {
		return Moments{}, failed
	}
	return out, nil
}

// Join writes the animation at a quality of Qualities and gives its path; a
// second call writes over the first.
func (t *Tool) Join(ctx context.Context, m Moments, quality int) (string, error) {
	var args []string
	var graph strings.Builder
	for i, f := range m.files {
		args = append(args, input(f)...)
		graph.WriteString("[" + strconv.Itoa(i) + ":v]")
	}
	graph.WriteString("concat=n=" + strconv.Itoa(len(m.files)) + ":v=1:a=0")
	to := previewFile(m.base)
	args = append(args, "-filter_complex", graph.String(), "-frames:v", strconv.Itoa(shortFrames),
		"-c:v", "libwebp_anim", "-quality", strconv.Itoa(quality), "-loop", "0", "-threads", threads, "-f", "webp", "file:"+to)
	return to, t.encode(ctx, args...)
}

// part is a piece of the video: where it starts and how long it is.
type part struct{ at, ms int64 }

// plan is which pieces a preview shows: a video of unknown length is taken
// for a short one.
func plan(info Info) []part {
	if info.DurationMs <= shortMs {
		return []part{{0, shortMs}}
	}
	out := make([]part, len(moments))
	for i, m := range moments {
		out[i] = part{at: info.DurationMs * m / 100, ms: momentMs}
	}
	return out
}

// moment writes the frames of one part, as raw pictures, to the file to.
// The clock is set to nothing at the first frame, which may be a keyframe's
// before the time sought; the count of frames ends the run.
func (t *Tool) moment(ctx context.Context, path string, info Info, m part, side int, to string) error {
	seek := []string{"-ss", seconds(m.at)}
	if info.DurationMs > exactMs {
		seek = append(seek, "-noaccurate_seek")
	}
	args := input(path, seek...)
	args = append(args, pictureOf(info)...)
	rate := strconv.Itoa(frameRate)
	return t.encode(ctx, append(args,
		"-vf", "setpts=PTS-STARTPTS,fps="+rate+","+scaled(info, side)+",setsar=1,format=yuv420p",
		"-frames:v", strconv.FormatInt(m.ms*frameRate/1000, 10), "-c:v", "rawvideo", "-f", "nut", "file:"+to)...)
}
