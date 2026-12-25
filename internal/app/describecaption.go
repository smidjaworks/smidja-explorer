package app

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// A file's description for the viewer (board 83): the description model
// in use wrote it, or an earlier model, whose description stays until the
// new one is written; and how far the description model is with the file.

// fieldOrder is the order of the fields the prompts ask for; any other
// follows by name.
var fieldOrder = []string{"subject", "setting", "style", "text", "people"}

// currentCaption is the description shown of a file's captioner evidence:
// the newest of the model in use, else the newest of any.
func currentCaption(rows []c.Evidence, model string) (c.Evidence, bool) {
	var best c.Evidence
	found := false
	for _, e := range rows {
		if e.Producer != c.ProducerCaptioner || e.Kind != c.EvidenceCaption {
			continue
		}
		if !found || betterCaption(e, best, model) {
			best, found = e, true
		}
	}
	return best, found
}

// betterCaption says e is shown before was: the model in use's first,
// then the newer.
func betterCaption(e, was c.Evidence, model string) bool {
	if (e.Model == model) != (was.Model == model) {
		return e.Model == model
	}
	return e.CreatedAt.After(was.CreatedAt)
}

// descriptionOf is a caption row as the viewer shows it; a payload that
// does not read gives the empty text.
func descriptionOf(e c.Evidence, model string) api.Description {
	cp, _ := c.ReadCaption(e.Payload)
	out := api.Description{
		Text: cp.Text, Fields: descriptionFields(cp.Fields), Model: e.Model, Prompt: cp.Prompt,
		MadeMs: ms(e.CreatedAt), Current: e.Model == model,
	}
	return out
}

// descriptionFields are the fields in fieldOrder, then the others by name.
func descriptionFields(fields map[string]string) []api.DescriptionField {
	out := make([]api.DescriptionField, 0, len(fields))
	for name, value := range fields {
		out = append(out, api.DescriptionField{Name: name, Value: value})
	}
	rank := func(name string) int {
		if i := slices.Index(fieldOrder, name); i >= 0 {
			return i
		}
		return len(fieldOrder)
	}
	slices.SortFunc(out, func(a, b api.DescriptionField) int {
		return cmp.Or(cmp.Compare(rank(a.Name), rank(b.Name)), cmp.Compare(a.Name, b.Name))
	})
	return out
}

// description is a file's description and its state.
func (k *Core) description(ctx context.Context, file c.FileID) (api.Description, error) {
	role, inUse := models.Role{}, false
	if k.Models != nil {
		role, inUse = k.Models.Registry().Captioner()
	}
	model := ""
	if inUse {
		model = role.Info().ID
	}
	rows, err := k.Lib.EvidenceOf(ctx, c.ProducerCaptioner, []c.FileID{file})
	if err != nil {
		return api.Description{}, err
	}
	out := api.Description{Fields: []api.DescriptionField{}}
	if e, ok := currentCaption(rows[file], model); ok {
		out = descriptionOf(e, model)
	}
	if !inUse {
		out.State = api.DescriptionNoModel
	} else if err := k.describedState(ctx, file, model, &out); err != nil {
		return out, err
	}
	return k.ownDescription(ctx, file, out)
}

// describedState says how far the description model is with the file: its
// job's state, what holds it, or done.
func (k *Core) describedState(ctx context.Context, file c.FileID, model string, out *api.Description) error {
	jobs, err := k.Lib.JobsFor(ctx, c.JobDescribe, []c.FileID{file})
	if err != nil {
		return err
	}
	i := slices.IndexFunc(jobs, func(j c.Job) bool { return j.Producer == c.ProducerCaptioner && j.Model == model })
	switch {
	case i < 0 && out.Current:
		out.State = api.DescriptionDone
	case i < 0 && k.Describe != nil && !k.Describe.describeAll.Load():
		out.State = api.DescriptionNotAsked
	case i < 0:
		out.State = api.DescriptionNone
	default:
		out.State, out.Reason = k.jobDescribed(jobs[i])
	}
	return nil
}

