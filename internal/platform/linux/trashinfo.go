package linux

import (
	"errors"
	"net/url"
	"path"
	"strings"
	"time"
	"unicode/utf8"
)

// infoExt ends the name of every file in a trash's info folder.
const infoExt = ".trashinfo"

// dateLayout is the DeletionDate's form: local time, to the second.
const dateLayout = "2006-01-02T15:04:05"

// maxName is the longest name a file may have in the trash, so that its
// .trashinfo's name still fits the 255 bytes a name may have.
const maxName = 255 - len(infoExt)

// trashInfo is one .trashinfo: where the file was and when it left.
type trashInfo struct {
	// Path is where the file was: absolute, or relative to the topdir of
	// the trash that holds it.
	Path    string
	Deleted time.Time
}

// errNotTrashInfo is a file in the info folder that is no .trashinfo.
var errNotTrashInfo = errors.New("not a trash info file")

// text is the .trashinfo's content.
func (i trashInfo) text() []byte {
	return []byte("[Trash Info]\nPath=" + escapePath(i.Path) +
		"\nDeletionDate=" + i.Deleted.Format(dateLayout) + "\n")
}

// parseInfo reads a .trashinfo; its DeletionDate is a time in loc.
func parseInfo(text []byte, loc *time.Location) (trashInfo, error) {
	var out trashInfo
	var path, date string
	group := ""
	for line := range strings.Lines(string(text)) {
		line = strings.TrimRight(line, "\r\n")
		if strings.HasPrefix(line, "[") {
			group = line
			continue
		}
		key, value, _ := strings.Cut(line, "=")
		switch {
		case group != "[Trash Info]":
		case key == "Path" && path == "":
			path = value
		case key == "DeletionDate" && date == "":
			date = value
		}
	}
	p, err := url.PathUnescape(path)
	if err != nil || p == "" || len(date) < len(dateLayout) {
		return out, errNotTrashInfo
	}
	when, err := time.ParseInLocation(dateLayout, date[:len(dateLayout)], loc)
	if err != nil {
		return out, errNotTrashInfo
	}
	return trashInfo{Path: p, Deleted: when}, nil
}

// escapePath percent-encodes a path as the specification's Path wants it:
// every byte but the unreserved ones and the slash.
func escapePath(p string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := range len(p) {
		c := p[i]
		if unreserved(c) {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}

// unreserved reports whether a byte stands for itself in a Path.
func unreserved(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' ||
		strings.IndexByte("-._~/", c) >= 0
}

// trashName is the name a file called base is given in the trash at the
// try-th attempt: base itself first, then with a tag before its ending
// ("a.2.jpg"), always short enough for its .trashinfo's name to fit.
func trashName(base, tag string) string {
	stem, ext := base, path.Ext(base)
	if ext == base || len(ext) > 32 {
		ext = ""
	}
	stem = strings.TrimSuffix(stem, ext)
	if tag != "" {
		ext = "." + tag + ext
	}
	return cutName(stem, maxName-len(ext)) + ext
}

// cutName shortens s to at most n bytes, never inside a character.
func cutName(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}
