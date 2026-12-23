package thumbwork

import (
	"context"
	"errors"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"
	"reflib/internal/thumbs"
)

// The settings say ffmpeg is looked for until it is known, then the one in
// use, with the revision of what was last sent.
func TestTheVideoSupportIsLookingUntilAToolIsKnown(t *testing.T) {
	t.Parallel()
	w, sent := newVideoWork(t), &apptest.Events{}
	w.Emit = sent.Add
	if got := w.VideoSupport(); got.Source != api.VideoLooking || got.Version != "" {
		t.Errorf("before a tool is known: %+v", got)
	}
	for _, now := range []api.VideoSupport{{Source: "path", Version: "8"}, {Source: api.VideoNone}} {
		var tool VideoTool
		if now.Source != api.VideoNone {
			tool = &fakeVideos{}
		}
		must(t, w.UseVideoTool(tctx, tool, now))
		got := w.VideoSupport()
		if got.Source != now.Source || got.Version != now.Version || got != sent.Last(api.EvVideoSupport) {
			t.Errorf("the support %+v, sent %+v, want %+v", got, sent.Last(api.EvVideoSupport), now)
		}
	}
}

// The tool is let go once the videos it reads are read, and no other video
// is given to it meanwhile; a caller that gives up waiting is told.
func TestLettingTheVideoToolGoWaitsForTheVideoBeingRead(t *testing.T) {
	t.Parallel()
	w := newVideoWork(t)
	must(t, w.UseVideoTool(tctx, &fakeVideos{}, api.VideoSupport{Source: "path", Version: "8"}))
	reader := &w.Thumbs.StandIns.videos
	_, read := reader.use()
	given, giveUp := context.WithCancel(tctx)
	ended := make(chan error, 1)
	go func() { ended <- w.LetVideoToolGo(given) }()
	testkit.Eventually(t, "no video given to the tool", func() bool { return !reader.there() })
	select {
	case err := <-ended:
		t.Fatalf("let go while a video is read: %v", err)
	default:
	}
	giveUp()
	if err := <-ended; !errors.Is(err, context.Canceled) {
		t.Errorf("given up: %v", err)
	}
	read()

	must(t, w.UseVideoTool(tctx, &fakeVideos{}, api.VideoSupport{Source: "path", Version: "8"}))
	_, read = reader.use()
	go func() { ended <- w.LetVideoToolGo(tctx) }()
	testkit.Eventually(t, "no video given to the tool", func() bool { return !reader.there() })
	read()
	must(t, <-ended)
}

// With nothing that reads videos there is nothing to wait for.
func TestLettingNoVideoToolGoIsDoneAtOnce(t *testing.T) {
	t.Parallel()
	lib, files := memlib.New(), platformtest.NewFake()
	bare := NewThumbwork(apptest.NewBase(lib, files, files))
	must(t, bare.LetVideoToolGo(tctx))
	bare.Thumbs = NewThumbs(thumbs.NewMemory(), &fakeMaker{}, lib, files)
	t.Cleanup(bare.Thumbs.Close)
	must(t, bare.LetVideoToolGo(tctx)) // no stand-ins
	must(t, newVideoWork(t).LetVideoToolGo(tctx))
}
