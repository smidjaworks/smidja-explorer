package market

import (
	"strings"
	"time"

	"reflib/internal/extensions/pack"
	"reflib/internal/extensions/runtime"
)

// What an index means for the extensions installed (formats.md §4 steps 3
// and 4): the version to offer, the update of one installed from this
// source, and what a source's revoked lists switch off. Worked out on this
// computer; nothing of what is installed is sent.

// Installed is an extension installed, as the plans read it.
type Installed struct {
	ID      string // the extension's ID, its manifest's
	Name    string // the name the index lists it by (FullName)
	Version string
	Signer  string // its package's key fingerprint
	// Own says it was installed from the source whose index is read.
	Own bool
}

// FullName is the name an index lists an extension by: its publisher's
// ID and its own, "pixelworks.source-lookup"; its own alone without a
// publisher.
func FullName(publisher, id string) string {
	if publisher == "" {
		return id
	}
	return publisher + "." + id
}

// IDOf is the extension's ID of the item it: its name without its
// publisher.
func IDOf(it Item) string {
	if id, ok := strings.CutPrefix(it.Name, it.Publisher.ID+"."); ok && it.Publisher.ID != "" {
		return id
	}
	return it.Name
}

// Find is the item of the index named name.
func Find(idx Index, name string) (Item, bool) {
	for _, it := range idx.Items {
		if it.Name == name {
			return it, true
		}
	}
	return Item{}, false
}

// VersionOf is the version v of it.
func VersionOf(it Item, v string) (Version, bool) {
	for _, ver := range it.Versions {
		if ver.Version == v {
			return ver, true
		}
	}
	return Version{}, false
}

// Offered is the version of it to offer: the highest whose requires the
// app's version meets (any when the app's is no release's, a build of
// one's own).
func Offered(it Item, appVersion string) (Version, bool) {
	for _, v := range it.Versions { // highest first
		if Fits(v.Requires, appVersion) {
			return v, true
		}
	}
	return Version{}, false
}

// Fits says whether the app's version meets requires; a requires this app
// cannot read does not fit, an app version that is no release fits all.
func Fits(requires, appVersion string) bool {
	if strings.TrimSpace(requires) == "" {
		return true
	}
	app, ok := runtime.ParseVersion(release(appVersion))
	if !ok {
		return true
	}
	r, err := runtime.ParseRequires(requires)
	if err != nil {
		return false
	}
	within, _ := r.Within(app)
	return within
}

// release is a version without its pre-release or build part: "1.4.0" of
// "1.4.0-dev+abc".
func release(v string) string {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	return v
}

// UpdateOf is the version offered to update one installed at installed:
// the offered one when it is later.
func UpdateOf(it Item, installed, appVersion string) (Version, bool) {
	v, ok := Offered(it, appVersion)
	if !ok {
		return Version{}, false
	}
	return v, Later(v, installed)
}

// Later says whether v is a later version than the one installed; never
// for two that cannot be compared.
func Later(v Version, installed string) bool {
	older, cmp := pack.Older(installed, v.Version)
	return cmp && older
}

// Waiting is the newest version of it later than installed that this
// app cannot run (its requires): what an update waits for when none is
// offered.
func Waiting(it Item, installed, appVersion string) (Version, bool) {
	if len(it.Versions) == 0 {
		return Version{}, false
	}
	v := it.Versions[0] // highest first
	if !Later(v, installed) || Fits(v.Requires, appVersion) {
		return Version{}, false
	}
	return v, true
}

// Of says whether the index revokes the version v of the item name,
// or the key that signed it; the reason, and whether it was the key.
func (r Revoked) Of(name string, v Version) (reason string, key, ok bool) {
	for _, rv := range r.Versions {
		if rv.Name == name && rv.Version == v.Version {
			return rv.Reason, false, true
		}
	}
	for _, k := range r.Keys {
		if v.Key != "" && k.Fingerprint == v.Key {
			return k.Reason, true, true
		}
	}
	return "", false, false
}

// Revocation is an extension installed that a source's revoked lists
// switch off: its version revoked, or the key that signed it.
type Revocation struct {
	ID      string
	Name    string // the item whose version is revoked; "" when its key is
	Version string // the version revoked; "" when its key is
	Key     string // the key revoked; "" when the version is
	Reason  string // the source's words, shown as they are
	At      time.Time
}

// Revocations are the extensions of installed that the revoked lists of
// idx name, however each was installed (board 211, rule 6): a version
// revoked of the item it is; a key revoked that signed it, when it came
// from this source, when this source lists its item, or from anywhere when
// keysEverywhere (the smidja marketplace's keys; board 211, L3: a static
// source cannot switch off another publisher's tool).
func Revocations(installed []Installed, idx Index, keysEverywhere bool) []Revocation {
	var out []Revocation
	for _, e := range installed {
		_, listed := Find(idx, e.Name)
		if r, ok := revocationOf(e, idx.Revoked, e.Own || listed || keysEverywhere); ok {
			out = append(out, r)
		}
	}
	return out
}

// revocationOf is what of revoked names e: its version first, then its
// key when keys reach it.
func revocationOf(e Installed, revoked Revoked, keys bool) (Revocation, bool) {
	for _, v := range revoked.Versions {
		if v.Name == e.Name && v.Version == e.Version {
			return Revocation{ID: e.ID, Name: v.Name, Version: v.Version, Reason: v.Reason, At: v.At}, true
		}
	}
	for _, k := range revoked.Keys {
		if keys && e.Signer != "" && k.Fingerprint == e.Signer {
			return Revocation{ID: e.ID, Key: k.Fingerprint, Reason: k.Reason, At: k.At}, true
		}
	}
	return Revocation{}, false
}
