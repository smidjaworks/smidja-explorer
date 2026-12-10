package extensions

import (
	"context"
	"time"

	"reflib/internal/api"
	"reflib/internal/extensions/runtime"

	c "reflib/internal/contracts"
)

// A docker tool's image pulled before its first start (step 2.2): the
// handshake's 15 s would not cover a download. docker image inspect says
// whether the engine has it; if not, docker pull fetches it, on a line of
// the Queue of its own, within a longer limit.

// The limits of the image's check and pull.
const (
	inspectWithin = 30 * time.Second
	pullWithin    = 30 * time.Minute
)

// pulled makes sure the engine has the image of a docker tool: inspected,
// and pulled when missing. Other runtimes pass.
func (t *Tools) pulled(ctx context.Context, e c.Extension, run toolRun, checked runtime.Result) error {
	if run.Runtime != runtime.Docker || run.Image == "" {
		return nil
	}
	if t.hasImage(ctx, checked.Program, run.Image) {
		return nil
	}
	line := t.x.b.Jobs.Line(api.JobPull, e.ID)
	line.Start(1)
	line.Doing(api.NowFile, run.Image, 0)
	pull, cancel := context.WithTimeout(ctx, t.pullLimit())
	defer cancel()
	logger.Info("pull an extension's image", "extension", e.ID, "image", run.Image)
	_, err := t.x.b.Plat.ProgramOutput(pull, checked.Program, "pull", run.Image)
	line.Doing("", "", 0)
	if err != nil {
		line.End(err)
		logger.Warn("an extension's image was not pulled", "extension", e.ID, "image", run.Image, "err", err)
		return errStart(e.ID, whyPull, err)
	}
	line.Add(1)
	line.End(nil)
	return nil
}

// hasImage says whether the engine has the image.
func (t *Tools) hasImage(ctx context.Context, docker, image string) bool {
	look, cancel := context.WithTimeout(ctx, inspectWithin)
	defer cancel()
	_, err := t.x.b.Plat.ProgramOutput(look, docker, "image", "inspect", image)
	return err == nil
}

// pullLimit is how long a pull may take.
func (t *Tools) pullLimit() time.Duration {
	if t.PullWithin > 0 {
		return t.PullWithin
	}
	return pullWithin
}
