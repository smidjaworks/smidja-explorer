// Package video reads videos with ffmpeg and ffprobe: the length and the
// frame size, one frame for the thumbnail, and the short preview a tile
// plays (ADR 0082). It finds the two programs and holds every argument they
// are given; it reads and writes no file itself and imports contracts and the
// platform's program names alone.
//
// A video is an untrusted file, so each run is a process of its own with a
// cap on its memory (contracts.Programs.StartInJob), stopped when the
// caller's ctx ends. Its errors are the worker's codes
// (contracts.WorkerError): no_preview for a file of sound alone,
// decode_failed for a damaged one or one that is no video, not_found. An
// error without a code is not the file's: the program did not start, or the
// disk was full.
//
// Files:
//   - video.go: Tool, Find, and the run of a program.
//   - probe.go: Probe, what ffprobe says of a file.
//   - frame.go: Frame, the still.
//   - preview.go: Moments, the pieces a preview shows, and the animation joined of them.
package video

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/platform/program"
)

// The programs, as Programs.FindProgram names them.
const (
	ffmpeg  = "ffmpeg"
	ffprobe = "ffprobe"
)

// Where a Tool's programs come from.
type Source string

const (
	FromPack Source = "pack" // the video pack the app fetched
	FromPath Source = "path" // the owner's own, on PATH
)

const (
	memoryCap   = 2 << 30         // of one run, all of its memory
	threads     = "2"             // of each decoder and encoder
	outputLimit = 1 << 20         // what is kept of a run's output
	versionWait = 5 * time.Second // to say its version
)

// errNotStarted: the program could not be started, which says nothing of the
// file it was to read.
var errNotStarted = errors.New("the program could not be started")

// ErrNoTool: no ffmpeg and ffprobe that run were found.
var ErrNoTool = errors.New("no ffmpeg is found")

// Tool is the two programs, found and known to run.
type Tool struct {
	FFmpeg, FFprobe string // their paths
	Version         string // as ffmpeg writes it: "8.0.1", "n8.1-12-g…"
	Source          Source

	programs c.Programs
}

// versionLine is the first line of ffmpeg -version.
var versionLine = regexp.MustCompile(`(?m)^ffmpeg version (\S+)`)

// Release is the release in the version, without what a build adds to it:
// "8.1.3" of "n8.1.3-1018-g945159fc5b-20261130" and "8.0.1" of
// "8.0.1-full_build". A build of no release keeps its whole version.
func (t *Tool) Release() string {
	release, _, _ := strings.Cut(strings.TrimPrefix(t.Version, "n"), "-")
	if release == "" || release[0] < '0' || release[0] > '9' {
		return t.Version
	}
	return release
}

// Find finds both programs in packDir when the video pack is there ("" for
// no pack), else on PATH. Both come from one place, and ffmpeg must say its
// version; ErrNoTool when neither place has them.
func Find(ctx context.Context, programs c.Programs, packDir string) (*Tool, error) {
	var why error
	for _, from := range []Source{FromPack, FromPath} {
		if from == FromPack && packDir == "" {
			continue
		}
		t, err := find(ctx, programs, from, packDir)
		if err == nil {
			return t, nil
		}
		why = errors.Join(why, err)
	}
	return nil, errors.Join(ErrNoTool, why)
}

// find finds both programs in one place.
func find(ctx context.Context, programs c.Programs, from Source, packDir string) (*Tool, error) {
	t := &Tool{Source: from, programs: programs}
	for name, path := range map[string]*string{ffmpeg: &t.FFmpeg, ffprobe: &t.FFprobe} {
		at := ""
		if from == FromPack {
			at = filepath.Join(packDir, program.File(name)) // a path is taken as it is given
		}
		found, err := programs.FindProgram(name, at)
		if err != nil {
			return nil, err
		}
		if found.StoreAlias {
			return nil, fmt.Errorf("%s: %w", name, c.ErrProgramNotFound)
		}
		*path = found.Path
	}
	ctx, cancel := context.WithTimeout(ctx, versionWait)
	defer cancel()
	out, err := programs.ProgramOutput(ctx, t.FFmpeg, "-version")
	if err != nil {
		return nil, fmt.Errorf("ask %s its version: %w", t.FFmpeg, err)
	}
	m := versionLine.FindStringSubmatch(out)
	if m == nil {
		return nil, fmt.Errorf("%s does not say its version", t.FFmpeg)
	}
	t.Version = m[1]
	return t, nil
}

// input are the arguments that open a file: by the file protocol alone, so
// a playlist in it reads nothing elsewhere, and under a name no option or
// protocol can hide in. before go in front of it, such as a place to seek.
func input(path string, before ...string) []string {
	args := append([]string{"-threads", threads, "-protocol_whitelist", "file"}, before...)
	return append(args, "-i", "file:"+path)
}

// encode runs ffmpeg with the arguments of a run, writing over a file there.
// A run that writes nothing is an error, which ffmpeg alone would not say.
// An error of the computer's, not the file's, has no code of the worker's:
// the file is tried again later.
func (t *Tool) encode(ctx context.Context, args ...string) error {
	out, err := t.run(ctx, t.FFmpeg, append([]string{"-nostdin", "-hide_banner", "-v", "error", "-y", "-abort_on", "empty_output"}, args...))
	switch {
	case err == nil || ctx.Err() != nil || errors.Is(err, errNotStarted):
		return err
	case bytes.Contains(out, []byte(diskFull)):
		return fmt.Errorf("ffmpeg: %s: %w", diskFull, err)
	}
	return fail(c.ErrDecodeFailed, "ffmpeg: "+firstLine(out))
}

// diskFull is how ffmpeg says that what it writes has no room.
const diskFull = "No space left on device"

// run runs a program to its end and gives its output. ctx's end stops it
// and is the error.
func (t *Tool) run(ctx context.Context, program string, args []string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var out bounded
	job, err := t.programs.StartInJob(c.JobStart{
		Path: program, Args: args, Out: &out, MemoryBytes: memoryCap, Processes: 1,
	})
	if err != nil {
		return nil, fmt.Errorf("start %s: %w: %w", program, errNotStarted, err)
	}
	select {
	case <-job.Done():
	case <-ctx.Done():
		job.Stop()
		<-job.Done() // its file is let go before the caller cleans up
		return nil, ctx.Err()
	}
	return out.Bytes(), job.Err()
}

// bounded keeps the first outputLimit bytes written and drops the rest. The
// run writes to it until Done, the caller reads it after.
type bounded struct{ bytes.Buffer }

var _ io.Writer = (*bounded)(nil)

func (b *bounded) Write(p []byte) (int, error) {
	b.Buffer.Write(p[:min(len(p), outputLimit-b.Len())])
	return len(p), nil
}

// fail is an error of a file, by the worker's codes.
func fail(code, message string) error { return &c.WorkerError{Code: code, Message: message} }

// firstLine is the first line of what a program wrote.
func firstLine(out []byte) string {
	line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	return strings.TrimSpace(line)
}
