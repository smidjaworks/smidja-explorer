// Package subtitles reads a film's subtitle files and gives them as WebVTT,
// the one form the web view plays (ADR 0083 §5): SubRip (.srt), WebVTT
// (.vtt) and SubStation Alpha (.ass, .ssa). The words and their times are
// kept; the styling, the places and the drawings are left out. The text of a
// file is read in whatever encoding it was saved (internal/textenc).
package subtitles

import (
	"cmp"
	"errors"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"reflib/internal/textenc"
)

// Exts are the extensions of the files read here.
var Exts = []string{"srt", "vtt", "ass", "ssa"}

// ErrNone is a file that holds no subtitles.
var ErrNone = errors.New("no subtitles in the file")

// cue is some words, line by line, and when they are shown.
type cue struct {
	from, to time.Duration
	lines    []string
}

var language = regexp.MustCompile(`^[A-Za-z]{2,3}(-[A-Za-z0-9]{2,8})*$`)

// LanguageOf is the language a subtitle's label starts with, as the file's
// name writes it ("en" of "en.forced"); "" for a label that names none.
func LanguageOf(label string) string {
	first, _, _ := strings.Cut(label, ".")
	if !language.MatchString(first) || strings.EqualFold(first, "sdh") { // sdh says they are for the deaf
		return ""
	}
	return strings.ToLower(first)
}

// WebVTT is a subtitle file as WebVTT. ext is its extension, without the
// dot.
func WebVTT(data []byte, ext string, hint textenc.Hint) ([]byte, error) {
	lines := strings.Split(strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(textenc.Decode(data, hint)), "\n")
	var cues []cue
	switch strings.ToLower(ext) {
	case "ass", "ssa":
		cues = readEvents(lines)
	default:
		cues = readBlocks(lines, strings.EqualFold(ext, "vtt") || strings.HasPrefix(lines[0], "WEBVTT"))
	}
	if cues = shown(cues); len(cues) == 0 {
		return nil, ErrNone
	}
	return write(cues), nil
}

// shown are the cues with words, by their start. The same words at the same
// time stand once: a .ass file draws a line on two layers for its glow.
func shown(cues []cue) []cue {
	type key struct {
		from, to time.Duration
		text     string
	}
	seen := map[key]bool{}
	cues = slices.DeleteFunc(cues, func(c cue) bool {
		k := key{c.from, c.to, strings.Join(c.lines, "\n")}
		if k.text == "" || c.to <= c.from || seen[k] {
			return true
		}
		seen[k] = true
		return false
	})
	slices.SortStableFunc(cues, func(a, b cue) int { return cmp.Compare(a.from, b.from) })
	return cues
}

// write is the cues as a WebVTT file.
func write(cues []cue) []byte {
	var b strings.Builder
	b.WriteString("WEBVTT\n")
	for _, c := range cues {
		fmt.Fprintf(&b, "\n%s --> %s\n%s\n", stamp(c.from), stamp(c.to), html.EscapeString(strings.Join(c.lines, "\n")))
	}
	return []byte(b.String())
}

// stamp is a time as WebVTT writes it: 01:02:03.456.
func stamp(d time.Duration) string {
	ms := d.Milliseconds()
	return fmt.Sprintf("%02d:%02d:%02d.%03d", ms/3_600_000, ms/60_000%60, ms/1000%60, ms%1000)
}

const clock = `(?:(\d{1,3}):)?(\d{1,2}):(\d{1,2})(?:[.,:] ?(\d{1,3}))?`

var (
	timing    = regexp.MustCompile(`^\s*` + clock + `\s*-->\s*` + clock)
	oneTime   = regexp.MustCompile(`^\s*` + clock + `\s*$`)
	tag       = regexp.MustCompile(`</?[A-Za-z][^<>]*>|<\d[\d:.]*>`)
	override  = regexp.MustCompile(`\{[^{}]*\}`)
	drawingOn = regexp.MustCompile(`\\p(\d+)`)
)

// timeOf is the time a clock's four groups give.
func timeOf(part []string) time.Duration {
	n := func(s string) time.Duration {
		v, _ := strconv.Atoi(s) // digits only, or none at all
		return time.Duration(v)
	}
	fraction := (part[3] + "000")[:3] // ".5" is half a second
	return n(part[0])*time.Hour + n(part[1])*time.Minute + n(part[2])*time.Second + n(fraction)*time.Millisecond
}

