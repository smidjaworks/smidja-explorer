// Package pack reads an extension's package, a .smidja-extension: the
// family's container (a zip with the extension's folder at its root,
// META/files.sha256 listing every other file with its SHA-256, and an
// optional META/signature by the publisher's Ed25519 key), then its
// manifests, and gives the verdict with the reason codes of the family's
// shared package vectors (smidja-extensions, testdata/packages), so the app
// and smidja-marketplace never disagree on a package. The container's code
// is ported from smidja-marketplace's smidja-marketplace-core/container (both MIT).
//
// It is pure: bytes in, a verdict out, and a folder's files out as a
// package (Build, for smidja extension pack); unpacking into the data folder
// is the caller's (internal/app/feature/extensions).
//
// Files:
//   - read.go: Read and Verdict: the container, the app's manifest checked
//     (internal/extensions), the other apps' manifests agreeing.
//   - container.go: Check, Package, Limits: paths, links, case twins,
//     limits, the list and every hash.
//   - sign.go: Signature, Verify, Fingerprint and Grouped.
//   - build.go: Build, a folder's files packed and signed, and the key
//     files (PrivateText, PublicText, ParsePrivate).
//   - reason.go: Reason, the stable codes, and Error.
//   - version.go: the semantic version a package's manifest needs, and
//     Older, two versions compared.
package pack

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"reflib/internal/extensions"
)

// Verdict is what the app makes of a package: accepted, or refused with a
// reason; when accepted, the package, its fingerprint ("" unsigned) and the
// app's manifest checked. IconFallback says an accepted package's own icon
// failed its picture's checks: the fallback is shown and the review says
// why (smidja-extensions, core/manifest.md §6), where the marketplace
// refuses it for ReasonIcon.
type Verdict struct {
	Accepted     bool
	Reason       Reason
	Err          error
	Package      *Package
	Key          string
	Manifest     extensions.Checked
	IconFallback bool
}

// Read checks data as an extension's package within limits.
func Read(data []byte, limits Limits) Verdict {
	p, err := Check(data, limits)
	if err != nil {
		return refused(err)
	}
	v := Verdict{Package: p}
	if p.Key != nil {
		v.Key = Fingerprint(p.Key)
	}
	v.Manifest, err = readManifests(p.Files)
	if err != nil {
		return refused(err)
	}
	v.Accepted = true
	v.IconFallback = slices.ContainsFunc(v.Manifest.Findings, func(f extensions.Finding) bool {
		return f.Code == extensions.CodeIconPicture
	})
	return v
}

// refused is the verdict for err.
func refused(err error) Verdict {
	return Verdict{Reason: ReasonOf(err), Err: err}
}

// head is what the apps' manifests must agree on.
type head struct {
	App       string `json:"app"`
	ID        string `json:"id"`
	Version   string `json:"version"`
	Publisher *struct {
		ID string `json:"id"`
	} `json:"publisher"`
}

func (h head) publisher() string {
	if h.Publisher == nil {
		return ""
	}
	return h.Publisher.ID
}

// readManifests finds every app's manifest at the root, checks the app's
// own in full and the others' agreement with it.
func readManifests(files map[string][]byte) (extensions.Checked, error) {
	heads, bodies, err := manifestsByApp(files)
	if err != nil {
		return extensions.Checked{}, err
	}
	ours, ok := heads[extensions.AppID]
	if !ok {
		return extensions.Checked{}, refuse(ReasonManifest, "no manifest for %s", extensions.AppID)
	}
	checked, err := checkOurs(bodies[extensions.AppID], files)
	if err != nil {
		return extensions.Checked{}, err
	}
	for app, h := range heads {
		if h.ID != ours.ID || h.Version != ours.Version || h.publisher() != ours.publisher() {
			return extensions.Checked{}, refuse(ReasonManifestsDiffer, "the manifests of %s and %s differ in id, version or publisher", extensions.AppID, app)
		}
	}
	return checked, nil
}

// checkOurs checks the app's manifest: the schema and the checks after it,
// and a semantic version.
func checkOurs(body []byte, files map[string][]byte) (extensions.Checked, error) {
	c := extensions.CheckManifest(body, extensions.FileMap(files))
	var refusing []string
	icon := false
	for _, f := range c.Findings {
		if f.Warning {
			continue
		}
		if f.Code == extensions.CodeIconMissing {
			icon = true
			continue
		}
		refusing = append(refusing, f.String())
	}
	switch {
	case len(refusing) > 0:
		return c, refuse(ReasonManifest, "%s", strings.Join(refusing, "; "))
	case !semantic(c.Manifest.Version):
		return c, refuse(ReasonManifest, "version %q is not semantic (MAJOR.MINOR.PATCH)", c.Manifest.Version)
	case icon:
		return c, refuse(ReasonIcon, "icon %q is not in the package", c.Manifest.Icon.File)
	}
	return c, nil
}

// manifestsByApp reads the head of each manifest at the root
// (extension.json, extension.<app>.json), by the app it names; and each
// body.
func manifestsByApp(files map[string][]byte) (map[string]head, map[string][]byte, error) {
	heads := map[string]head{}
	bodies := map[string][]byte{}
	for _, name := range sortedNames(files) {
		named, ok := manifestApp(name)
		if !ok {
			continue
		}
		var h head
		if err := json.Unmarshal(files[name], &h); err != nil || h.App == "" || h.ID == "" || h.Version == "" {
			return nil, nil, refuse(ReasonManifest, "%s: %v", name, errors.Join(err, errors.New("an app, an id and a version are required")))
		}
		if named != "" && named != h.App {
			return nil, nil, refuse(ReasonManifest, "%s says app %q", name, h.App)
		}
		if _, twice := heads[h.App]; twice {
			return nil, nil, refuse(ReasonManifest, "app %q has two manifests", h.App)
		}
		heads[h.App], bodies[h.App] = h, files[name]
	}
	return heads, bodies, nil
}

// manifestApp says whether name is a manifest at the root, and for
// extension.<app>.json, the app.
func manifestApp(name string) (string, bool) {
	if name == "extension.json" {
		return "", true
	}
	mid, ok := strings.CutPrefix(name, "extension.")
	if !ok || strings.Contains(name, "/") {
		return "", false
	}
	app, ok := strings.CutSuffix(mid, ".json")
	return app, ok && app != "" && !strings.Contains(app, ".")
}

// sortedNames are files' paths in order.
func sortedNames(files map[string][]byte) []string {
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}