// jobDescribed is the state of a file's description job, with its reason.
func (k *Core) jobDescribed(j c.Job) (state, reason string) {
	switch j.State {
	case c.JobFailed:
		return api.DescriptionFailed, j.LastError
	case c.JobRunning:
		return api.DescriptionWorking, ""
	}
	if r := k.Jobs.HoldReason(true); r == api.ReasonUserPause {
		return api.DescriptionPaused, ""
	} else if r != "" {
		return api.DescriptionHeld, r
	}
	if k.Describe != nil {
		if wait := k.Describe.waitOf(j.Model); wait != "" {
			return api.DescriptionWaiting, wait
		}
	}
	return api.DescriptionPending, ""
}

// descriptionTexts are the texts the text model embeds of the files (ADR
// 0059 §4): each file's description shown, the owner's words, else its
// text then its fields in fieldOrder, one a line; "" for a file without one. nil for any other
// role.
func (d *Describe) descriptionTexts(ctx context.Context, reader models.Role, files []c.FileID) (map[c.FileID]string, error) {
	if !reader.ReadsDescriptions() {
		return nil, nil
	}
	return d.ShownTexts(ctx, files)
}

// ShownTexts are the files' descriptions as the text model reads them:
// the owner's words, else the description model in use's; "" for a file
// without one.
func (d *Describe) ShownTexts(ctx context.Context, files []c.FileID) (map[c.FileID]string, error) {
	model := ""
	if role, ok := d.roles().Captioner(); ok {
		model = role.Info().ID
	}
	rows, err := d.lib.EvidenceOf(ctx, c.ProducerCaptioner, files)
	if err != nil {
		return nil, err
	}
	own, err := d.lib.EvidenceOf(ctx, c.ProducerManual, files)
	if err != nil {
		return nil, err
	}
	out := make(map[c.FileID]string, len(files))
	for _, f := range files {
		if e, ok := ownCaptionOf(own[f]); ok {
			out[f] = embeddedText(editedOver(e, api.Description{}))
		} else if e, ok := currentCaption(rows[f], model); ok {
			out[f] = embeddedText(descriptionOf(e, model))
		}
	}
	return out, nil
}

// embeddedText is a description as the text model reads it.
func embeddedText(d api.Description) string {
	lines := []string{d.Text}
	for _, f := range d.Fields {
		lines = append(lines, f.Value)
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// describeAgain has the text model read the files' descriptions again:
// they were just written (ADR 0059 §4); in a switch, the pending one too,
// which may have read them already. Without a text model, nothing.
func (d *Describe) describeAgain(ctx context.Context, files []c.FileID) {
	for _, role := range d.withStores(d.roles().Running(c.KindImage)) {
		if !role.ReadsDescriptions() {
			continue
		}
		info := role.Info()
		jobs := conv.Map(files, func(f c.FileID) c.Job {
			return c.Job{File: f, Kind: c.JobDescribe, Producer: info.Producer, Model: info.ID, Priority: c.PriorityBacklog, Rank: role.Rank}
		})
		if err := d.lib.Ensure(ctx, jobs, true); err != nil {
			describeLog.Error("the descriptions' vectors", "n", len(files), "err", err)
		}
	}
}

// textsSince has the text model read again the descriptions that changed
// while it read them: a change makes no job beside the one running.
func (d *Describe) textsSince(ctx context.Context, files []batchFile, written []c.FileID) {
	if len(written) == 0 {
		return
	}
	now, err := d.ShownTexts(outcome(ctx), written)
	if err != nil {
		describeLog.Error("the descriptions as they are now", "err", err)
		return
	}
	done := conv.Set(written)
	var again []c.FileID
	for _, f := range files {
		if done[f.job.File] && len(f.views) > 0 && f.views[0].Text != now[f.job.File] {
			again = append(again, f.job.File)
		}
	}
	if len(again) > 0 {
		d.describeAgain(outcome(ctx), again)
	}
}
