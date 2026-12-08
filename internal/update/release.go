package update

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"

	"reflib/internal/platform/program"
)

// Release is the newest full release as GitHub lists it: its version, its
// page, its notes (the release's Markdown, shown in a small subset by the
// UI), when it was published, and the three files an update needs.
type Release struct {
	Version     string
	Name        string
	Notes       string
	PageURL     string
	PublishedMs int64
	Installer   Asset // the per-user installer, run silently (ADR 0058)
	Sums        Asset // SHA256SUMS: a line "<sha256>  <name>" per file
	Signature   Asset // SHA256SUMS.sig: the Ed25519 signature of SHA256SUMS
}

// Asset is one file of a release.
type Asset struct {
	Name string
	URL  string
	Size int64
}

// The names the release's files go by (ADR 0058, the release's contract):
// the installer is InstallerName of the release's version.
const (
	installerPrefix = "smidja-explorer-"
	SumsName        = "SHA256SUMS"
	SignatureName   = "SHA256SUMS.sig"
)

// ErrBadReply is an answer that is not a release the app can offer: not
// JSON, a draft or a pre-release, no version, a file missing.
var ErrBadReply = errors.New("the answer is not a release of this app")

// githubRelease is the part of GitHub's release object the app reads.
type githubRelease struct {
	TagName     string `json:"tag_name"`
	Name        string `json:"name"`
	Body        string `json:"body"`
	HTMLURL     string `json:"html_url"`
	PublishedAt string `json:"published_at"`
	Draft       bool   `json:"draft"`
	Prerelease  bool   `json:"prerelease"`
	Assets      []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
		Size int64  `json:"size"`
	} `json:"assets"`
}

// parseRelease reads GitHub's answer. secure says the files must come over
// https: false only when the address itself is not (a test's server).
func parseRelease(data []byte, secure bool) (Release, error) {
	var g githubRelease
	if err := json.Unmarshal(data, &g); err != nil {
		return Release{}, fmt.Errorf("%w: %w", ErrBadReply, err)
	}
	v := Clean(g.TagName)
	if g.Draft || g.Prerelease || v == "" {
		return Release{}, fmt.Errorf("%w: %q is not a full release", ErrBadReply, g.TagName)
	}
	r := Release{Version: v, Name: g.Name, Notes: g.Body, PageURL: g.HTMLURL}
	if at, err := time.Parse(time.RFC3339, g.PublishedAt); err == nil {
		r.PublishedMs = at.UnixMilli()
	}
	for _, a := range g.Assets {
		r.take(Asset{Name: a.Name, URL: a.URL, Size: a.Size}, secure)
	}
	if r.Installer.URL == "" || r.Sums.URL == "" || r.Signature.URL == "" {
		return Release{}, fmt.Errorf("%w: %s lacks its installer, %s or %s", ErrBadReply, v, SumsName, SignatureName)
	}
	return r, nil
}

// InstallerName is the name of a version's installer
// ("smidja-explorer-1.1.0-amd64-installer.exe" on Windows; internal/platform/program
// knows the ending), empty on a system no installer is built for. Only a file of exactly this name is
// taken, and the signed SHA256SUMS lists it by name, so the signature ties
// the installer to the version the tag says: an older signed installer
// cannot be offered as a newer one.
func InstallerName(version string) string {
	return program.InstallerFile(installerPrefix + version)
}

// fetchable says whether a file's address may be fetched: https, or http
// when the release's own address is (a test's server).
func fetchable(address string, secure bool) bool {
	u, err := url.Parse(address)
	if err != nil || u.Host == "" {
		return false
	}
	return u.Scheme == "https" || (!secure && u.Scheme == "http")
}

// take keeps an asset when it is one of the three files a release needs
// and can be fetched.
func (r *Release) take(asset Asset, secure bool) {
	if !fetchable(asset.URL, secure) || asset.Size <= 0 {
		return
	}
	switch {
	case asset.Name == SumsName:
		r.Sums = asset
	case asset.Name == SignatureName:
		r.Signature = asset
	case asset.Name == InstallerName(r.Version):
		r.Installer = asset
	}
}
