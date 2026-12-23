package main

import (
	"archive/tar"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// defaultCPUs is how many processors a container may use, so a run leaves
// the computer to its owner; SMIDJA_TEST_CPUS says another number.
const defaultCPUs = 8

// notStarted is what docker run answers when no container was started.
const notStarted = 125

// box is the script of a run: it unpacks the tree from the standard input,
// which then stays open as long as dockertest lives. When it ends, as when
// the run is stopped, everything in the container is ended, so none runs on
// unseen and keeps the next one waiting.
const box = `tar -xf - && exec 3<&0 && { (cat <&3 >/dev/null; kill -9 -1) & } && exec 3<&- && exec "$@" </dev/null`

// inBox runs a command in a fresh container over the working tree, when its
// turn comes: a container's name is taken once, so runs go one after the
// other, whichever checkout started them.
func inBox(ctx context.Context, root string, command []string) error {
	if err := dockerReady(ctx); err != nil {
		return err
	}
	img, err := image(ctx, root)
	if err != nil {
		return err
	}
	name := imageName + "-run"
	for said := false; ; {
		if running(ctx, name) {
			if !said {
				fmt.Println("dockertest: waiting for another run to end:", name)
				said = true
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(2 * time.Second):
			}
			continue
		}
		err := oneRun(ctx, root, dockerArgs(name, img, cpus(), command))
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == notStarted && running(ctx, name) {
			continue // another run took the name between the look and the start
		}
		return err
	}
}

// dockerArgs is the docker run of a command. The scratch files are in memory;
// Go's build cache is the one thing kept from run to run.
func dockerArgs(name, img string, cpus int, command []string) []string {
	args := []string{
		"run", "--rm", "-i", "--init", "--name", name, "--cpus", strconv.Itoa(cpus),
		"--tmpfs", "/tmp:exec", "-v", imageName + "-gocache:/root/.cache/go-build",
		img, "sh", "-c", box, "sh",
	}
	return append(args, command...)
}

func cpus() int {
	if n, err := strconv.Atoi(os.Getenv("SMIDJA_TEST_CPUS")); err == nil && n > 0 {
		return n
	}
	return defaultCPUs
}

func running(ctx context.Context, name string) bool {
	out, err := exec.CommandContext(ctx, "docker", "ps", "-q", "--filter", "name=^/"+name+"$").Output()
	return err == nil && strings.TrimSpace(string(out)) != ""
}

// oneRun starts the container and hands it the tree; the pipe is closed only
// once the container has ended.
func oneRun(ctx context.Context, root string, args []string) error {
	run := exec.CommandContext(ctx, "docker", args...)
	run.Stdout, run.Stderr = os.Stdout, os.Stderr
	in, err := run.StdinPipe()
	if err != nil {
		return err
	}
	if err := run.Start(); err != nil {
		return err
	}
	sent := make(chan error, 1)
	go func() { sent <- writeTree(ctx, in, root) }()
	err = run.Wait()
	if treeErr := <-sent; err == nil {
		return treeErr
	}
	return err // it ended before it read the tree: its own error says why
}

// treeFiles is the working tree, by paths from root: the files git tracks
// and the new ones, not what .gitignore names.
func treeFiles(ctx context.Context, root string) ([]string, error) {
	git := exec.CommandContext(ctx, "git", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	git.Dir = root
	out, err := git.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w", err)
	}
	return strings.Split(strings.TrimRight(string(out), "\x00"), "\x00"), nil
}

// writeTree writes the working tree as a tar.
func writeTree(ctx context.Context, to io.Writer, root string) error {
	names, err := treeFiles(ctx, root)
	if err != nil {
		return err
	}
	sized := &counted{to: to}
	tw := tar.NewWriter(sized)
	for _, name := range names {
		if err := putFile(tw, root, name); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	// GNU tar reads whole records: with the pipe kept open it would wait for the rest of a short one.
	_, err = to.Write(make([]byte, (tarRecord-sized.n%tarRecord)%tarRecord))
	return err
}

// putFile writes one file of the tree with the time it was changed: by its
// size and that, go test tells whether a file a test read is still the one
// its kept result was made with. One deleted and not yet in a commit is left out.
func putFile(tw *tar.Writer, root, name string) error {
	path := filepath.Join(root, filepath.FromSlash(name))
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return put(tw, name, data, info.ModTime())
}

// tarRecord is how much GNU tar reads at a time.
const tarRecord = 20 * 512

// counted counts what is written through it.
type counted struct {
	to io.Writer
	n  int
}

func (c *counted) Write(p []byte) (int, error) {
	n, err := c.to.Write(p)
	c.n += n
	return n, err
}
