package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	osprogram "reflib/internal/platform/program"
)

// clipsDrawn are the clips of the videos' live check, each by what ffmpeg
// draws: a long and a short one, one filmed upright, and one of sound alone.
var clipsDrawn = []struct {
	name string
	args string
}{
	{"a_zoom.mp4", "-f lavfi -i mandelbrot=size=1280x720:rate=24 -t 8 -pix_fmt yuv420p"},
	{"b_counting.mkv", "-f lavfi -i testsrc2=size=640x480:rate=24 -t 84 -pix_fmt yuv420p"},
	{"c_upright.mov", "-f lavfi -i gradients=size=720x1280:rate=24:speed=0.05 -t 12 -pix_fmt yuv420p"},
	{"d_sound_only.mp4", "-f lavfi -i sine=duration=5 -c:a aac"},
}

// clips has the host's ffmpeg draw the clips into library/clips of -out, with
// one that is no video, and puts ffmpeg and ffprobe in fixture/ffmpeg, where
// the check's PATH has the app find them: the sandbox has neither.
func clips(args []string) error {
	fs := flag.NewFlagSet("clips", flag.ContinueOnError)
	out := fs.String("out", "", "the folder of the check, which gets library/clips and fixture/ffmpeg")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out == "" {
		return errors.New("clips: -out is required")
	}
	folder, tools := filepath.Join(*out, "library", "clips"), filepath.Join(*out, "fixture", "ffmpeg")
	for _, dir := range []string{folder, tools} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	for _, name := range []string{"ffmpeg", "ffprobe"} {
		if err := copyProgram(name, tools); err != nil {
			return err
		}
	}
	for _, c := range clipsDrawn {
		line := append(strings.Fields("-nostdin -hide_banner -v error -y "+c.args), filepath.Join(folder, c.name))
		if said, err := exec.Command("ffmpeg", line...).CombinedOutput(); err != nil {
			return fmt.Errorf("drawing %s: %w: %s", c.name, err, said)
		}
	}
	return os.WriteFile(filepath.Join(folder, "e_broken.mp4"), []byte("no video at all"), 0o600)
}

// copyProgram copies a program on PATH into dir, unless it is there.
func copyProgram(name, dir string) error {
	to := filepath.Join(dir, osprogram.File(name))
	if _, err := os.Stat(to); err == nil {
		return nil
	}
	from, err := exec.LookPath(name)
	if err != nil {
		return fmt.Errorf("the videos' check needs %s on PATH: %w", name, err)
	}
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o755)
}
