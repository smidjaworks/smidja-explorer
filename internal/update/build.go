// Package update finds a newer release of the app on GitHub Releases and
// checks what it downloads (ADR 0058, board 120). It asks only the address
// the build names, sends the app's name and nothing else, and trusts a
// file only when its SHA-256 is in the release's SHA256SUMS and that list
// is signed with the owner's Ed25519 key built into the app.
//
// Version is the app's own version. The build values ReleasesURL and
// PublicKey turn it on, empty is off; the
// newest release is read through Source (GitHub, or a test's server). The
// download, the dialogs' state and the install are
// internal/app/feature/updates; the shell's updates.go starts the installer.
package update

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
)

// The build's values (ADR 0058): both empty, the default, is off, and
// nothing is ever asked of GitHub. A release build sets them with
//
//	-ldflags "-X reflib/internal/update.ReleasesURL=https://api.github.com/repos/<owner>/<repo>/releases/latest
//	          -X reflib/internal/update.PublicKey=<the Ed25519 public key, base64>"
//
// ReleasesURL is the GitHub Releases API's address of the newest release;
// PublicKey the key SHA256SUMS.sig is checked with, 32 bytes in base64 or
// hex. One without the other is off too: a download that cannot be checked
// is never offered.
var (
	ReleasesURL = ""
	PublicKey   = ""
)

// Version is this build's version of the app: the one the shell records and
// sends, and the one smidja's checks send as the app's.
const Version = "0.1.0"

// UserAgent is what every request says it is: the app's name, no version
// and nothing about the computer (board 120, D14). GitHub's API needs one.
const UserAgent = "smidja-explorer"

// errKey is a public key that is not 32 bytes in base64 or hex.
var errKey = errors.New("the update key is not an Ed25519 public key")

// ParseKey reads an Ed25519 public key written in base64 or hex.
func ParseKey(s string) (ed25519.PublicKey, error) {
	s = strings.TrimSpace(s)
	if b, err := hex.DecodeString(s); err == nil && len(b) == ed25519.PublicKeySize {
		return ed25519.PublicKey(b), nil
	}
	if b, err := base64.StdEncoding.DecodeString(s); err == nil && len(b) == ed25519.PublicKeySize {
		return ed25519.PublicKey(b), nil
	}
	return nil, errKey
}

// Built is the build's address and key; ok is false, updates off, when
// either is empty or the key does not read.
func Built() (address string, key ed25519.PublicKey, ok bool) {
	if strings.TrimSpace(ReleasesURL) == "" || strings.TrimSpace(PublicKey) == "" {
		return "", nil, false
	}
	key, err := ParseKey(PublicKey)
	if err != nil {
		return "", nil, false
	}
	return strings.TrimSpace(ReleasesURL), key, true
}

// Named is client with every request saying it is UserAgent and nothing
// more: the installer's download goes through the models' downloader,
// which sets no User-Agent of its own.
func Named(client *http.Client) *http.Client {
	next := client.Transport
	if next == nil {
		next = http.DefaultTransport
	}
	named := *client
	named.Transport = namedTransport{next: next}
	return &named
}

type namedTransport struct{ next http.RoundTripper }

func (t namedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("User-Agent", UserAgent)
	return t.next.RoundTrip(req)
}
