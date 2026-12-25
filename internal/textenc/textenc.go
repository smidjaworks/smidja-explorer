// Package textenc reads the text of a file in whatever encoding it was
// saved: UTF-8, UTF-16 with its mark or without, or one of those from before
// Unicode, told by the language or by the letters. The subtitles and the
// sidecars are read through it.
package textenc

import (
	"bytes"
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

// Hint is what helps to read a file that is not Unicode: the language its
// name says, and the app's, which counts only where the letters do not
// decide. "" for none.
type Hint struct{ Named, App string }

// older are the encodings text was saved in before Unicode, by the
// language; every other language is Western European.
var older = map[string]encoding.Encoding{
	"cs": charmap.Windows1250, "sk": charmap.Windows1250, "pl": charmap.Windows1250, "hu": charmap.Windows1250,
	"sl": charmap.Windows1250, "hr": charmap.Windows1250, "bs": charmap.Windows1250, "ro": charmap.Windows1250, "sq": charmap.Windows1250,
	"ru": charmap.Windows1251, "uk": charmap.Windows1251, "be": charmap.Windows1251, "bg": charmap.Windows1251, "mk": charmap.Windows1251,
	"el": charmap.Windows1253, "tr": charmap.Windows1254, "he": charmap.Windows1255, "ar": charmap.Windows1256, "fa": charmap.Windows1256,
	"lt": charmap.Windows1257, "lv": charmap.Windows1257, "et": charmap.Windows1257, "vi": charmap.Windows1258, "th": charmap.Windows874,
	"ja": japanese.ShiftJIS, "ko": korean.EUCKR, "zh": simplifiedchinese.GB18030,
}

// spelled are the other letters some files name these languages with: three,
// or those of a country.
var spelled = map[string]string{
	"cze": "cs", "ces": "cs", "slo": "sk", "slk": "sk", "pol": "pl", "hun": "hu", "slv": "sl", "hrv": "hr", "bos": "bs",
	"rum": "ro", "ron": "ro", "alb": "sq", "sqi": "sq", "rus": "ru", "ukr": "uk", "bel": "be", "bul": "bg", "mac": "mk", "mkd": "mk",
	"gre": "el", "ell": "el", "tur": "tr", "heb": "he", "ara": "ar", "per": "fa", "fas": "fa", "lit": "lt", "lav": "lv", "est": "et",
	"cz": "cs", "ua": "uk", "gr": "el", "jp": "ja", "kr": "ko", "cn": "zh", "chs": "zh",
	"vie": "vi", "tha": "th", "jpn": "ja", "kor": "ko", "chi": "zh", "zho": "zh",
}

// Decode is a file's text. Unicode says so itself, by its mark, by the
// zeros of UTF-16 or by being UTF-8; anything else is read by the language.
func Decode(data []byte, hint Hint) string {
	if rest, ok := bytes.CutPrefix(data, []byte("\xef\xbb\xbf")); ok {
		return strings.ToValidUTF8(string(rest), "\uFFFD")
	}
	if bytes.HasPrefix(data, []byte("\xff\xfe")) || bytes.HasPrefix(data, []byte("\xfe\xff")) {
		return decoded(unicode.UTF16(unicode.LittleEndian, unicode.UseBOM), data)
	}
	if order, ok := zeros(data); ok {
		return decoded(unicode.UTF16(order, unicode.IgnoreBOM), data)
	}
	if isUTF8(data) {
		return strings.ToValidUTF8(string(data), "\uFFFD")
	}
	return decoded(olderOf(data, hint), data)
}

// zeros says whether the text is UTF-16 without its mark, and in which
// order: digits, spaces and Latin letters have a zero in every second byte,
// where no other encoding has any.
func zeros(data []byte) (unicode.Endianness, bool) {
	var at [2]int
	head := data[:min(len(data), 1024)]
	for i, b := range head {
		if b == 0 {
			at[i%2]++
		}
	}
	switch few := len(head) / 10; {
	case at[1] > few && at[1] > at[0]:
		return unicode.LittleEndian, true
	case at[0] > few:
		return unicode.BigEndian, true
	}
	return unicode.LittleEndian, false
}

// isUTF8 says whether the text is UTF-8, though a byte here and there is
// damaged: text in an older encoding has hardly a letter that reads as one.
func isUTF8(data []byte) bool {
	letters, bad := 0, 0
	for len(data) > 0 {
		r, n := utf8.DecodeRune(data)
		switch {
		case r == utf8.RuneError && n == 1:
			bad++
		case n > 1:
			letters++
		}
		data = data[n:]
	}
	return bad == 0 || letters > 3*bad
}

func decoded(enc encoding.Encoding, data []byte) string {
	out, err := enc.NewDecoder().Bytes(data)
	if err != nil {
		return strings.ToValidUTF8(string(data), "\uFFFD")
	}
	return string(out)
}

// olderOf is the encoding of a file that is not Unicode: that of the
// language its name says, or what its letters look like, or that of the
// app's language.
func olderOf(data []byte, hint Hint) encoding.Encoding {
	if enc, ok := encodingOf(hint.Named); ok {
		return enc
	}
	if enc, ok := byLetters(data); ok {
		return enc
	}
	if enc, ok := encodingOf(hint.App); ok {
		return enc
	}
	return charmap.Windows1252
}

// encodingOf is the encoding of a language, when one is known for it.
func encodingOf(lang string) (encoding.Encoding, bool) {
	lang = strings.ToLower(lang)
	if lang == "cht" || strings.HasPrefix(lang, "zh-tw") || strings.HasPrefix(lang, "zh-hk") || strings.HasPrefix(lang, "zh-hant") {
		return traditionalchinese.Big5, true
	}
	base, _, _ := strings.Cut(lang, "-")
	if two, ok := spelled[base]; ok {
		base = two
	}
	enc, ok := older[base]
	return enc, ok
}

// byLetters is the encoding the letters tell of: Cyrillic has more letters
// outside ASCII than in it, and Š Ť Ž š ť ž are hardly in any Western
// European text.
func byLetters(data []byte) (encoding.Encoding, bool) {
	letters, high, carons := 0, 0, 0
	for _, b := range data {
		switch {
		case b >= 0x80:
			high++
			if strings.IndexByte("\x8a\x8d\x8e\x9a\x9d\x9e", b) >= 0 {
				carons++
			}
		case b|0x20 >= 'a' && b|0x20 <= 'z':
			letters++
		}
	}
	switch {
	case high > letters:
		return charmap.Windows1251, true
	case carons > 1:
		return charmap.Windows1250, true
	}
	return nil, false
}
