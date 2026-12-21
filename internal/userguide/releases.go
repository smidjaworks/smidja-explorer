package userguide

import (
	"bytes"
	"regexp"
)

// ReleasesArticle is the article whose sections are the app's releases: the one record of what each version
// brought, read by the site's Download page and by cmd/release, which takes a release's notes from it.
const ReleasesArticle = "whats-new"

// Release is one version's section of What is new.
type Release struct {
	Version string // "0.1.0"
	Heading string // the section's title in the article's language, "Version 0.1.0"
	Notes   []byte // its Markdown, without the heading
}

var releaseHeading = regexp.MustCompile(`^## (\S+ (\d+\.\d+\.\d+))\s*$`)

// Releases reads the versions' sections of What is new, in the article's order; its other sections are left out.
func Releases(body []byte) []Release {
	var out []Release
	in := false
	for line := range bytes.Lines(body) {
		if bytes.HasPrefix(line, []byte("## ")) {
			m := releaseHeading.FindSubmatch(line)
			if in = m != nil; in {
				out = append(out, Release{Version: string(m[2]), Heading: string(m[1])})
			}
			continue
		}
		if in {
			r := &out[len(out)-1]
			r.Notes = append(r.Notes, line...)
		}
	}
	for i := range out {
		out[i].Notes = append(bytes.TrimSpace(out[i].Notes), '\n')
	}
	return out
}
