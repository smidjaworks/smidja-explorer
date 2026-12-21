package main

import (
	"fmt"
	"os"
	"regexp"

	"reflib/internal/userguide"
)

// guideSite is where the guide's articles are on the web; a release's notes link them there.
const guideSite = "https://smidjaworks.github.io/smidja-explorer/guide/"

// articleLink is a link to another article, by its file name.
var articleLink = regexp.MustCompile(`\]\(([a-z0-9-]+)\.md(#[^)]*)?\)`)

// notes are a version's notes: its section of the guide's What is new, the articles linked on the site.
func notes(root, version string) ([]byte, error) {
	if _, err := notesIn(root, "cs", version); err != nil { // the site and the app show the Czech ones
		return nil, err
	}
	found, err := notesIn(root, "en", version)
	if err != nil {
		return nil, err
	}
	return articleLink.ReplaceAll(found, []byte("]("+guideSite+"$1/$2)")), nil
}

func notesIn(root, lang, version string) ([]byte, error) {
	file := "docs/guide/" + lang + "/" + userguide.ReleasesArticle + ".md"
	src, err := os.ReadFile(inRoot(root, file))
	if err != nil {
		return nil, err
	}
	_, body, err := userguide.SplitFront(src)
	if err != nil {
		return nil, err
	}
	for i, r := range userguide.Releases(body) {
		if r.Version != version {
			continue
		}
		if i != 0 {
			return nil, fmt.Errorf("%s: %s is not the newest version there", file, version)
		}
		if len(r.Notes) < 2 {
			return nil, fmt.Errorf("%s says nothing of %s", file, version)
		}
		return r.Notes, nil
	}
	return nil, fmt.Errorf("%s has no section for version %s", file, version)
}
