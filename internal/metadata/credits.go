package metadata

import (
	"strings"
	"time"
)

// Credits is what the merge reads of the metadata (ADR 0045 §5): the
// keywords (IPTC, then XMP subjects) and the creators of the first source
// that names any (XMP, then IPTC, then EXIF), each once.
func Credits(raw map[string]string) (keywords, creators []string) {
	m := Read(raw, time.UTC)
	for _, p := range m.Parts {
		if p.Code != PartRights {
			continue
		}
		for _, f := range p.Fields {
			if f.Code != Creator {
				continue
			}
			for _, name := range strings.Split(f.Text, ", ") {
				creators = append(creators, nonEmpty(name)...)
			}
		}
	}
	return m.Keywords, unique(creators)
}
