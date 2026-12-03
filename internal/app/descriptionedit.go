package app

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The owner's own description (board 96, ADR 0059 §6): their words in
// place of the model's, shown in the viewer and the tab and searched, by
// words and by meaning; the model's description stays, under Earlier, and
// a new one the model writes goes there too.

// ownCaptionOf is the owner's description among a file's manual evidence.
func ownCaptionOf(rows []c.Evidence) (c.Evidence, bool) {
	for _, e := range rows {
		if e.Producer == c.ProducerManual && e.Kind == c.EvidenceOwnCaption {
			return e, true
		}
	}
	return c.Evidence{}, false
}

// editedOver is the owner's description shown over the model's, which
// goes under Earlier.
func editedOver(own c.Evidence, model api.Description) api.Description {
	var cp c.Caption
	_ = json.Unmarshal(own.Payload, &cp)
	out := api.Description{
		Text: cp.Text, Fields: []api.DescriptionField{}, MadeMs: ms(own.CreatedAt),
		Current: true, State: model.State, Reason: model.Reason, Edited: true,
		Earlier: api.EarlierDescription{Fields: []api.DescriptionField{}},
	}
	if model.Text != "" {
		out.Earlier = api.EarlierDescription{
			Text: model.Text, Fields: model.Fields, Model: model.Model, Prompt: model.Prompt,
			MadeMs: model.MadeMs, Current: model.Current,
		}
	}
	return out
}

// ownDescription puts the owner's words over a file's description, if
// they wrote any.
func (k *Core) ownDescription(ctx context.Context, file c.FileID, d api.Description) (api.Description, error) {
	rows, err := k.Lib.EvidenceOf(ctx, c.ProducerManual, []c.FileID{file})
	if err != nil {
		return d, err
	}
	own, ok := ownCaptionOf(rows[file])
	if !ok {
		return d, nil
	}
	return editedOver(own, d), nil
}

// Edit puts the owner's words in place of the model's description.
func (s *DescriptionsService) Edit(file int64, text string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return fail(api.APIInvalid, api.ReasonNameEmpty, "A description needs more than spaces", nil)
	}
	k, id := s.core, c.FileID(file)
	row := c.Evidence{
		File: id, Producer: c.ProducerManual, Model: c.OwnCaptionModel, Kind: c.EvidenceOwnCaption,
		Payload: mustJSON(c.Caption{Text: text}), CreatedAt: time.Now(),
	}
	if err := k.Lib.PutEvidence(context.Background(), []c.Evidence{row}); err != nil {
		return storeError(err, errFileUnknown())
	}
	k.touched(id)
	return nil
}

// Remove takes the owner's words away.
func (s *DescriptionsService) Remove(file int64) error {
	k, id := s.core, c.FileID(file)
	if err := k.Lib.DeleteEvidence(context.Background(), id, c.ProducerManual, c.OwnCaptionModel); err != nil {
		return storeError(err, errFileUnknown())
	}
	k.touched(id)
	return nil
}
