// Package sites recognises the site a file came from (ADR 0043): from the
// origin Windows recorded at download and from the file's name, read against
// one curated list built into the app (sites.json). It is pure: no I/O, no
// network.
package sites

import (
	"cmp"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"reflib/internal/contracts"
)

// Site is one entry of the list. The name is the site's own, a proper noun,
// shown as it is.
type Site struct {
	ID      string
	Name    string
	Hosts   []string // a URL is on the site when its host is one of these or a subdomain of one
	Account Account  // what the account a post is under says
}

// Account is what the account a post is under is on a site (ADR 0049 §5):
// on pixiv the artist who made it, on Reddit whoever posted it. Role is the
// kind it states, empty when it states none; Trust caps how sure a claim
// of it is, 0 for no cap (Twitter/X: 0.7, so the account alone is not
// enough to suggest an artist).
type Account struct {
	Role  contracts.TagType
	Trust float64
}

// AccountOf is the account role of a site; the zero Account for a site
// not on the list.
func AccountOf(id string) Account {
	s, _ := Find(id)
	return s.Account
}

// Evidence says what a result rests on; several may agree.
type Evidence uint8

const (
	FromReferrer Evidence = 1 << iota // the recorded ReferrerUrl: the page the file was saved from
	FromHost                          // the recorded HostUrl: where the bytes came from
	FromName                          // a file-name pattern
)

// How much each recorded URL says on its own. A referrer is the page the
// owner was on; a host can be a shared media server (wixmp.com serves more
// than DeviantArt). A name pattern carries its own weight in sites.json: 0.7
// for a name with a post ID or Danbooru's own layout, 0.3 for a bare MD5
// name, which many sites and tools also write.
const (
	weightReferrer = 0.9
	weightHost     = 0.8
)

// Result is what Match found. Site is empty when nothing matched.
type Result struct {
	Site       string // a Site.ID
	PostURL    string // rebuilt from the name, when a pattern of the site gives one
	Artist     string // as the name spells it
	Tags       string // the tags a name carries (Danbooru's layout), as it spells them
	Tag        string // the one tag a name carries whole (Zerochan's layout), words split by spaces
	MediaURL   string // the recorded HostUrl, when it is on the site
	MD5        string // the hash the name carries, lower case; equal to the file's MD5 it confirms the name
	Page       string // the page of a post of several the name carries (pixiv's _p2), as it spells it
	From       Evidence
	Confidence float64 // 0..1: the agreeing evidence combined, 1-(1-w1)(1-w2)...
	// The parts of Confidence: what the recorded origin says (referrer and
	// host combined) and what the name says. Each producer's evidence
	// carries its own (ADR 0012).
	OriginConfidence float64
	NameConfidence   float64
}

// All returns the list, in its order.
func All() []Site {
	out := make([]Site, len(list))
	for i, s := range list {
		out[i] = s.Site
	}
	return out
}

// Find returns the site with this ID.
func Find(id string) (Site, bool) {
	for _, s := range list {
		if s.ID == id {
			return s.Site, true
		}
	}
	return Site{}, false
}

// Match reads a recorded origin and a file name (a base name; a path is
// cut to its last element). The site is the referrer's when it is on the
// list, else the host's, else the first site whose pattern matches the
// name: a recorded URL beats a name guess. Evidence pointing at another
// site than the one chosen is left out.
func Match(o contracts.Origin, fileName string) Result {
	ref, host := siteOf(o.ReferrerURL), siteOf(o.HostURL)
	stem := nameStem(fileName)
	chosen := ref
	if chosen < 0 {
		chosen = host
	}
	if chosen < 0 {
		chosen = siteByName(stem)
	}
	if chosen < 0 {
		return Result{}
	}
	r := Result{Site: list[chosen].ID}
	if ref == chosen {
		r.add(FromReferrer, weightReferrer)
	}
	if host == chosen {
		r.add(FromHost, weightHost)
		r.MediaURL = o.HostURL
	}
	r.addName(list[chosen], stem)
	if ref == chosen {
		r.addPage(list[chosen], o.ReferrerURL)
	}
	return r
}

