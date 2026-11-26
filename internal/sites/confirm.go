package sites

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// version is the list's version: a hash of sites.json as built in.
var version = func() string {
	sum := sha256.Sum256(listJSON)
	return hex.EncodeToString(sum[:8])
}()

// Version names the list built into this app. When it changes, every file
// is matched again (ADR 0043).
func Version() string { return version }

// How a file's own MD5 changes what a name carrying an MD5 says. Equal, the
// name is the file's hash as the site named it; different, the name belongs
// to another file, an original this one was made from at best.
const (
	md5Confirmed = 0.95
	md5Differs   = 0.5 // the name's weight is multiplied by this
)

// WithFileMD5 weighs the name again against the file's real MD5 (lower-case
// hex), when the name carries one and the file's is known; otherwise r is
// returned as it is.
func (r Result) WithFileMD5(md5 string) Result {
	if r.MD5 == "" || md5 == "" || r.From&FromName == 0 {
		return r
	}
	if strings.EqualFold(r.MD5, md5) {
		r.NameConfidence = max(r.NameConfidence, md5Confirmed)
	} else {
		r.NameConfidence *= md5Differs
	}
	r.Confidence = combine(r.OriginConfidence, r.NameConfidence)
	return r
}

// Lookup finds a site by what a sidecar file calls it: its ID, its name
// (any case), or an address on one of its hosts.
func Lookup(text string) (Site, bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Site{}, false
	}
	for _, s := range list {
		if strings.EqualFold(s.ID, text) || strings.EqualFold(s.Name, text) {
			return s.Site, true
		}
	}
	if i := siteOf(text); i >= 0 {
		return list[i].Site, true
	}
	if i := siteOf("https://" + text); i >= 0 && !strings.Contains(text, "/") {
		return list[i].Site, true
	}
	return Site{}, false
}

// OnSite says which site an address is on, or "".
func OnSite(rawURL string) string {
	if i := siteOf(rawURL); i >= 0 {
		return list[i].ID
	}
	return ""
}

// Combine is the confidence of pieces of evidence that agree.
func Combine(weights ...float64) float64 {
	c := 0.0
	for _, w := range weights {
		c = combine(c, w)
	}
	return c
}
