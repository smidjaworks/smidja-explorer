package metadata

import (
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
	f := Field{Origin: FromIPTC, Name: iptcName(number), Text: joinValues(values)}
	if code, ok := iptcCodes[number]; ok {
		f.Code = code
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
	b, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return nil
	}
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