// readBlocks reads SubRip and WebVTT: a line with the times, then the words.
// In WebVTT an empty line ends them, and what stands outside is a name, a
// note or a style. In SubRip some files have empty lines among the words,
// so they go on to the next times, less the number that stands before those.
func readBlocks(lines []string, vtt bool) []cue {
	var cues []cue
	open := false
	for _, line := range lines {
		if m := timing.FindStringSubmatch(line); m != nil {
			if open && !vtt {
				dropNumber(&cues[len(cues)-1])
			}
			cues = append(cues, cue{from: timeOf(m[1:5]), to: timeOf(m[5:9])})
			open = true
			continue
		}
		words := strings.TrimSpace(line)
		switch {
		case words == "":
			open = open && !vtt
		case open:
			cues[len(cues)-1].add(plain(words))
		}
	}
	return cues
}

// dropNumber takes off the number of the next subtitle, the last line
// before its times.
func dropNumber(c *cue) {
	if last := len(c.lines) - 1; last >= 0 {
		if _, err := strconv.Atoi(c.lines[last]); err == nil {
			c.lines = c.lines[:last]
		}
	}
}

// maxLines is the most lines one cue keeps: more is no subtitle, and would
// cover the film.
const maxLines = 20

// add adds a line of words, if any is left of it.
func (c *cue) add(line string) {
	if line != "" && len(c.lines) < maxLines {
		c.lines = append(c.lines, line)
	}
}

// plain is a line without its markup: <i>, <font …>, <v Anna>, and the {\an8}
// some SubRip files borrow.
func plain(line string) string {
	line = override.ReplaceAllStringFunc(line, func(s string) string {
		if strings.HasPrefix(s, `{\`) {
			return ""
		}
		return s
	})
	return strings.TrimSpace(html.UnescapeString(tag.ReplaceAllString(line, "")))
}

// readEvents reads SubStation Alpha: the Dialogue lines of its [Events], by
// the columns its Format line names.
func readEvents(lines []string) []cue {
	var cues []cue
	columns := []string{"layer", "start", "end", "style", "name", "marginl", "marginr", "marginv", "effect", "text"}
	events := false
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			events = strings.EqualFold(line, "[Events]")
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !events || !ok {
			continue
		}
		switch strings.ToLower(key) {
		case "format":
			columns = strings.Split(strings.ToLower(strings.ReplaceAll(value, " ", "")), ",")
		case "dialogue":
			if c, ok := eventOf(columns, value); ok {
				cues = append(cues, c)
			}
		}
	}
	return cues
}

// eventOf is a Dialogue line as a cue; false for one that cannot be read.
func eventOf(columns []string, value string) (cue, bool) {
	fields := strings.SplitN(value, ",", len(columns)) // the words come last and may hold commas
	if len(fields) != len(columns) {
		return cue{}, false
	}
	at := func(name string) string {
		if i := slices.Index(columns, name); i >= 0 {
			return fields[i]
		}
		return ""
	}
	from, to := oneTime.FindStringSubmatch(at("start")), oneTime.FindStringSubmatch(at("end"))
	if from == nil || to == nil {
		return cue{}, false
	}
	return cue{from: timeOf(from[1:]), to: timeOf(to[1:]), lines: eventLines(at("text"))}, true
}

// eventLines is the words of a Dialogue line: without its {\…} overrides, and
// without what is drawn between {\p1} and {\p0}.
func eventLines(s string) []string {
	var b strings.Builder
	drawing := false
	for s != "" {
		at := override.FindStringIndex(s)
		if at == nil {
			at = []int{len(s), len(s)}
		}
		if !drawing {
			b.WriteString(s[:at[0]])
		}
		for _, m := range drawingOn.FindAllStringSubmatch(s[at[0]:at[1]], -1) {
			drawing = m[1] != "0"
		}
		s = s[at[1]:]
	}
	var c cue
	for line := range strings.SplitSeq(strings.NewReplacer(`\N`, "\n", `\n`, "\n", `\h`, " ").Replace(b.String()), "\n") {
		c.add(strings.TrimSpace(line))
	}
	return c.lines
}
