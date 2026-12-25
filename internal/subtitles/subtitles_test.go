package subtitles

import (
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/unicode"

	"reflib/internal/textenc"
)

const czech = "Příliš žluťoučký kůň úpěl ďábelské ódy"

func TestWebVTT(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct{ ext, in, want string }{
		"srt": {
			"srt", "1\r\n00:00:01,500 --> 00:00:03,000\r\n<i>Hello</i> & you\r\nthere\r\n\r\n2\r\n01:00:04,000 --> 01:00:05,000 X1:1\r\n{\\an8}<font color=\"#fff\">Up</font>\r\n",
			"WEBVTT\n\n00:00:01.500 --> 00:00:03.000\nHello &amp; you\nthere\n\n01:00:04.000 --> 01:00:05.000\nUp\n",
		},
		"srt with no empty line between": {
			"srt", "1\n00:00:01,000 --> 00:00:02,000\nOne\n2\n00:00:03,000 --> 00:00:04,000\nTwo",
			"WEBVTT\n\n00:00:01.000 --> 00:00:02.000\nOne\n\n00:00:03.000 --> 00:00:04.000\nTwo\n",
		},
		"srt with an empty line before the words": {
			"srt", "1\n00:00:01,000 --> 00:00:02,000\n\n5 < 6\n",
			"WEBVTT\n\n00:00:01.000 --> 00:00:02.000\n5 &lt; 6\n",
		},
		"srt with an empty line among the words, and a number said": {
			"srt", "1\n00:00:01,000 --> 00:00:02, 500\n- One\n\n- Two\n7\n\n2\n00:00:03,000 --> 00:00:04,000\nThree\n",
			"WEBVTT\n\n00:00:01.000 --> 00:00:02.500\n- One\n- Two\n7\n\n00:00:03.000 --> 00:00:04.000\nThree\n",
		},
		"vtt, an empty one, a note, a number said": {
			"vtt", "WEBVTT\n\n00:01.000 --> 00:02.000\n\nNOTE not shown\n\n00:03.000 --> 00:04.000\n7\n00:05.000 --> 00:06.000\nOn\n",
			"WEBVTT\n\n00:00:03.000 --> 00:00:04.000\n7\n\n00:00:05.000 --> 00:00:06.000\nOn\n",
		},
		"ass, a line on two layers": {
			"ass", "[Events]\nDialogue: 0,0:00:01.00,0:00:02.00,Glow,,0,0,0,,{\\blur4}Hi, you\nDialogue: 1,0:00:01.00,0:00:02.00,Text,,0,0,0,,Hi, you\n",
			"WEBVTT\n\n00:00:01.000 --> 00:00:02.000\nHi, you\n",
		},
		"vtt": {
			"vtt", "WEBVTT - film\n\nNOTE a note\nof two lines\n\nSTYLE\n::cue { color: red }\n\nfirst\n00:01.000 --> 00:02.000 line:0\n<v Anna>Ahoj &amp; &lt;3</v>\n",
			"WEBVTT\n\n00:00:01.000 --> 00:00:02.000\nAhoj &amp; &lt;3\n",
		},
		"ass": {
			"ass", "[Script Info]\nTitle: x\n[V4+ Styles]\nFormat: Name, Fontname\n[Events]\nFormat: Layer, Start, End, Style, Text\n" +
				"Dialogue: 0,0:00:05.00,0:00:06.00,Default,Later\n" +
				"Comment: 0,0:00:01.00,0:00:02.00,Default,not shown\n" +
				"Dialogue: 0,0:00:01.50,0:00:02.00,Default,{\\i1}One,{\\i0} two\\Nthree\n" +
				"Dialogue: 0,0:00:01.00,0:00:02.00,Default,{\\p1}m 0 0 l 1 1{\\p0}\n",
			"WEBVTT\n\n00:00:01.500 --> 00:00:02.000\nOne, two\nthree\n\n00:00:05.000 --> 00:00:06.000\nLater\n",
		},
	} {
		got, err := WebVTT([]byte(tt.in), tt.ext, textenc.Hint{})
		if err != nil || string(got) != tt.want {
			t.Errorf("%s: %v\n%s\nwant\n%s", name, err, got, tt.want)
		}
	}
}

