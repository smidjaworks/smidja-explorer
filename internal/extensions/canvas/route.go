package canvas

import (
	"path"
	"regexp"
	"strings"
)

// Prefix is where everything of an extension is served from; a component
// at Prefix<id>/component/<component>/…, an inline document at
// Prefix<id>/canvas/<token>/.
const Prefix = "/ext/"

// The two kinds of path this package serves.
const (
	kindComponent = "component"
	kindInline    = "canvas"
)

const (
	// MaxFile is the most bytes one file of a component is served with.
	MaxFile = 16 << 20
	// maxPath is the longest path below a component's folder.
	maxPath = 240
)

// Target is what a served path names: the extension, then either one of
// its manifest's components and a file below that component's folder (""
// for its entry), or an inline document by its token.
type Target struct {
	Extension string
	Component string
	Token     string
	File      string
}

var (
	// nameForm is an extension's or a component's ID, as the manifest's
	// schema has them.
	nameForm = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
	// tokenForm is an inline document's token: 32 hex digits.
	tokenForm = regexp.MustCompile(`^[0-9a-f]{32}$`)
	// partForm is one part of a file's path: letters, digits, dot, dash
	// and underscore, never starting with a dot, so no "." and no "..",
	// no colon (a stream of a file), no backslash, no space.
	partForm = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._-]*$`)
	// reserved are the names Windows keeps for devices, whatever follows
	// a dot.
	reserved = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[0-9]|lpt[0-9])(\..*)?$`)
)

// Served says whether p is a path of this package's two kinds, well formed
// or not: the route's handler answers it, and no other does.
func Served(p string) bool {
	rest, ok := strings.CutPrefix(p, Prefix)
	if !ok {
		return false
	}
	parts := strings.SplitN(rest, "/", 3)
	return len(parts) >= 2 && (parts[1] == kindComponent || parts[1] == kindInline)
}

// Parse reads a served path, as the request's URL has it (decoded). False
// for anything but a component's file or an inline document: an ID that is
// no ID, a part that would leave the folder or name a device, a path the
// folder's entry would not be reached by.
func Parse(p string) (Target, bool) {
	rest, ok := strings.CutPrefix(p, Prefix)
	if !ok || len(p) > maxPath*2 {
		return Target{}, false
	}
	parts := strings.Split(rest, "/")
	if len(parts) < 4 || !nameForm.MatchString(parts[0]) || strings.Contains(parts[0], "..") {
		return Target{}, false
	}
	switch parts[1] {
	case kindInline:
		if len(parts) != 4 || !tokenForm.MatchString(parts[2]) || parts[3] != "" {
			return Target{}, false
		}
		return Target{Extension: parts[0], Token: parts[2]}, true
	case kindComponent:
		file, ok := filePath(parts[3:])
		if !ok || !nameForm.MatchString(parts[2]) {
			return Target{}, false
		}
		return Target{Extension: parts[0], Component: parts[2], File: file}, true
	}
	return Target{}, false
}

// filePath is the file the parts after a component's ID name, "" for the
// entry (a path ending at the folder); false when a part is not a plain
// name.
func filePath(parts []string) (string, bool) {
	if len(parts) == 1 && parts[0] == "" {
		return "", true
	}
	for _, part := range parts {
		if !partForm.MatchString(part) || strings.HasSuffix(part, ".") || reserved.MatchString(part) {
			return "", false
		}
	}
	file := strings.Join(parts, "/")
	return file, len(file) <= maxPath
}

// URL is the address of a component's folder, where its entry is served.
func URL(extension, component string) string {
	return Prefix + extension + "/" + kindComponent + "/" + component + "/"
}

// InlineURL is the address of an inline document.
func InlineURL(extension, token string) string {
	return Prefix + extension + "/" + kindInline + "/" + token + "/"
}

// InFolder is the path, below the extension's folder, of the file a
// target names: beside the component's entry or below it, never above.
// False when the entry itself is no plain path, or the file leads out of
// the entry's folder.
func InFolder(entry, file string) (string, bool) {
	entry = path.Clean(strings.ReplaceAll(entry, `\`, "/"))
	if entry == "." || path.IsAbs(entry) || strings.HasPrefix(entry, "../") || entry == ".." {
		return "", false
	}
	if file == "" {
		return entry, true
	}
	dir := path.Dir(entry)
	name := path.Join(dir, strings.ReplaceAll(file, `\`, "/"))
	if dir != "." && !strings.HasPrefix(name, dir+"/") || strings.HasPrefix(name, "../") || name == ".." || path.IsAbs(file) {
		return "", false
	}
	return name, true
}

// Header is one header of an answer.
type Header struct{ Name, Value string }

// Headers are the headers of every answer of the route, a refusal's too
// (core/canvas.md §2). origin is the scheme and host the request came to
// ("http://wails.localhost") and folder the served path of the component's
// folder or of the inline document: the policy's "self" is written out as
// that folder, so a component loads nothing of the app's own routes or of
// another component; with no origin known it loads nothing but what is
// inline. The sandbox is said again here, so the document is closed
// whatever frames it: scripts, and nothing else (no same origin, no forms,
// no pop-ups, no top navigation). No policy of the frame stops it going
// elsewhere itself; the page's (PagePolicy) does. Its names are not looked
// up ahead either (X-DNS-Prefetch-Control).
func Headers(origin, folder string) []Header {
	self := ""
	if origin != "" && strings.HasPrefix(folder, Prefix) && strings.HasSuffix(folder, "/") {
		self = origin + folder + " "
	}
	csp := "default-src 'none'; " +
		"script-src " + self + "'unsafe-inline'; " +
		"style-src " + self + "'unsafe-inline'; " +
		"img-src " + self + "data: blob:; " +
		"font-src " + self + "data:; " +
		"connect-src 'none'; base-uri 'none'; form-action 'none'; " +
		"sandbox allow-scripts"
	return []Header{
		{"Content-Security-Policy", csp},
		{"X-Content-Type-Options", "nosniff"},
		{"Referrer-Policy", "no-referrer"},
		{"X-DNS-Prefetch-Control", "off"},
		{"Cache-Control", "no-store"},
	}
}

// Folder is the served folder a target's policy is written for.
func (t Target) Folder() string {
	if t.Token != "" {
		return InlineURL(t.Extension, t.Token)
	}
	return URL(t.Extension, t.Component)
}

// types are the files a component's folder is served: by ending, as what.
// Anything else is not served: no program, no archive, no map of sources.
var types = map[string]string{
	".html":  "text/html; charset=utf-8",
	".htm":   "text/html; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".mjs":   "text/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".json":  "application/json",
	".txt":   "text/plain; charset=utf-8",
	".svg":   "image/svg+xml",
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".jpeg":  "image/jpeg",
	".webp":  "image/webp",
	".gif":   "image/gif",
	".avif":  "image/avif",
	".woff":  "font/woff",
	".woff2": "font/woff2",
	".ttf":   "font/ttf",
	".otf":   "font/otf",
}

// TypeHTML is the type of a component's document.
const TypeHTML = "text/html; charset=utf-8"

// TypeOf is the type a file is served as, by its ending; false for a file
// that is not served.
func TypeOf(file string) (string, bool) {
	t, ok := types[strings.ToLower(path.Ext(file))]
	return t, ok
}
