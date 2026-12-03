package palette

import (
	"strconv"
	"strings"
)

// HexCode is a hex code as typed, "#rrggbb", "rrggbb", "#rgb" or "rgb" in
// any case, written as "#rrggbb" in lower case without going through
// OKLab, so the code shown is the one typed; ok is false for anything
// else. FromHex reads the same codes.
func HexCode(text string) (code string, ok bool) {
	h := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(text), "#"))
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		return "", false
	}
	if _, err := strconv.ParseUint(h, 16, 32); err != nil {
		return "", false
	}
	return "#" + h, true
}
