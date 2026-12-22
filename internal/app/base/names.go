package base

import (
	"strings"

	"reflib/internal/tags/tagkey"
)

// CompareNames orders two names as the list shows them: folded, then as
// written.
func CompareNames(a, b string) int {
	if d := strings.Compare(tagkey.Fold(a), tagkey.Fold(b)); d != 0 {
		return d
	}
	return strings.Compare(a, b)
}
