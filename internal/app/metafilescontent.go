package app

import (
	"context"
	"encoding/json"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/exchange"
	"reflib/internal/facts"

	c "reflib/internal/contracts"
)

// What the metadata files hold (ADR 0061 §5.3, ADR 0066): each picture's
// facts, built once per chunk, and viewed by each file: the JSON sidecar
// (exchange.SidecarOf) and the XMP sidecar (xmp.Of). Only what the owner
// ticked: confirmed tags, the owner's description (a model's only when
// ticked, marked as the model's), the note, the sources and the sequence.

// metaContent makes the files' contents for a chunk of pictures.
type metaContent struct {
	choices api.MetadataChoices
	app     string
	at      time.Time
	// places are the sequences' places of the pictures, by file.
	places map[c.FileID]facts.Place
	// facts are the chunk's pictures', by file, with only the ticked parts.
	facts map[c.FileID]facts.File
}

// newMetaContent reads what every chunk shares.
func (k *Core) newMetaContent(ctx context.Context, choices api.MetadataChoices, t metaTargets) (*metaContent, error) {
	places, err := k.placesOf(ctx, t.seqs)
	if err != nil {
		return nil, err
	}
	return &metaContent{choices: choices, app: k.Version, at: time.Now(), places: places}, nil
}

// head is the first fields of a file of the format.
func (m *metaContent) head(format string, version int) exchange.Head {
	return exchange.Head{Format: format, Version: version, App: m.app, WrittenAt: m.at.UnixMilli()}
}

// want are the parts of the facts the ticks ask for.
func (m *metaContent) want() factsWant {
	return factsWant{
		names: m.choices.Tags, description: m.choices.Description,
		modelDescription: m.choices.ModelDescription, sequence: m.choices.Sequence,
	}
}

// readChunk builds the facts of a chunk's pictures, keeping only what is
// ticked.
func (m *metaContent) readChunk(ctx context.Context, k *Core, pics []metaPicture) error {
	fs := make([]facts.File, len(pics))
	for i, p := range pics {
		fs[i] = metaFacts(p)
	}
	if err := k.addFacts(ctx, fs, m.want(), m.places); err != nil {
		return err
	}
	m.facts = make(map[c.FileID]facts.File, len(fs))
	for _, f := range fs {
		m.facts[f.ID] = m.ticked(f)
	}
	return nil
}

// metaFacts are a picture's facts as the export's read gives them.
func metaFacts(p metaPicture) facts.File { return base.FileFacts(p.export, p.file) }

// ticked are the facts with what is not ticked left out.
func (m *metaContent) ticked(f facts.File) facts.File {
	if !m.choices.Tags {
		f.Tags = nil
	}
	if !m.choices.Note {
		f.Note = ""
	}
	if !m.choices.Sources {
		f.Sources, f.Origin = nil, nil
	}
	if !m.choices.Sequence {
		f.Sequence = nil
	}
	return f
}

// captionText is the text of a caption row; empty when it does not read.
func captionText(e c.Evidence) string {
	var cp c.Caption
	_ = json.Unmarshal(e.Payload, &cp)
	return cp.Text
}

// sidecarOf is a picture's JSON sidecar.
func (m *metaContent) sidecarOf(p metaPicture) exchange.Sidecar {
	return exchange.SidecarOf(m.head(exchange.FormatSidecar, exchange.SidecarVersion), m.factsOf(p))
}

// factsOf are a picture's facts as read with its chunk.
func (m *metaContent) factsOf(p metaPicture) facts.File {
	if f, ok := m.facts[p.id]; ok {
		return f
	}
	return m.ticked(metaFacts(p))
}

// sequenceFileOf is a sequence's file: its steps in order, each read from
// the pictures given by ID.
func (m *metaContent) sequenceFileOf(s c.Sequence, pics map[c.FileID]metaPicture) exchange.SequenceFile {
	out := exchange.SequenceFile{
		Head: m.head(exchange.FormatSequence, exchange.SequenceVersion), UID: s.UID, Name: s.Name, State: string(s.State),
		Steps: make([]exchange.SequenceStep, 0, len(s.Steps)),
	}
	for _, st := range s.Steps {
		out.Steps = append(out.Steps, exchange.SequenceStep{FileRef: exchange.FileRefOf(metaFacts(pics[st.File])), Role: string(st.Role)})
	}
	return out
}
