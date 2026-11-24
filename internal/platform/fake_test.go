package platform

import (
	"bytes"
	"errors"
	"image/png"
	"testing"
)

func TestFake(t *testing.T) {
	f := NewFake()
	f.DriveKinds[`Z:\`] = "network"
	f.DriveKinds[`Z:\local`] = "fixed"

	for path, want := range map[string]string{`C:\pics`: "fixed", `Z:\share`: "network", `Z:\local\x`: "fixed"} {
		if got, _ := f.DriveKind(path); got != want {
			t.Errorf("DriveKind(%s) = %s, want %s", path, got, want)
		}
	}
	if err := f.Trash([]string{"a", "b"}); err != nil || len(f.Trashed) != 2 {
		t.Errorf("Trash: %v, %v", err, f.Trashed)
	}
	if err := f.Open(`C:\pics\a.png`); err != nil || len(f.Opened) != 1 || f.Opened[0] != `C:\pics\a.png` {
		t.Errorf("Open: %v, %v", err, f.Opened)
	}
	f.Err = errors.New("refused")
	if err := f.Open("b"); err == nil || len(f.Opened) != 1 {
		t.Errorf("Open with an error set: %v, %v", err, f.Opened)
	}
	f.Err = nil
	icon, _ := f.FileIcon(".png", 16)
	if _, err := png.Decode(bytes.NewReader(icon)); err != nil {
		t.Errorf("FileIcon is not a PNG: %v", err)
	}
}
