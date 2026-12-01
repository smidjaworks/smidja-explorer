//go:build windows

package platform

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/contracts"

	"golang.org/x/sys/windows"
)

func TestReadOriginFromZoneIdentifier(t *testing.T) {
	file := filepath.Join(t.TempDir(), "pic.png")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	zone := "[ZoneTransfer]\r\nZoneId=3\r\nReferrerUrl=https://example.test/post/1\r\nHostUrl=https://cdn.example.test/pic.png\r\n"
	if err := os.WriteFile(file+":Zone.Identifier", []byte(zone), 0o644); err != nil {
		t.Skipf("this volume has no alternate data streams: %v", err)
	}
	o, ok, err := NewFiles().ReadOrigin(context.Background(), file)
	if err != nil || !ok || o.Zone != 3 || o.HostURL != "https://cdn.example.test/pic.png" || o.ReferrerURL != "https://example.test/post/1" {
		t.Errorf("got %+v ok=%v err=%v", o, ok, err)
	}
}

func TestReadOriginWithoutStream(t *testing.T) {
	file := filepath.Join(t.TempDir(), "plain.png")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	o, ok, err := NewFiles().ReadOrigin(context.Background(), file)
	if err != nil || ok || o != (contracts.Origin{}) {
		t.Errorf("got %+v ok=%v err=%v", o, ok, err)
	}
}

// A drive that keeps no streams refuses the stream's name: the file has
// no recorded origin, while other errors and a file not there stay errors.
func TestOriginErrorOnDrivesWithoutStreams(t *testing.T) {
	file := filepath.Join(t.TempDir(), "a.png")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	gone := filepath.Join(t.TempDir(), "gone.png")
	open := func(errno windows.Errno) error {
		return &fs.PathError{Op: "open", Path: file + ":Zone.Identifier", Err: errno}
	}
	tests := []struct {
		name   string
		path   string
		err    error
		isNone bool
	}{
		{"no stream", file, open(windows.ERROR_FILE_NOT_FOUND), true},
		{"invalid name", file, open(windows.ERROR_INVALID_NAME), true},
		{"not supported", file, open(windows.ERROR_NOT_SUPPORTED), true},
		{"invalid parameter", file, open(windows.ERROR_INVALID_PARAMETER), true},
		{"invalid name, file not there", gone, open(windows.ERROR_INVALID_NAME), false},
		{"access denied", file, open(windows.ERROR_ACCESS_DENIED), false},
		{"drive not ready", file, open(windows.ERROR_NOT_READY), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := originError(tt.path, tt.err); (got == nil) != tt.isNone {
				t.Errorf("originError = %v, want no origin %v", got, tt.isNone)
			}
		})
	}
}
