package app

import (
	"bytes"
	"encoding/base64"
	"html"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"reflib/internal/app/feature/thumbwork"
)

// What a picture dragged from a web browser is (board 136), worked out
// from what the browser carries alone: its type from its first bytes, the
// addresses it may be fetched from, and the name it is saved under. Pure.

// webType is a type of picture the app saves from a browser: how its
// first bytes begin, and the extensions that name it, the first the one it
// is saved with.
type webType struct {
	is    func(b []byte) bool
	names []string
}

// startsWith is a test of a picture's first bytes against any of heads.
func startsWith(heads ...string) func(b []byte) bool {
	return func(b []byte) bool {
		for _, h := range heads {
			if bytes.HasPrefix(b, []byte(h)) {
				return true
			}
		}
		return false
	}
}

// Extensions of the types a browser's picture may be.
const (
	extJFIF = ".jfif"
	extJPE  = ".jpe"
	extJPEG = ".jpeg"
	extGIF  = ".gif"
	extWEBP = ".webp"
	extAVIF = ".avif"
)

// webTypes are the pictures a browser's drop is saved as.
var webTypes = []webType{
	{startsWith("\x89PNG\r\n\x1a\n"), []string{thumbwork.StandInPNG}},
	{startsWith("\xFF\xD8\xFF"), []string{thumbwork.StandInJPEG, extJPEG, extJFIF, extJPE}},
	{startsWith("GIF87a", "GIF89a"), []string{extGIF}},
	{func(b []byte) bool { return len(b) >= 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP" }, []string{extWEBP}},
	{func(b []byte) bool { return len(b) > 26 && startsWith("BM")(b) }, []string{".bmp"}},
	{startsWith("II*\x00", "MM\x00*"), []string{".tif", ".tiff"}},
	{func(b []byte) bool {
		return len(b) >= 12 && string(b[4:8]) == "ftyp" && (string(b[8:12]) == "avif" || string(b[8:12]) == "avis")
	}, []string{extAVIF}},
}

// pictureType is a picture's type by its first bytes, as the extension it
// is saved with: "" for anything the app does not take as a picture.
func pictureType(b []byte) string {
	for _, t := range webTypes {
		if t.is(b) {
			return t.names[0]
		}
	}
	return ""
}

// extsOf lists the extensions that name the type saved as ext: a name
// that has one of them keeps it.
func extsOf(ext string) []string {
	for _, t := range webTypes {
		if t.names[0] == ext {
			return t.names
		}
	}
	return nil
}

// webNameMost is how many characters of a browser's name are kept.
const webNameMost = 120

// webFileName is the name a picture from a browser is saved under: the
// name the browser gives, else the last part of its address, cleaned of
// what Windows does not allow and given the extension of its type; else
// "pasted-<date>-<time>" (board 136, D3). check refuses a name the
// system would not take.
func webFileName(given, address, ext string, at time.Time, check func(string) bool) string {
	for _, n := range []string{given, nameOfAddress(address)} {
		name := withType(cleanName(n), ext)
		if name != "" && check(name) {
			return name
		}
	}
	return "pasted-" + at.Format("20060102-150405") + ext
}

// WebName is the name a browser gives a picture, else the last part of
// its address, for the label by the pointer; "" when neither names it.
func WebName(given, address string) string {
	if n := cleanName(given); n != "" {
		return n
	}
	return cleanName(nameOfAddress(address))
}

// nameOfAddress is the last part of an http or https address's path; ""
// for any other address, or one without a path.
func nameOfAddress(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	name := path.Base(u.Path)
	if name == "/" || name == "." {
		return ""
	}
	return name
}

// cleanName takes out of a name what Windows does not allow in one, and
// the dots and spaces it may not end with; at most webNameMost characters.
func cleanName(name string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(name) {
		switch {
		case r < 32 || r == utf8.RuneError:
		case strings.ContainsRune(`<>:"/\|?*`, r):
			b.WriteRune('_')
		default:
			b.WriteRune(r)
		}
	}
	out := []rune(b.String())
	if len(out) > webNameMost {
		out = out[:webNameMost]
	}
	return strings.TrimRight(string(out), ". ")
}

// withType gives a name the extension of its type: kept when it names the
// type already, put in place of another, added when it has none; "" for a
// name that is only an extension.
func withType(name, ext string) string {
	have := strings.ToLower(path.Ext(name))
	for _, e := range extsOf(ext) {
		if have == e {
			return name
		}
	}
	stem := strings.TrimSuffix(name, path.Ext(name))
	if have == "" || len(have) > 6 {
		stem = name
	}
	if strings.TrimRight(stem, ". ") == "" {
		return ""
	}
	return stem + ext
}

// fromDataAddress is the picture of a data: address with base64 content;
// nil for any other address.
func fromDataAddress(raw string) []byte {
	head, body, ok := strings.Cut(raw, ",")
	if !ok || !strings.HasPrefix(strings.ToLower(head), "data:image/") || !strings.HasSuffix(strings.ToLower(head), ";base64") {
		return nil
	}
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(body))
	if err != nil {
		return nil
	}
	return b
}

// imgSource finds the address of the first <img> of some HTML.
var imgSource = regexp.MustCompile(`(?is)<img\b[^>]*?\bsrc\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)

// htmlAddresses are the addresses of the pictures of the system's "HTML
// Format": each <img>'s, made whole against the page it came from.
func htmlAddresses(cf string) []string {
	body, source := cfHTML(cf)
	base, _ := url.Parse(source)
	var out []string
	for _, m := range imgSource.FindAllStringSubmatch(body, 8) {
		src := html.UnescapeString(m[1] + m[2] + m[3])
		if src == "" {
			continue
		}
		if u, err := url.Parse(src); err == nil && base != nil && !u.IsAbs() {
			src = base.ResolveReference(u).String()
		}
		out = append(out, src)
	}
	return out
}

// cfHTML splits the system's "HTML Format" into its HTML and the address
// of the page it came from; a text without the header is all HTML.
func cfHTML(cf string) (body, source string) {
	start, end := -1, -1
	for _, line := range strings.SplitN(cf, "\n", 12) {
		key, value, ok := strings.Cut(strings.TrimRight(line, "\r"), ":")
		if !ok {
			continue
		}
		switch key {
		case "SourceURL":
			source = value
		case "StartHTML":
			start, _ = strconv.Atoi(value)
		case "EndHTML":
			end, _ = strconv.Atoi(value)
		}
	}
	if start >= 0 && end > start && end <= len(cf) {
		return cf[start:end], source
	}
	return cf, source
}