func (r *Result) add(e Evidence, weight float64) {
	r.From |= e
	if e == FromName {
		r.NameConfidence = weight
	} else {
		r.OriginConfidence = combine(r.OriginConfidence, weight)
	}
	r.Confidence = combine(r.OriginConfidence, r.NameConfidence)
}

// combine is the confidence of two agreeing pieces of evidence.
func combine(a, b float64) float64 { return 1 - (1-a)*(1-b) }

// addName adds what the first matching pattern of s reads from the name.
func (r *Result) addName(s site, stem string) {
	for _, p := range s.patterns {
		groups, ok := p.groups(stem)
		if !ok {
			continue
		}
		r.PostURL = expand(p.post, groups)
		r.Artist = groups["artist"]
		r.Tags = groups["tags"]
		r.Tag = groups["tag"]
		r.MD5 = groups["md5"]
		r.Page = groups["page"]
		r.add(FromName, p.weight)
		return
	}
}

// siteOf returns the index of the site a URL is on, or -1.
func siteOf(raw string) int {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return -1
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if host == "" {
		return -1
	}
	return slices.IndexFunc(list, func(s site) bool {
		return slices.ContainsFunc(s.Hosts, func(h string) bool { return hostOn(host, h) })
	})
}

// hostOn says whether a host is h or below it; "name.*" is name under a
// country domain: name.<cc>, name.co.<cc> or name.com.<cc>.
func hostOn(host, h string) bool {
	if base, ok := strings.CutSuffix(h, ".*"); ok {
		return countryHost(host, base)
	}
	return host == h || strings.HasSuffix(host, "."+h)
}

// countryHost says whether host is base under a two-letter country domain,
// or a subdomain of that.
func countryHost(host, base string) bool {
	labels := strings.Split(host, ".")
	n := len(labels)
	if n < 2 || !isCountry(labels[n-1]) {
		return false
	}
	i := n - 2
	if (labels[i] == "co" || labels[i] == "com") && i > 0 {
		i--
	}
	return labels[i] == base
}

// isCountry says whether a label is two letters, as country domains are.
func isCountry(label string) bool {
	return len(label) == 2 && label[0] >= 'a' && label[0] <= 'z' && label[1] >= 'a' && label[1] <= 'z'
}

// pageOf is a recorded page address as the page patterns read it: host
// without "www." and path, or "" for no address.
func pageOf(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Hostname() == "" {
		return ""
	}
	host := strings.TrimPrefix(strings.TrimSuffix(strings.ToLower(u.Hostname()), "."), "www.")
	return host + u.EscapedPath()
}

// addPage adds the post and artist the first matching page pattern of s
// reads from the referrer, where the name gave none.
func (r *Result) addPage(s site, referrer string) {
	page := pageOf(referrer)
	for _, p := range s.pages {
		groups, ok := p.groups(page)
		if !ok {
			continue
		}
		r.PostURL = cmp.Or(r.PostURL, expand(p.post, groups))
		r.Artist = cmp.Or(r.Artist, groups["artist"])
		return
	}
}

// siteByName returns the index of the first site with a pattern matching
// the name, or -1.
func siteByName(stem string) int {
	return slices.IndexFunc(list, func(s site) bool {
		return slices.ContainsFunc(s.patterns, func(p pattern) bool {
			_, ok := p.groups(stem)
			return ok
		})
	})
}

// copySuffix is what Windows and browsers add to a name that is taken:
// "name (1).png", "name - Copy.png".
var copySuffix = regexp.MustCompile(`(?i)(?: \(\d+\)| - copy(?: \(\d+\))?)+$`)

// nameStem cuts a file name to what the patterns read: no folder, no
// extension, no copy suffix.
func nameStem(name string) string {
	name = name[strings.LastIndexAny(name, `/\`)+1:]
	if i := strings.LastIndexByte(name, '.'); i > 0 {
		name = name[:i]
	}
	return copySuffix.ReplaceAllString(strings.TrimSpace(name), "")
}
