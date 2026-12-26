package main

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// imageName is the image; its tag is of the files it is built from.
const imageName = "smidja-explorer-tests"

// imageFiles is what the image is built from, by the name the Dockerfile copies.
var imageFiles = []struct{ as, from string }{
	{"Dockerfile", "build/tests/Dockerfile"},
	{"go.mod", "go.mod"},
	{"go.sum", "go.sum"},
}

// dockerWait is how long the engine has to say what it is: one that hangs
// takes the question and never answers it.
const dockerWait = 30 * time.Second

// dockerReady says why no container can run, nil when one can.
func dockerReady(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, dockerWait)
	defer cancel()
	out, err := exec.CommandContext(ctx, "docker", "info", "--format", "{{.OSType}}").Output()
	if err != nil || strings.TrimSpace(string(out)) != "linux" {
		return errors.New("no Docker engine with Linux containers answers: start Docker, or run the tests on this computer with wails3 task test:host")
	}
	return nil
}

// image is the runner's image, built first when these files have none yet.
func image(ctx context.Context, root string) (string, error) {
	recipe, tag, err := recipeOf(root)
	if err != nil {
		return "", err
	}
	name := imageName + ":" + tag
	if exec.CommandContext(ctx, "docker", "image", "inspect", name).Run() == nil {
		return name, nil
	}
	fmt.Println("dockertest: building", name, "(once per change of its Dockerfile or of the packages)")
	build := exec.CommandContext(ctx, "docker", "build", "--progress", "plain", "-t", name, "-")
	var out bytes.Buffer
	build.Stdin, build.Stdout, build.Stderr = recipe, &out, &out
	if err := build.Run(); err != nil {
		return "", fmt.Errorf("the image did not build: %w\n%s", err, out.String())
	}
	return name, nil
}

// recipeOf is the image's build context as a tar, and its hash as the tag.
func recipeOf(root string) (io.Reader, string, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, f := range imageFiles {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f.from)))
		if err != nil {
			return nil, "", err
		}
		if err := put(tw, f.as, bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")), time.Time{}); err != nil {
			return nil, "", err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, "", err
	}
	return &buf, fmt.Sprintf("%x", sha256.Sum256(buf.Bytes()))[:12], nil
}

// put writes one file into a tar with its time, to the nanosecond; the zero
// time for the image's, so the same files make the same tar.
func put(tw *tar.Writer, name string, data []byte, at time.Time) error {
	mode := int64(0o644)
	if strings.HasSuffix(name, ".sh") {
		mode = 0o755
	}
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: mode, Size: int64(len(data)), ModTime: at, Format: tar.FormatPAX}); err != nil {
		return err
	}
	_, err := tw.Write(data)
	return err
}
