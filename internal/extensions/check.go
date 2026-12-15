package extensions

import (
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
)

// Finding is one thing the manifest's checks found: a code for the
// interface's words, where in the manifest (a JSON path, "" for the whole),
// the value concerned (a permission, a file, a hook, a language:key), and
// whether it is only a warning. Anything else refuses the manifest.
type Finding struct {
	Code    string
	Path    string
	Detail  string
	Warning bool
}

func (f Finding) String() string {
	s := f.Code
	if f.Path != "" {
		s = f.Path + ": " + s
	}
	if f.Detail != "" {
		s += " (" + f.Detail + ")"
	}
	return s
}

// The findings' codes.
const (
	CodeSchema         = "schema"           // the schema refuses it; Detail says why
	CodeVersions       = "versions"         // no protocol or profile version shared with the app
	CodeIDTwice        = "id-twice"         // two commands, places or components with one id
	CodeTagTwice       = "tag-twice"        // two declared tags with one name, letter case ignored
	CodeHookNotServed  = "hook-not-served"  // a command, place, sourceFind, previews or event needs a hook point not in hooks
	CodeEventNotWanted = "event-not-wanted" // an event in hooks that events does not name
	CodeNotAsked       = "not-asked"        // a hook point, place or command needs a permission not asked
	CodePreviewsNone   = "previews-none"    // file.preview served with no previews to say which formats
	CodePreviewsDocker = "previews-docker"  // previews by a docker tool, which sees no file of the owner's
	CodeLater          = "later"            // a permission only a later app gives (a warning)
	CodeHost           = "host"             // a declared host that is not a host name
	CodeFileMissing    = "file-missing"     // run.entry or a component's entry not in the files
	CodeLocalesMissing = "locales-missing"  // a %key% text with no locales/en.json
	CodeLocalesInvalid = "locales-invalid"  // a locales file the schema refuses
	CodeKeyMissing     = "key-missing"      // a %key% not in a language's locales (a warning but in English)
	CodeIconMissing    = "icon-missing"     // icon.file not in the files
	CodeIconPicture    = "icon-picture"     // icon.file fails its checks (a warning: the fallback is shown)
	CodeServedDiffers  = "served-differs"   // a served manifest with another id or app than the file's
	CodeServedAsksMore = "served-asks-more" // a served manifest asking a permission the file does not
	CodeServedRun      = "served-run"       // a served manifest with run, which is never served
	CodeServedKey      = "served-key"       // a served manifest with a %key% text, not resolved
)

// Checked is a manifest read and checked, with what its files gave: its
// locales and its own icon's picture (nil when it names none or the
// picture fails, and the fallback is shown).
type Checked struct {
	Manifest Manifest
	Locales  Locales
	Icon     *IconPicture
	Findings []Finding
}

// Refused says whether a finding refuses the manifest.
func (c Checked) Refused() bool { return Refusing(c.Findings) }

// Refusing says whether one of findings is more than a warning.
func Refusing(findings []Finding) bool {
	for _, f := range findings {
		if !f.Warning {
			return true
		}
	}
	return false
}

// CheckManifest reads b as a manifest and checks it: the schema, then what
// a schema cannot (smidja-extensions, core/manifest.md §6). files are its
// folder's or package's; nil for a manifest without files, whose files'
// checks are then left out.
func CheckManifest(b []byte, files Files) Checked {
	m, ps := Decode[Manifest]("manifest", b)
	if len(ps) > 0 {
		out := Checked{}
		for _, p := range ps {
			out.Findings = append(out.Findings, Finding{Code: CodeSchema, Path: p.Path, Detail: p.Message})
		}
		return out
	}
	return Check(m, files)
}

// Check checks m, read and valid by the schema, for what the schema cannot
// say; with files, those its fields name too.
func Check(m Manifest, files Files) Checked {
	out := Checked{Manifest: m}
	out.Findings = append(out.Findings, checkVersions(m)...)
	out.Findings = append(out.Findings, checkIDs(m)...)
	out.Findings = append(out.Findings, checkHooks(m)...)
	out.Findings = append(out.Findings, checkPreviews(m)...)
	out.Findings = append(out.Findings, checkPermissions(m)...)
	out.Findings = append(out.Findings, checkHosts(m)...)
	if files == nil {
		return out
	}
	out.Findings = append(out.Findings, checkEntries(m, files)...)
	var found []Finding
	out.Locales, found = checkLocales(m, files)
	out.Findings = append(out.Findings, found...)
	out.Icon, found = checkIcon(m, files)
	out.Findings = append(out.Findings, found...)
	return out
}