func TestAFileWithNoSubtitlesIsRefused(t *testing.T) {
	t.Parallel()
	for _, in := range []string{"", "no times here", "1\n00:00:02,000 --> 00:00:01,000\nbackwards"} {
		for _, ext := range Exts {
			if got, err := WebVTT([]byte(in), ext, textenc.Hint{}); !errors.Is(err, ErrNone) {
				t.Errorf("%s %q: %q, %v", ext, in, got, err)
			}
		}
	}
}

func TestOlderEncodings(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		enc        encoding.Encoding
		lang, text string
	}{
		"UTF-8":                  {encoding.Nop, "", czech},
		"UTF-8 with a mark":      {unicode.UTF8BOM, "en", czech},
		"UTF-16":                 {unicode.UTF16(unicode.LittleEndian, unicode.ExpectBOM), "", czech},
		"Czech by its name":      {charmap.Windows1250, "cs", "kůň"},
		"Czech by three letters": {charmap.Windows1250, "cze", "kůň"},
		"Czech by its letters":   {charmap.Windows1250, "en", czech},
		"French":                 {charmap.Windows1252, "", "Où est le garçon déjà ?"},
		"Russian by its letters": {charmap.Windows1251, "", "Где он?"},
		"Greek by its name":      {charmap.Windows1253, "el", "Καλημέρα"},
	} {
		data, err := tt.enc.NewEncoder().Bytes([]byte("00:01.000 --> 00:02.000\n" + tt.text + "\n"))
		if err != nil {
			t.Fatal(name, err)
		}
		got, err := WebVTT(data, "srt", textenc.Hint{Named: tt.lang})
		if err != nil || !strings.Contains(string(got), tt.text) {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
}

// What a file was saved in, where its name says no language: its letters
// count before the app's language.
func TestTheLettersCountBeforeTheAppsLanguage(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		enc       encoding.Encoding
		app, text string
	}{
		"Russian in the Czech app":   {charmap.Windows1251, "cs", "Где он сейчас?"},
		"Czech with few letters":     {charmap.Windows1250, "cs", "Kůň tu byl"},
		"UTF-16 without its mark":    {unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM), "cs", czech},
		"UTF-16 the other way round": {unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM), "", czech},
	} {
		data, err := tt.enc.NewEncoder().Bytes([]byte("00:01.000 --> 00:02.000\n" + tt.text + "\n"))
		if err != nil {
			t.Fatal(name, err)
		}
		got, err := WebVTT(data, "srt", textenc.Hint{App: tt.app})
		if err != nil || !strings.Contains(string(got), tt.text) {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
	damaged := "00:01.000 --> 00:02.000\n" + czech + " \xe1 " + czech + "\n"
	if got, err := WebVTT([]byte(damaged), "srt", textenc.Hint{App: "cs"}); err != nil || strings.Count(string(got), czech) != 2 {
		t.Errorf("one damaged byte: %q, %v", got, err)
	}
}

// A file with one time and no end of lines is read in a moment: each line
// added once copied all before it.
func TestALongFileWithOneTimeIsReadAtOnce(t *testing.T) {
	t.Parallel()
	start := time.Now()
	if _, err := WebVTT([]byte("00:01.000 --> 00:02.000\n"+strings.Repeat("a\n", 1<<20)), "srt", textenc.Hint{}); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(start); took > 20*time.Second {
		t.Errorf("took %v", took)
	}
}

func TestLanguageOf(t *testing.T) {
	t.Parallel()
	for label, want := range map[string]string{
		"": "", "en": "en", "EN.forced": "en", "pt-BR": "pt-br", "cze": "cze", "forced": "", "sdh": "", "commentary": "", "2": "",
	} {
		if got := LanguageOf(label); got != want {
			t.Errorf("%q: got %q, want %q", label, got, want)
		}
	}
}
