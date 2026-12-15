package previews

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"reflib/internal/datafiles"

	c "reflib/internal/contracts"
)

// The endings of a picture's file.
const (
	endJPEG = ".jpg"
	endPNG  = ".png"
)

// nameOf is the name of a picture's file:
// <file ID>_<size>_<time>_<version>_<width>x<height><ending>, the size and
// the time in base 36. What has no picture is an empty file ending in why.
func nameOf(file c.FileID, p Picture, data []byte) string {
	ending := endPNG
	switch {
	case p.None != "":
		ending = "." + string(p.None)
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8}):
		ending = endJPEG
	}
	return fmt.Sprintf("%d_%s_%s_%d_%dx%d%s", file, strconv.FormatInt(p.Size, 36),
		strconv.FormatInt(p.ModTime, 36), p.Version, p.Width, p.Height, ending)
}

// parse reads a name nameOf made; false for any other.
func parse(name string) (c.FileID, entry, bool) {
	if !datafiles.PreviewFile(name) {
		return 0, entry{}, false
	}
	ending := filepath.Ext(name)
	parts := strings.Split(strings.TrimSuffix(name, ending), "_")
	width, height, _ := strings.Cut(parts[4], "x")
	e := entry{name: name}
	var id, version, w, h int64
	for _, n := range []struct {
		to   *int64
		text string
		base int
	}{{&id, parts[0], 10}, {&e.Size, parts[1], 36}, {&e.ModTime, parts[2], 36}, {&version, parts[3], 10}, {&w, width, 10}, {&h, height, 10}} {
		v, err := strconv.ParseInt(n.text, n.base, 64)
		if err != nil {
			return 0, entry{}, false
		}
		*n.to = v
	}
	e.Version, e.Width, e.Height = int(version), int(w), int(h)
	if ending != endJPEG && ending != endPNG {
		e.None = None(strings.TrimPrefix(ending, "."))
	}
	return c.FileID(id), e, true
}