// CheckServed checks the manifest a tool serves at GET /extension against
// the file's: the same id and app, nothing more asked, no run, its texts
// resolved.
func CheckServed(file, served Manifest) []Finding {
	var out []Finding
	if served.ID != file.ID {
		out = append(out, Finding{Code: CodeServedDiffers, Path: "id", Detail: served.ID})
	}
	if served.App != file.App {
		out = append(out, Finding{Code: CodeServedDiffers, Path: "app", Detail: served.App})
	}
	for _, p := range AsksMore(served.Permissions, file.Permissions) {
		out = append(out, Finding{Code: CodeServedAsksMore, Path: "permissions", Detail: p})
	}
	if served.Run != nil {
		out = append(out, Finding{Code: CodeServedRun, Path: "run"})
	}
	for _, t := range Texts(served) {
		if t.Text.Key != "" {
			out = append(out, Finding{Code: CodeServedKey, Path: t.Path, Detail: t.Text.Key})
		}
	}
	return out
}

// CheckAddressed checks the manifest served by a tool known only by its
// address, as the app does when it is added: Check without files, and the
// served manifest held to itself.
func CheckAddressed(m Manifest) []Finding {
	return append(Check(m, nil).Findings, CheckServed(m, m)...)
}

// ManifestNames are the names of an extension's manifest in its folder:
// the app's own first, then the one for every app.
func ManifestNames() []string {
	return []string{"extension." + AppID + ".json", "extension.json"}
}

// ReadManifest is the bytes of the manifest in files: the first of
// ManifestNames there. The error wraps fs.ErrNotExist when there is none.
func ReadManifest(files Files) ([]byte, error) {
	for _, name := range ManifestNames() {
		raw, err := files.ReadFile(name)
		if err == nil || !errors.Is(err, fs.ErrNotExist) {
			return raw, err
		}
	}
	return nil, fmt.Errorf("no extension.json: %w", fs.ErrNotExist)
}

// checkVersions: a protocol and a profile version the app serves too.
func checkVersions(m Manifest) []Finding {
	var out []Finding
	if _, ok := Highest([]int{Protocol}, m.Protocol); !ok {
		out = append(out, Finding{Code: CodeVersions, Path: "protocol"})
	}
	if _, ok := Highest([]int{Profile}, m.Profile); !ok {
		out = append(out, Finding{Code: CodeVersions, Path: "profile"})
	}
	return out
}

// checkIDs: each command's, place's and component's id once in its list,
// each declared tag's name once, letter case ignored.
func checkIDs(m Manifest) []Finding {
	var out []Finding
	twice := func(list string, ids []string) {
		seen := map[string]bool{}
		for i, id := range ids {
			if seen[id] {
				out = append(out, Finding{Code: CodeIDTwice, Path: list + "[" + strconv.Itoa(i) + "].id", Detail: id})
			}
			seen[id] = true
		}
	}
	twice("commands", mapList(m.Commands, func(c Command) string { return c.ID }))
	twice("places", mapList(m.Places, func(p Place) string { return p.ID }))
	twice("components", mapList(m.Components, func(c Component) string { return c.ID }))
	seen := map[string]bool{}
	for i, tag := range m.Tags {
		key := strings.ToLower(tag.Name)
		if seen[key] {
			out = append(out, Finding{Code: CodeTagTwice, Path: "tags[" + strconv.Itoa(i) + "].name", Detail: tag.Name})
		}
		seen[key] = true
	}
	return out
}

// mapList is f of each of xs.
func mapList[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

// checkHosts: each declared host a host name, its labels 1 to 63
// characters, none starting or ending with a hyphen.
func checkHosts(m Manifest) []Finding {
	var out []Finding
	for i, h := range m.DeclaresHosts {
		if !hostName(h) {
			out = append(out, Finding{Code: CodeHost, Path: "declaresHosts[" + strconv.Itoa(i) + "]", Detail: h})
		}
	}
	return out
}

// hostName says whether h is a host name (the schema has its characters).
func hostName(h string) bool {
	if h == "" || len(h) > 253 {
		return false
	}
	for _, label := range strings.Split(h, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
	}
	return true
}
