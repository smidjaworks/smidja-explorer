package filegroups

import (
	"path/filepath"
	"slices"
	"strings"

	c "reflib/internal/contracts"
)

// SubtitleExts are the extensions of the subtitles the app reads.
var SubtitleExts = []string{"srt", "vtt", "ass", "ssa"}

// Subtitles finds the subtitles of a video: film.srt, film.en.srt and
// film.en.forced.srt of film.mp4.
type Subtitles struct{}

func (Subtitles) Name() string { return "subtitles" }

func (Subtitles) Version() int { return 1 }

// Group gives each subtitle to the video with the longest name it starts
// with, ended by a dot. Two videos of that name leave it alone.
func (Subtitles) Group(files []c.GroupInput) []c.FoundGroup {
	videos := map[string][]string{} // by the key of the name without its ending
	for _, f := range files {
		if f.Kind == c.KindVideo {
			key := c.NameKey(stem(f.Name))
			videos[key] = append(videos[key], f.Name)
		}
	}
	byLead := map[string][]c.FoundPart{}
	for _, f := range files {
		if !slices.Contains(SubtitleExts, c.FileExt(f.Name)) {
			continue
		}
		if lead, label := videoOf(videos, stem(f.Name)); lead != "" {
			byLead[lead] = append(byLead[lead], c.FoundPart{Name: f.Name, Role: c.PartSubtitle, Label: label})
		}
	}
	return sorted(byLead)
}

// videoOf is the one video a subtitle's name, without its ending, belongs
// to, and what the name says after the video's; "" for none.
func videoOf(videos map[string][]string, name string) (lead, label string) {
	for end := len(name); end > 0; end = strings.LastIndexByte(name[:end], '.') {
		if found := videos[c.NameKey(name[:end])]; len(found) > 0 {
			if len(found) > 1 {
				return "", ""
			}
			return found[0], strings.TrimPrefix(name[end:], ".")
		}
	}
	return "", ""
}

// stem is a name without its ending.
func stem(name string) string { return strings.TrimSuffix(name, filepath.Ext(name)) }
