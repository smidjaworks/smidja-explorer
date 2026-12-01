package models

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestAPartIsOpenedAgainWhereItStopped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "model.onnx")
	p, size, err := openPart(path)
	if err != nil || size != 0 {
		t.Fatalf("a new part: %d bytes, %v", size, err)
	}
	if _, err := io.WriteString(p.File(), "abc"); err != nil {
		t.Fatal(err)
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	p, size, err = openPart(path)
	if err != nil || size != 3 {
		t.Fatalf("the part again: %d bytes, %v", size, err)
	}
	if _, err := io.WriteString(p.File(), "def"); err != nil {
		t.Fatal(err)
	}
	if err := p.Finish(); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "abcdef" {
		t.Errorf("the whole file: %q, %v", got, err)
	}
	if _, _, err := openPart(path); !errors.Is(err, errPartExists) {
		t.Errorf("a part of a whole file: %v", err)
	}
}

func TestAnAbandonedPartIsGone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "model.onnx")
	p, _, err := openPart(path)
	if err != nil {
		t.Fatal(err)
	}
	p.Abandon()
	if _, err := os.Stat(path + ".part"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the part is still there: %v", err)
	}
}
