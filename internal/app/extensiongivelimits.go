package app

import (
	"net/url"
	"regexp"
	"unicode/utf8"

	"reflib/internal/extensions"
)

// The given file's limits (internal/extensions/schema, givenFile): a text
// past its own is cut with an ellipsis and a list is cut short, so one long
// value never has the app's own schema refuse the whole call. An address is
// never cut in the middle, which would name another page.

const (
	givenText     = 20_000 // a metadata value, the description, the note
	givenName     = 200    // a tag, a sidecar's name, a metadata label
	givenFileName = 400
	givenModel    = 100
	givenSite     = 40
	givenArtist   = 500
	givenPlace    = 500
	givenHost     = 400  // the address a file was downloaded from
	givenLink     = 2000 // a referrer, a post's address

	givenTags     = 5000
	givenSidecars = 20
	givenNames    = 500 // a sidecar's
	givenParts    = 20  // of metadata
	givenFields   = 500 // of a part
)

// cutGiven is text in at most n characters, its end an ellipsis when it
// was cut.
func cutGiven(text string, n int) string {
	if utf8.RuneCountInString(text) <= n {
		return text
	}
	return string([]rune(text)[:n-1]) + "…"
}

// givenAddress is a web address in at most n characters: whole, else
// without its query and fragment, else its site alone, else none.
func givenAddress(address string, n int) string {
	if utf8.RuneCountInString(address) <= n {
		return address
	}
	u, err := url.Parse(address)
	if err != nil {
		return ""
	}
	page := url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path, RawPath: u.RawPath}
	site := url.URL{Scheme: u.Scheme, Host: u.Host, Path: "/"}
	for _, shorter := range []string{page.String(), site.String()} {
		if u.Host != "" && utf8.RuneCountInString(shorter) <= n {
			return shorter
		}
	}
	return ""
}

// givenOrigin is where Windows says a file was downloaded from; nil when
// neither address can be given.
func givenOrigin(host, referrer string) *extensions.Origin {
	out := extensions.Origin{Host: givenAddress(host, givenHost), Referrer: givenAddress(referrer, givenLink)}
	if out == (extensions.Origin{}) {
		return nil
	}
	return &out
}

// md5Text is an MD5 as the schema has it.
var md5Text = regexp.MustCompile(`^[0-9a-f]{32}$`)

// givenMD5 is a file's MD5, "" for one that is none.
func givenMD5(md5 string) string {
	if !md5Text.MatchString(md5) {
		return ""
	}
	return md5
}
