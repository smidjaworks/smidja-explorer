package subtitles

import (
	"bytes"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/encoding/unicode"
)

var language = regexp.MustCompile(`^[A-Za-z]{2,3}(-[A-Za-z0-9]{2,8})*$`)

// older are the encodings subtitles were saved in before Unicode, by the
// language; every other language is Western European.
var older = map[string]encoding.Encoding{
	"cs": charmap.Windows1250, "sk": charmap.Windows1250, "pl": charmap.Windows1250, "hu": charmap.Windows1250,
	"sl": charmap.Windows1250, "hr": charmap.Windows1250, "bs": charmap.Windows1250, "ro": charmap.Windows1250, "sq": charmap.Windows1250,
	"ru": charmap.Windows1251, "uk": charmap.Windows1251, "be": charmap.Windows1251, "bg": charmap.Windows1251, "mk": charmap.Windows1251,
	"el": charmap.Windows1253, "tr": charmap.Windows1254, "he": charmap.Windows1255, "ar": charmap.Windows1256, "fa": charmap.Windows1256,
	"lt": charmap.Windows1257, "lv": charmap.Windows1257, "et": charmap.Windows1257, "vi": charmap.Windows1258, "th": charmap.Windows874,
	"ja": japanese.ShiftJIS, "ko": korean.EUCKR, "zh": simplifiedchinese.GB18030,
}

// spelled are the three letters some files name these languages with.
var spelled = map[string]string{
	"cze": "cs", "ces": "cs", "slo": "sk", "slk": "sk", "pol": "pl", "hun": "hu", "slv": "sl", "hrv": "hr", "bos": "bs",
	"rum": "ro", "ron": "ro", "alb": "sq", "sqi": "sq", "rus": "ru", "ukr": "uk", "bel": "be", "bul": "bg", "mac": "mk", "mkd": "mk",
	"gre": "el", "ell": "el", "tur": "tr", "heb": "he", "ara": "ar", "per": "fa", "fas": "fa", "lit": "lt", "lav": "lv", "est": "et",
	"vie": "vi", "tha": "th", "jpn": "ja", "kor": "ko", "chi": "zh", "zho": "zh",
}

// LanguageOf is the language a subtitle's label starts with, as the file's
// name writes it ("en" of "en.forced"); "" for a label that names none.
func LanguageOf(label string) string {
	first, _, _ := strings.Cut(label, ".")
	if !language.MatchString(first) || strings.EqualFold(first, "sdh") { // sdh says they are for the deaf
		return ""
	}
	return strings.ToLower(first)
}

// decode is a file's text. Unicode says so itself, by its mark or by being
// valid UTF-8; anything else is read by the language.
func decode(data []byte, lang string) string {
	if rest, ok := bytes.CutPrefix(data, []byte("\xef\xbb\xbf")); ok {
		return strings.ToValidUTF8(string(rest), "\uFFFD")
	}
	if bytes.HasPrefix(data, []byte("\xff\xfe")) || bytes.HasPrefix(data, []byte("\xfe\xff")) {
		return decoded(unicode.UTF16(unicode.LittleEndian, unicode.UseBOM), data)
	}
	if utf8.Valid(data) {
		return string(data)
	}
	return decoded(olderOf(data, lang), data)
}

func decoded(enc encoding.Encoding, data []byte) string {
	out, err := enc.NewDecoder().Bytes(data)
	if err != nil {
		return strings.ToValidUTF8(string(data), "\uFFFD")
	}
	return string(out)
}

// olderOf is the encoding of a file that is not Unicode: that of its
// language, or of what its letters look like where the language has none.
func olderOf(data []byte, lang string) encoding.Encoding {
	lang = strings.ToLower(lang)
	if strings.HasPrefix(lang, "zh-tw") || strings.HasPrefix(lang, "zh-hk") || strings.HasPrefix(lang, "zh-hant") {
		return traditionalchinese.Big5
	}
	base, _, _ := strings.Cut(lang, "-")
	if two, ok := spelled[base]; ok {
		base = two
	}
	if enc, ok := older[base]; ok {
		return enc
	}
	letters, high, carons := 0, 0, 0
	for _, b := range data {
		switch {
		case b >= 0x80:
			high++
			if strings.IndexByte("\x8a\x8d\x8e\x9a\x9d\x9e", b) >= 0 { // Š Ť Ž š ť ž, which Western European text hardly has
				carons++
			}
		case b|0x20 >= 'a' && b|0x20 <= 'z':
			letters++
		}
	}
	switch {
	case high > letters:
		return charmap.Windows1251 // more letters outside ASCII than in it
	case carons > 1:
		return charmap.Windows1250
	}
	return charmap.Windows1252
}
