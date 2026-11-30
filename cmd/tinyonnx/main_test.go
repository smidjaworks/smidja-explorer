package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// The committed files are what the generator writes: a change to it is
// followed by running it again.
func TestTheCommittedFilesAreTheGeneratorsOutput(t *testing.T) {
	all, err := files()
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range all {
		got, err := os.ReadFile(filepath.Join("..", "..", "worker", "testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("worker/testdata/%s differs from the generator's output: run go run ./cmd/tinyonnx", name)
		}
	}
}
