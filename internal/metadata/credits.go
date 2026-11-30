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

// iptcExtNS is the IPTC Extension's XMP namespace.
const iptcExtNS = "http://iptc.org/std/Iptc4xmpExt/2008-02-29/"

// PersonsShown are the people the IPTC Extension names as shown in the
// image (Iptc4xmpExt:PersonInImage, in the XMP packet), each once: what the
// merge reads as people (ADR 0049 §5).
func PersonsShown(raw map[string]string) []string {
	var out []string
	for _, p := range xmpProps(split(raw)[FromXMP]["packet"]) {
		if p.space == iptcExtNS && p.local == "PersonInImage" {
			for _, v := range p.values {
				out = append(out, nonEmpty(v)...)
			}
		}
	}
	return unique(out)
}
