package app

import (
	"context"
	"path/filepath"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/platform/program"
	"reflib/internal/video"

	c "reflib/internal/contracts"
)

// ffmpeg is looked for in the background: the app's own first, the one on
// this computer without it, none when neither is there; the settings show
// which, and moving the app's own away has no video read until it is
// looked for again (ADR 0082).
func TestTheVideoToolIsFoundInTheBackground(t *testing.T) {
	t.Parallel()
	core, plat, _ := newCore(t)
	memThumbs(core, &fakeMaker{})
	core.Thumbs.StandIns = thumbwork.NewStandIns(t.TempDir(), core.Files)
	t.Cleanup(core.Thumbs.StandIns.Close)
	own, there := t.TempDir(), ""
	core.VideoDir = func(context.Context) string { return there }
	plat.Found, plat.Outputs = map[string]c.FoundProgram{}, map[string]string{}
	put := func(at string, dir, version string) {
		for _, name := range []string{"ffmpeg", "ffprobe"} {
			path, key := filepath.Join(dir, program.File(name)), name
			if at != "" {
				key = filepath.Join(at, program.File(name))
			}
			plat.Found[key] = c.FoundProgram{Path: path}
			plat.Outputs[path+" -version"] = "ffmpeg version " + version + " Copyright (c) the developers"
		}
	}
	look := func(want api.VideoSupport) {
		t.Helper()
		core.LookForVideoTool()
		core.Life.Wait()
		got, err := NewSettingsService(core).VideoSupport()
		must(t, err)
		if got.Source != want.Source || got.Version != want.Version {
			t.Errorf("found %+v, want %+v", got, want)
		}
	}
	look(api.VideoSupport{Source: api.VideoNone})
	put("", filepath.Join(own, "path"), "7.1")
	look(api.VideoSupport{Source: string(video.FromPath), Version: "7.1"})
	there = own
	look(api.VideoSupport{Source: string(video.FromPath), Version: "7.1"}) // its folder is empty
	put(own, own, "8.0")
	look(api.VideoSupport{Source: string(video.FromPack), Version: "8.0"})
	must(t, core.StopVideos(tctx))
}
