package linux

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// mounts is the running system's volumes, read from the files themselves.
type mounts struct{}

// device is the device of path, or of its nearest folder that exists.
func (mounts) device(path string) (uint64, error) {
	p, err := existing(path)
	if err != nil {
		return 0, err
	}
	return deviceOf(p)
}

// top climbs from path's folder while the folder above is on the same
// device: the last one is where the mount is.
func (mounts) top(path string) (string, error) {
	dir, err := existing(filepath.Dir(path))
	if err != nil {
		return "", err
	}
	dev, err := deviceOf(dir)
	if err != nil {
		return "", err
	}
	for {
		up := filepath.Dir(dir)
		if up == dir {
			return dir, nil
		}
		if !onDevice(up, dev) {
			return dir, nil
		}
		dir = up
	}
}

// onDevice reports whether path is on dev; a folder that cannot be read is
// taken as the edge of the mount.
func onDevice(path string, dev uint64) bool {
	d, err := deviceOf(path)
	return err == nil && d == dev
}

// deviceOf is the device a file or folder is on, a link's own.
func deviceOf(path string) (uint64, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return 0, err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, errors.ErrUnsupported
	}
	return st.Dev, nil
}

// ownerOf is the user who owns what a listing read.
func ownerOf(info fs.FileInfo) int {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return int(st.Uid)
	}
	return -1
}

// existing is path, or its nearest folder that exists.
func existing(path string) (string, error) {
	for p := path; ; p = filepath.Dir(p) {
		_, err := os.Lstat(p)
		if err == nil || !errors.Is(err, fs.ErrNotExist) {
			return p, err
		}
		if filepath.Dir(p) == p {
			return "", err
		}
	}
}

// realPath is path with every link on the way to it followed, the file
// itself left as it is; a part that does not exist yet stays as written.
func realPath(path string) (string, error) {
	dir, err := existing(filepath.Dir(path))
	if err != nil {
		return "", err
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	rest, err := filepath.Rel(dir, path)
	if err != nil {
		return "", err
	}
	return filepath.Join(real, rest), nil
}
