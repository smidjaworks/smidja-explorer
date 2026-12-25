package metadata

import "strings"

// pngCodes are the keywords the PNG standard gives a meaning. Every other
// keyword ("parameters", "prompt", "workflow") keeps its own name.
var pngCodes = map[string]string{
	"Title": Title, "Author": Creator, "Description": Description,
	"Copyright": Rights, "Software": Software, "Comment": Comment,
}

// pngFields is the part "text in the file": every PNG text chunk, by
// keyword, its text as written.
func pngFields(chunks map[string]string) []Field {
	var out []Field
	for _, k := range sortedKeys(chunks) {
		out = append(out, Field{Code: pngCodes[k], Origin: FromPNG, Name: k, Text: chunks[k]})
	}
	return out
}

// rightsFields is the part "description and rights": for each well-known
// field, the first source that gives it, XMP before IPTC before EXIF. A later
// source that says something else goes to the other fields.
func rightsFields(sources ...[]Field) (fields, rest []Field) {
	byCode := map[string]Field{}
	for _, source := range sources {
		for _, f := range source {
			first, seen := byCode[f.Code]
			switch {
			case !seen:
				byCode[f.Code] = f
			case first.Text != f.Text:
				rest = append(rest, f)
			}
		}
	}
	for _, code := range []string{Title, Creator, Rights, Description} {
		if f, ok := byCode[code]; ok {
			fields = append(fields, f)
		}
	}
	return fields, rest
}

// coded is the field with its well-known meaning, a creator's with the names
// it joins.
func (f Field) coded(code string, values []string) Field {
	f.Code = code
	if code == Creator {
		f.Names = values
	}
	return f
}

func joinValues(values []string) string {
	return strings.Join(values, ", ")
}
