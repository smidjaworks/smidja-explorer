package video

import (
	"context"
	"fmt"
	"math"
	"strconv"
)

// frameSide is the longest side of a still: enough for the viewer's large
// picture, and no more of an 8K frame is written to the disk.
const frameSide = 2048

// Frame writes one frame of the video at path to the JPEG file to: a tenth
// of the way in, past a black beginning, or the first when there is none
// there, as in a video of one frame.
func (t *Tool) Frame(ctx context.Context, path string, info Info, to string) error {
	at := info.DurationMs / 10
	err := t.frameAt(ctx, path, info, at, to)
	if err != nil && ctx.Err() == nil && at > 0 {
		err = t.frameAt(ctx, path, info, 0, to)
	}
	return err
}

// frameAt writes the frame at a time of the video.
func (t *Tool) frameAt(ctx context.Context, path string, info Info, at int64, to string) error {
	args := input(path, "-ss", seconds(at))
	args = append(args, pictureOf(info)...)
	return t.encode(ctx, append(args,
		"-vf", scaled(info, frameSide)+":out_range=full,setsar=1,format=yuvj420p",
		"-frames:v", "1", "-q:v", "3", "-f", "mjpeg", "file:"+to)...)
}

// pictureOf picks the video's picture and nothing else of the file.
func pictureOf(info Info) []string {
	return []string{"-map", "0:" + strconv.Itoa(info.Stream), "-an", "-sn", "-dn", "-map_metadata", "-1", "-threads", threads}
}

// scaled is the filter that draws the video within a square of side pixels,
// never larger than it is, its sides even as the encoders ask.
func scaled(info Info, side int) string {
	w, h := float64(info.Width), float64(info.Height)
	k := min(1, float64(side)/max(w, h))
	return fmt.Sprintf("scale=%d:%d", even(w*k), even(h*k))
}

// even is the nearest even number, 2 at least.
func even(x float64) int { return max(2, 2*int(math.Round(x/2))) }

// seconds is a time as ffmpeg reads it.
func seconds(ms int64) string { return strconv.FormatFloat(float64(ms)/1000, 'f', 3, 64) }
