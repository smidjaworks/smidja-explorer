package metadata

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"unicode/utf8"
)

// The IPTC block (IIM): datasets of 0x1C, the record, the dataset's number,
// a two-byte length and the value. Only record 2, the application record,
// says something about the picture.

// iptcCodes are the datasets with a well-known meaning.
var iptcCodes = map[byte]string{5: Title, 80: Creator, 116: Rights, 120: Description}

const iptcKeywords = 25

// iptcNames are the names of the datasets of record 2, as IPTC gives them.
var iptcNames = map[byte]string{
	5: "ObjectName", 10: "Urgency", 15: "Category", 20: "SupplementalCategories",
	25: "Keywords", 40: "SpecialInstructions", 55: "DateCreated", 60: "TimeCreated",
	62: "DigitalCreationDate", 63: "DigitalCreationTime", 65: "OriginatingProgram",
	70: "ProgramVersion", 80: "By-line", 85: "By-lineTitle", 90: "City", 92: "Sub-location",
	95: "Province-State", 100: "Country-PrimaryLocationCode", 101: "Country-PrimaryLocationName",
	103: "OriginalTransmissionReference", 105: "Headline", 110: "Credit", 115: "Source",
	116: "CopyrightNotice", 120: "Caption-Abstract", 122: "Writer-Editor",
}

// readIPTC reads the block, in base64 as the worker sends it. A dataset
// that comes more than once (several creators) is one field, its values
// joined by ", ". A block that holds no dataset is kept whole as "data".
func readIPTC(data string) read {
	var r read
	if data == "" {
		return r
	}
	sets := iptcSets(data)
	if len(sets) == 0 {
		r.other = []Field{{Origin: FromIPTC, Name: "data", Text: data}}
	}
	var order []byte
	byNumber := map[byte][]string{}
	for _, s := range sets {
		if s.number == iptcKeywords {
			r.keywords = append(r.keywords, s.value)
			continue
		}
		if byNumber[s.number] == nil {
			order = append(order, s.number)
		}
		byNumber[s.number] = append(byNumber[s.number], s.value)
	}
	for _, n := range order {
		r.addIPTC(n, byNumber[n])
	}
	return r
}

func (r *read) addIPTC(number byte, values []string) {
	if part, ok := iptcPlaceNames[number]; ok {
		r.keepName(part, joinValues(values))
	}
	f := Field{Origin: FromIPTC, Name: iptcName(number), Text: joinValues(values)}
	if code, ok := iptcCodes[number]; ok {
		f = f.coded(code, values)
		r.fields = append(r.fields, f)
		return
	}
	r.other = append(r.other, f)
}

func iptcName(number byte) string {
	if name, ok := iptcNames[number]; ok {
		return name
	}
	return fmt.Sprintf("2:%d", number)
}

// iptcSet is one dataset of record 2 with a value.
type iptcSet struct {
	number byte
	value  string
}

// iptcSets reads the datasets of record 2, up to the first that does not
// read: the worker cuts a long block.
func iptcSets(data string) []iptcSet {
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return nil
	}
	b := iptcBody(raw)
	var out []iptcSet
	for len(b) >= 5 && b[0] == 0x1C {
		n := int(binary.BigEndian.Uint16(b[3:5]))
		if n&0x8000 != 0 || len(b) < 5+n { // an extended length, or cut
			break
		}
		if v := iptcText(b[5 : 5+n]); b[1] == 2 && b[2] != 0 && v != "" {
			out = append(out, iptcSet{number: b[2], value: v})
		}
		b = b[5+n:]
	}
	return out
}

// A JPEG keeps its IPTC block in a Photoshop resource (APP13), which
// libvips hands on whole: "Photoshop 3.0", then resources of "8BIM", a
// two-byte ID, a name and a four-byte length; the block is ID 0x0404.
const (
	photoshopHead = "Photoshop 3.0\x00"
	resourceMark  = "8BIM"
	iptcResource  = 0x0404
)

// iptcBody is the IPTC datasets of a block: the block itself, or the one
// inside its Photoshop resources.
func iptcBody(b []byte) []byte {
	b = bytes.TrimPrefix(b, []byte(photoshopHead))
	for bytes.HasPrefix(b, []byte(resourceMark)) && len(b) >= 7 {
		id := binary.BigEndian.Uint16(b[4:6])
		name := 1 + int(b[6]) // the length byte and the name, to an even length
		name += name % 2
		at := 6 + name
		if len(b) < at+4 {
			return nil
		}
		n := int(binary.BigEndian.Uint32(b[at : at+4]))
		body := b[at+4:]
		if n > len(body) {
			n = len(body) // cut by the worker: what is there
		}
		if id == iptcResource {
			return body[:n]
		}
		b = body[min(len(body), n+n%2):]
	}
	return b
}

// iptcText is a value as text: UTF-8 when it is, Latin-1 otherwise, as the
// older writers have it.
func iptcText(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	r := make([]rune, len(b))
	for i, c := range b {
		r[i] = rune(c)
	}
	return string(r)
}
