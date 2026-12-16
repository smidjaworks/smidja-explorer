package video

import (
	"context"
	"path/filepath"
	"strconv"
)

// What a preview shows (ADR 0082 §3).
const (
	frameRate   = 12    // frames a second
	shortMs     = 6_000 // a video no longer than this plays from its start
	momentMs    = 1_000 // how long each moment of a longer one is
	shortFrames = shortMs * frameRate / 1000
)

// moments are where a longer video's moments begin, in hundredths of it.
var moments = []int64{10, 36, 62, 88}

// Qualities are those of the WebP a preview is made at: the first, then,
// when that is too large, the second.
var Qualities = []int{60, 35}

// previewFile is the name of the animation in the moments' folder.
const previewFile = "preview.webp"

// Moments are the pieces of a preview, read from the video as small raw
// pictures; Join makes one animation of them.
type Moments struct {
	tool  *Tool
	dir   string
	files []string
}

// Moments reads what a preview of the video at path shows, within a square
// of side pixels: four moments across it, or all of a short one. They are
// written in dir, a folder of the caller's, who removes it.
//
// Each is a run of its own, as four inputs open at once took up to four
// times the memory, and starts at the keyframe before its second, which is
// several times quicker than the exact one. A moment that cannot be read is
// left out; the error is the last one's when there is none at all.
func (t *Tool) Moments(ctx context.Context, path string, info Info, side int, dir string) (Moments, error) {
	out := Moments{tool: t, dir: dir}
	var failed error
	for i, m := range plan(info) {
		to := filepath.Join(dir, "moment-"+strconv.Itoa(i)+".nut")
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
func (m Moments) Join(ctx context.Context, quality int) (string, error) {
	var args []string
	graph := ""
	for i, f := range m.files {
		args = append(args, input(f)...)
		graph += "[" + strconv.Itoa(i) + ":v]"
	}
	graph += "concat=n=" + strconv.Itoa(len(m.files)) + ":v=1:a=0"
	to := filepath.Join(m.dir, previewFile)
	args = append(args, "-filter_complex", graph, "-frames:v", strconv.Itoa(shortFrames),
		"-c:v", "libwebp_anim", "-quality", strconv.Itoa(quality), "-loop", "0", "-threads", threads, "-f", "webp", "file:"+to)
	return to, m.tool.encode(ctx, args...)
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

// moment writes the frames of one part, as raw pictures, to the file to. The clock is
// set to nothing at the first frame, which is the keyframe's and so before
// the time sought; the count of frames ends the run.
func (t *Tool) moment(ctx context.Context, path string, info Info, m part, side int, to string) error {
	args := input(path, "-noaccurate_seek", "-ss", seconds(m.at))
	args = append(args, pictureOf(info)...)
	rate := strconv.Itoa(frameRate)
	return t.encode(ctx, append(args,
		"-vf", "setpts=PTS-STARTPTS,fps="+rate+","+scaled(info, side)+",setsar=1,format=yuv420p",
		"-frames:v", strconv.FormatInt(m.ms*frameRate/1000, 10), "-c:v", "rawvideo", "-f", "nut", "file:"+to)...)
}
