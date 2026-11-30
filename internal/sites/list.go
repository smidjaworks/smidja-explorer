package sites

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"reflib/internal/contracts"
)

// The curated list (ADR 0043). A new site is a new entry with a test name
// for each of its patterns; the tests of this package check every one.
//
//go:embed sites.json
var listJSON []byte

// list is the parsed site list, in the order of the file.
var list = mustParse(listJSON)

type listFile struct {
	Sites []siteEntry `json:"sites"`
}

type siteEntry struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	Hosts    []string       `json:"hosts"`
	Patterns []patternEntry `json:"patterns"`
	// Pages are patterns over a recorded page address (host and path, no
	// "www."), which give the post and the artist; their tests name
	// addresses. They carry no weight: the referrer has its own.
	Pages []patternEntry `json:"pages"`
	// Account is the role of the account a post is under: "artist",
	// "person" or "none"; every site gives one.
	Account accountEntry `json:"account"`
}

type accountEntry struct {
	Role  string  `json:"role"`
	Trust float64 `json:"trust"` // 0 for no cap
}

// accountRoles are the roles an account may have, as the kind each states.
var accountRoles = map[string]contracts.TagType{
	"artist": contracts.TagArtist, "person": contracts.TagPerson, "none": "",
}

// patternEntry is a file-name pattern: a regular expression over the name
// without its extension, matched without regard to case, with named groups
// (id, artist, md5, tags, tag, ...) that the post template uses as {group}.
type patternEntry struct {
	Name   string            `json:"name"`
	Post   string            `json:"post"`
	Decode map[string]string `json:"decode"` // group -> "base36", "lower" or "dots" (dots as spaces)
	Weight float64           `json:"weight"` // how much a match alone says, 0..1
	Tests  []testName        `json:"tests"`
}

// testName is a file name the pattern must turn into Post, Artist and Tag.
type testName struct {
	Name   string `json:"name"`
	Post   string `json:"post"`
	Artist string `json:"artist"`
	Tag    string `json:"tag"`
}

type site struct {
	Site
	patterns []pattern
	pages    []pattern
}

type pattern struct {
	re     *regexp.Regexp
	post   string
	decode map[string]string
	weight float64
}

var templateGroup = regexp.MustCompile(`\{([a-z0-9]+)\}`)

func mustParse(data []byte) []site {
	sites, err := parse(data)
	if err != nil {
		panic(fmt.Sprintf("sites.json: %v", err))
	}
	return sites
}

// parse reads and checks the list. A broken list is a build error, which
// the package's tests report.
func parse(data []byte) ([]site, error) {
	var f listFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	out := make([]site, 0, len(f.Sites))
	for _, e := range f.Sites {
		if e.ID == "" || e.Name == "" || seen[e.ID] {
			return nil, fmt.Errorf("site %q: an ID and a name are needed, and the ID once", e.ID)
		}
		seen[e.ID] = true
		s, err := newSite(e)
		if err != nil {
			return nil, fmt.Errorf("site %q: %w", e.ID, err)
		}
		out = append(out, s)
	}
	return out, nil
}

func newSite(e siteEntry) (site, error) {
	s := site{Site: Site{ID: e.ID, Name: e.Name, Hosts: e.Hosts}}
	if len(e.Hosts) == 0 {
		return s, errors.New("no hosts")
	}
	if err := checkHosts(e.Hosts); err != nil {
		return s, err
	}
	role, ok := accountRoles[e.Account.Role]
	if !ok || e.Account.Trust < 0 || e.Account.Trust > 1 {
		return s, fmt.Errorf("account %+v: a role of artist, person or none, and a trust from 0 to 1", e.Account)
	}
	s.Account = Account{Role: role, Trust: e.Account.Trust}
	for _, pe := range e.Patterns {
		p, err := newPattern(pe)
		if err != nil {
			return s, fmt.Errorf("pattern %q: %w", pe.Name, err)
		}
		s.patterns = append(s.patterns, p)
	}
	for _, pe := range e.Pages {
		pe.Weight = 1 // a page carries no weight of its own
		p, err := newPattern(pe)
		if err != nil {
			return s, fmt.Errorf("page %q: %w", pe.Name, err)
		}
		s.pages = append(s.pages, p)
	}
	return s, nil
}

// checkHosts accepts lower-case host names; "name.*" stands for the name
// under any country domain (name.de, name.co.uk, name.com.au).
func checkHosts(hosts []string) error {
	for _, h := range hosts {
		base, country := strings.CutSuffix(h, ".*")
		if h == "" || h != strings.ToLower(h) || strings.ContainsAny(base, ":/ *") || (country && strings.Contains(base, ".")) {
			return fmt.Errorf("host %q: a lower-case host name only, or one name and .*", h)
		}
	}
	return nil
}

func newPattern(e patternEntry) (pattern, error) {
	re, err := regexp.Compile("(?i)" + e.Name)
	if err != nil {
		return pattern{}, err
	}
	p := pattern{re: re, post: e.Post, decode: e.Decode, weight: e.Weight}
	if e.Weight <= 0 || e.Weight > 1 {
		return p, errors.New("the weight is above 0 and at most 1")
	}
	if len(e.Tests) == 0 {
		return p, errors.New("no test names")
	}
	for _, m := range templateGroup.FindAllStringSubmatch(e.Post, -1) {
		if re.SubexpIndex(m[1]) < 0 {
			return p, fmt.Errorf("the post template uses {%s}, which the pattern lacks", m[1])
		}
	}
	for group, how := range e.Decode {
		if re.SubexpIndex(group) < 0 || !decodings[how] {
			return p, fmt.Errorf("decode %s as %q: no such group or way", group, how)
		}
	}
	return p, nil
}

// groups returns the named groups of a match, decoded, or ok=false when
// the name does not match or a value cannot be decoded.
func (p pattern) groups(name string) (map[string]string, bool) {
	m := p.re.FindStringSubmatch(name)
	if m == nil {
		return nil, false
	}
	out := map[string]string{}
	for i, group := range p.re.SubexpNames() {
		if group == "" {
			continue
		}
		v, ok := decode(m[i], p.decode[group])
		if !ok {
			return nil, false
		}
		out[group] = v
	}
	return out, true
}

// decodings are the ways a group can be decoded.
var decodings = map[string]bool{"base36": true, "lower": true, "dots": true}

func decode(v, how string) (string, bool) {
	switch how {
	case "lower":
		return strings.ToLower(v), true
	case "dots":
		return strings.ReplaceAll(v, ".", " "), true
	case "base36":
		n, err := strconv.ParseUint(v, 36, 64)
		return strconv.FormatUint(n, 10), err == nil
	}
	return v, true
}

// expand fills a post template with the groups of a match.
func expand(template string, groups map[string]string) string {
	return templateGroup.ReplaceAllStringFunc(template, func(g string) string {
		return url.PathEscape(groups[strings.Trim(g, "{}")])
	})
}
