package app

import (
	"context"
	"encoding/json"
	"path/filepath"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/exchange"
	"reflib/internal/shape"

	c "reflib/internal/contracts"
)

// What the metadata files hold (ADR 0061 §5.3): the formats and their
// shared parts are internal/exchange's; the tag is the public shape's.
// Only confirmed tags, the owner's description (a model's only when
// ticked, marked as the model's), the note, the sources and the sequence.

// metaContent makes the files' contents for a chunk of pictures.
type metaContent struct {
	choices api.MetadataChoices
	app     string
	at      time.Time
	vocab   map[c.TagID]c.Tag
	model   string // the description model in use
	// steps are the sequences' places of the pictures, by file.
	steps map[c.FileID]exchange.SequencePlace
	// tags and descriptions of the chunk being written, by file.
	tags  map[c.FileID][]shape.FileTag
	descs map[c.FileID]*exchange.Description
}

// newMetaContent reads what every chunk shares.
func (k *Core) newMetaContent(ctx context.Context, choices api.MetadataChoices, t metaTargets) (*metaContent, error) {
	vocab, err := k.vocabulary(ctx)
	if err != nil {
		return nil, err
	}
	m := &metaContent{
		choices: choices, app: k.Version, at: time.Now(), vocab: vocab, model: k.captionerID(),
		steps: map[c.FileID]exchange.SequencePlace{},
	}
	for _, s := range t.seqs {
		if err := m.placeSteps(ctx, k, s); err != nil {
			return nil, err
		}
	}
	return m, nil
}

// head is the first fields of a file of the format.
func (m *metaContent) head(format string, version int) exchange.Head {
	return exchange.Head{Format: format, Version: version, App: m.app, WrittenAt: m.at.UnixMilli()}
}

// placeSteps notes each step's place in the sequence.
func (m *metaContent) placeSteps(ctx context.Context, k *Core, s c.Sequence) error {
	names := make([]string, len(s.Steps))
	for i, st := range s.Steps {
		path, err := k.Lib.Path(ctx, st.File)
		if err != nil {
			return err
		}
		names[i] = filepath.Base(path)
	}
	for i, st := range s.Steps {
		p := exchange.SequencePlace{
			UID: s.UID, Name: s.Name, State: string(s.State), Step: i + 1, Steps: len(s.Steps), Role: string(st.Role),
		}
		if i > 0 {
			p.Previous = names[i-1]
		}
		if i+1 < len(names) {
			p.Next = names[i+1]
		}
		m.steps[st.File] = p
	}
	return nil
}

// readChunk reads the tags and descriptions of a chunk's pictures.
func (m *metaContent) readChunk(ctx context.Context, k *Core, pics []metaPicture) error {
	ids := conv.Map(pics, func(p metaPicture) c.FileID { return p.id })
	m.tags, m.descs = map[c.FileID][]shape.FileTag{}, map[c.FileID]*exchange.Description{}
	if m.choices.Tags {
		for _, id := range ids {
			as, err := k.Lib.Assignments(ctx, id)
			if err != nil {
				return err
			}
			m.tags[id] = fileTags(m.vocab, as)
		}
	}
	if m.choices.Description || m.choices.ModelDescription {
		return m.readDescriptions(ctx, k, ids)
	}
	return nil
}

// readDescriptions reads the owner's descriptions, and the model's where
// they are asked for and the owner wrote none.
func (m *metaContent) readDescriptions(ctx context.Context, k *Core, ids []c.FileID) error {
	own, err := k.Lib.EvidenceOf(ctx, c.ProducerManual, ids)
	if err != nil {
		return err
	}
	made, err := k.Lib.EvidenceOf(ctx, c.ProducerCaptioner, ids)
	if err != nil {
		return err
	}
	for _, id := range ids {
		m.descs[id] = m.descriptionOf(own[id], made[id])
	}
	return nil
}

// descriptionOf is a picture's description as its sidecar has it; nil
// for none, or none ticked.
func (m *metaContent) descriptionOf(own, made []c.Evidence) *exchange.Description {
	if e, ok := ownCaptionOf(own); ok && m.choices.Description {
		if text := captionText(e); text != "" {
			return &exchange.Description{Text: text, By: exchange.ByOwner}
		}
	}
	if !m.choices.ModelDescription {
		return nil
	}
	if e, ok := currentCaption(made, m.model); ok {
		if text := captionText(e); text != "" {
			return &exchange.Description{Text: text, By: exchange.ByModel, Model: e.Model}
		}
	}
	return nil
}

// captionText is the text of a caption row; empty when it does not read.
func captionText(e c.Evidence) string {
	var cp c.Caption
	_ = json.Unmarshal(e.Payload, &cp)
	return cp.Text
}

// sidecarOf is a picture's sidecar.
func (m *metaContent) sidecarOf(p metaPicture) exchange.Sidecar {
	out := exchange.Sidecar{Head: m.head(exchange.FormatSidecar, exchange.SidecarVersion), File: fileRefOf(p.export, p.file)}
	if m.choices.Tags {
		out.Tags = m.tags[p.id]
	}
	out.Description = m.descs[p.id]
	if m.choices.Note {
		out.Note = p.export.Note
	}
	if m.choices.Sources {
		out.Sources = conv.Map(p.export.Sources, sourceLine)
		if o := p.export.Origin; o != nil {
			out.Origin = &exchange.Origin{Zone: o.Zone, HostURL: o.HostURL, ReferrerURL: o.ReferrerURL}
		}
	}
	if place, ok := m.steps[p.id]; ok && m.choices.Sequence {
		out.Sequence = &place
	}
	return out
}

// fileRefOf is a picture as the metadata files name it.
func fileRefOf(e c.ExportFile, f c.File) exchange.FileRef {
	return exchange.FileRef{
		Name: filepath.Base(e.Path), Size: e.Size, MD5: e.MD5, Width: f.Width, Height: f.Height,
		Created: ms(e.Created), Modified: ms(e.Modified),
	}
}

// sequenceFileOf is a sequence's file: its steps in order, each read from
// the pictures given by ID.
func (m *metaContent) sequenceFileOf(s c.Sequence, pics map[c.FileID]metaPicture) exchange.SequenceFile {
	out := exchange.SequenceFile{
		Head: m.head(exchange.FormatSequence, exchange.SequenceVersion), UID: s.UID, Name: s.Name, State: string(s.State),
		Steps: make([]exchange.SequenceStep, 0, len(s.Steps)),
	}
	for _, st := range s.Steps {
		p := pics[st.File]
		out.Steps = append(out.Steps, exchange.SequenceStep{FileRef: fileRefOf(p.export, p.file), Role: string(st.Role)})
	}
	return out
}
