package filegroups

import (
	"strings"
	"testing"

	"reflib/internal/filegroups/grouptest"

	c "reflib/internal/contracts"
)

func TestGroupersConform(t *testing.T) {
	t.Parallel()
	for _, g := range All() {
		t.Run(g.Name(), func(t *testing.T) { t.Parallel(); grouptest.Run(t, g) })
	}
}

// told is the groups as one line each: "lead: part role label, ...".
func told(groups []c.FoundGroup) string {
	var lines []string
	for _, g := range groups {
		var parts []string
		for _, p := range g.Parts {
			parts = append(parts, strings.TrimSpace(p.Name+" "+string(p.Role)+" "+p.Label))
		}
		lines = append(lines, g.Lead+": "+strings.Join(parts, ", "))
	}
	return strings.Join(lines, "\n")
}

func TestFind(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ files, want string }{
		"the languages of a film":        {"film.mp4 film.srt film.en.srt film.cs.forced.ass", "film.mp4: film.cs.forced.ass subtitle cs.forced, film.en.srt subtitle en, film.srt subtitle"},
		"in any case":                    {"Film.MP4 fILM.En.SRT", "Film.MP4: fILM.En.SRT subtitle En"},
		"the longest name wins":          {"a.mp4 a.b.mkv a.b.en.srt", "a.b.mkv: a.b.en.srt subtitle en"},
		"two films of a name have none":  {"film.mp4 film.mkv film.srt film.mp4.xmp", "film.mp4: film.mp4.xmp sidecar"},
		"two of the longest name either": {"a.mp4 a.b.mp4 a.b.mkv a.b.srt", ""},
		"a name is ended by a dot":       {"film.mp4 filming.srt", ""},
		"no film":                        {"film.srt film.png", ""},
		"a raw, with its own sidecar":    {"d.jpg d.nef d.nef.xmp d.jpg.xmp", "d.jpg: d.jpg.xmp sidecar, d.nef raw\nd.nef: d.nef.xmp sidecar"},
		"a raw alone":                    {"d.nef d.nef.xmp d.png", "d.nef: d.nef.xmp sidecar"},
		"a subtitle's own sidecar":       {"f.mp4 f.srt f.srt.xmp", "f.mp4: f.srt subtitle\nf.srt: f.srt.xmp sidecar"},
	} {
		if got := told(Find(strings.Fields(tc.files), All())); got != tc.want {
			t.Errorf("%s:\n%s\nwant\n%s", name, got, tc.want)
		}
	}
	if got := Find([]string{"film.mp4", "film.srt"}, nil); len(got) != 0 {
		t.Errorf("with every grouper off: %+v", got)
	}
	if got := Find([]string{"film.mp4", "film.srt"}, All())[0].Parts[0].FoundBy; got != "subtitles@1" {
		t.Errorf("found by %q", got)
	}
}
