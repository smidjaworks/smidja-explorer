//go:build !windows

package platform

import (
	"io/fs"
	"os"
	"strings"
	"time"

	"reflib/internal/contracts"
)

// native is the placeholder for systems without an implementation yet
// (Linux is planned, see docs/plan.md). Browsing works; the rest reports
// ErrNotImplemented.
type native struct{}

func newNative() contracts.Platform { return native{} }

// Created falls back to the modified time: most of these systems do not
// record when a file landed on disk in what a listing returns.
func Created(info fs.FileInfo) time.Time { return info.ModTime() }

// Hidden reports whether a listing entry is a dot file.
func Hidden(info fs.FileInfo) bool { return strings.HasPrefix(info.Name(), ".") }

func (native) Places() ([]contracts.Place, error) {
	return append(knownDirs(), contracts.Place{Kind: "drive", Name: "/", Path: "/"}), nil
}

func (native) ReadOrigin(string) (contracts.Origin, bool, error) {
	return contracts.Origin{}, false, nil
}

func (native) Activity([]int) (contracts.Activity, error) {
	return contracts.Activity{GPUUtil: -1, GPUMemFreeMB: -1}, nil
}

func (native) LowerPriority(int) error              { return ErrNotImplemented }
func (native) FileIcon(string, int) ([]byte, error) { return nil, ErrNotImplemented }
func (native) Trash([]string) error                 { return ErrNotImplemented }
func (native) RevealInFileManager(string) error     { return ErrNotImplemented }
func (native) BindLifetime(int) error               { return ErrNotImplemented }
func (native) DriveKind(string) (string, error)     { return "fixed", nil }

func (native) CreatedTime(path string) (time.Time, error) {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}, err
	}
	return info.ModTime(), nil
}
