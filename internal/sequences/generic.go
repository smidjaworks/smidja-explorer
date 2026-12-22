package sequences

import (
	"strings"
	"unicode"

	"reflib/internal/tags/tagkey"
)

// genericWords are the words a name a program or a camera gives begins
// with: "image (2)", "download (3)", "Screenshot 2026-12-04 at 10.22",
// "IMG_2041". A stem of them says nothing of what the picture is, so two
// such names are never steps of one drawing (ADR 0061 §2).
var genericWords = map[string]bool{
	"image": true, "img": true, "download": true, "unknown": true, "untitled": true, "screenshot": true,
	"capture": true, "photo": true, "scan": true, "new": true, "file": true, "picture": true, "pic": true,
	"clipboard": true, "pasted": true, "export": true, "copy": true, "screen": true, "shot": true,
	// cameras and phones
	"dsc": true, "dscn": true, "dscf": true, "pxl": true, "mvimg": true, "vid": true, "sam": true,
	"gopr": true, "dji": true, "imgp": true, "pict": true,
}

// minHex is how long a stem of hex digits only is to be a hash or an ID a
// site gave, not a name.
const minHex = 16

// Generic says whether a stem is one a program, a site or a camera gives:
// made only of the generic words, numbers and words of one or two letters
// after the first, a number, or a hash.
func Generic(stem string) bool {
	words := strings.FieldsFunc(tagkey.Fold(stem), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if len(words) == 0 {
		return true
	}
	if hexOnly(strings.Join(words, "")) {
		return true
	}
	if !genericWords[words[0]] && !digits(words[0]) {
		return false
	}
	for _, w := range words[1:] {
		if !genericWords[w] && !digits(w) && len([]rune(w)) > 2 {
			return false
		}
	}
	return true
}

// digits says whether a word is a number.
func digits(w string) bool {
	return strings.IndexFunc(w, func(r rune) bool { return !unicode.IsDigit(r) }) < 0
}

// hexOnly says whether a word is all digits, or minHex hex digits or more.
func hexOnly(w string) bool {
	if digits(w) {
		return true
	}
	return len(w) >= minHex && strings.IndexFunc(w, func(r rune) bool {
		return !strings.ContainsRune("0123456789abcdef", r)
	}) < 0
}
