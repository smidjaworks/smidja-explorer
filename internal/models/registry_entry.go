package models

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	c "reflib/internal/contracts"
)

// A small reader of an installed model's manifest, the catalogue entry as
// installed (ADR 0047 §15), for the registry. The model manager owns the
// catalogue's format; this reads the fields the registry needs and hands
// the rest of load_model's params through as the entry gives them.

// manifest is the part of an installed manifest the registry reads.
type manifest struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	RunsIn     string          `json:"runs_in"`
	FileKinds  []c.MediaKind   `json:"file_kinds"`
	Inputs     []c.ViewKind    `json:"inputs"`
	Dim        int             `json:"dim"`
	Trust      float64         `json:"trust"`
	Vocabulary vocabulary      `json:"vocabulary"`
	Licence    licence         `json:"licence"`
	When       *when           `json:"when"`
	LogitScale float64         `json:"logit_scale"` // exponentiated, SigLIP's 109.855
	LogitBias  float64         `json:"logit_bias"`
	Load       json.RawMessage `json:"load"`
}

type vocabulary struct {
	Namespaces map[string]c.TagType `json:"namespaces"`
	Ignored    []string             `json:"ignored"`
	Thresholds map[string]float32   `json:"thresholds"`
	Floor      float32              `json:"floor"`
}

type licence struct {
	SPDX    string `json:"spdx"`
	Summary string `json:"summary"`
	CardURL string `json:"card_url"`
	Text    string `json:"text"`
	SHA256  string `json:"sha256"`
}

// when is a role's condition as an entry writes it:
// {"tag": {"type": "medium", "name": "photo"}, "min": 0.5}.
type when struct {
	Tag struct {
		Type c.TagType `json:"type"`
		Name string    `json:"name"`
	} `json:"tag"`
	Min float64 `json:"min"`
}

// ReadManifest is the reader of the installed manifests of models whose
// folders are in dir, each in its own folder named by its ID. Only
// entries that run in the worker are read (ADR 0047 §15).
func ReadManifest(dir string) Reader {
	return func(m c.InstalledModel) (Installed, error) {
		var man manifest
		if err := json.Unmarshal(m.Manifest, &man); err != nil {
			return Installed{}, err
		}
		if man.RunsIn != "" && man.RunsIn != "worker" {
			return Installed{}, fmt.Errorf("it runs in %q, which this version does not run", man.RunsIn)
		}
		producer := producerOf(m.Role)
		if producer == "" {
			return Installed{}, errNoInfo(m.ID)
		}
		load := c.LoadModelParams{}
		if len(man.Load) > 0 {
			if err := json.Unmarshal(man.Load, &load); err != nil {
				return Installed{}, err
			}
		}
		load.Model, load.Dir = m.ID, filepath.Join(dir, m.ID)
		return Installed{Entry: Entry{Info: man.info(m.ID, producer), Load: withInputs(load, man)}, When: man.when(), Scale: Scale{Logit: man.LogitScale, Bias: man.LogitBias}}, nil
	}
}

// producerOf is the producer of a role's models, by the role's name.
func producerOf(role c.ModelRole) string {
	switch {
	case strings.HasPrefix(string(role), "tagger:"):
		return c.ProducerTagger
	case strings.HasPrefix(string(role), "embedder:"):
		return c.ProducerEmbedder
	}
	return ""
}

func (man manifest) info(id, producer string) c.ModelInfo {
	return c.ModelInfo{
		ID: id, Name: man.Name, Producer: producer, FileKinds: man.FileKinds, Inputs: man.Inputs,
		Vocabulary: c.Vocabulary{
			Namespaces: man.Vocabulary.Namespaces, Ignored: man.Vocabulary.Ignored,
			Thresholds: man.Vocabulary.Thresholds, Floor: man.Vocabulary.Floor,
		},
		Dim: man.Dim, Trust: man.Trust,
		Licence: c.Licence{
			SPDX: man.Licence.SPDX, Summary: man.Licence.Summary, CardURL: man.Licence.CardURL,
			Text: man.Licence.Text, SHA256: man.Licence.SHA256,
		},
	}
}

func (man manifest) when() *When {
	if man.When == nil || man.When.Tag.Name == "" {
		return nil
	}
	return &When{TagType: man.When.Tag.Type, TagName: man.When.Tag.Name, Min: man.When.Min}
}

// withInputs fills the input kinds and the vector's length on the wire
// from the entry when its load params leave them out.
func withInputs(load c.LoadModelParams, man manifest) c.LoadModelParams {
	if len(load.Inputs) == 0 {
		for _, v := range man.Inputs {
			switch v {
			case c.ViewImage:
				load.Inputs = append(load.Inputs, c.InputImage)
			case c.ViewText:
				load.Inputs = append(load.Inputs, c.InputTokens)
			}
		}
	}
	if load.Dim == 0 {
		load.Dim = man.Dim
	}
	return load
}
