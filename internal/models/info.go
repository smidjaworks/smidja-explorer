package models

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"

	c "reflib/internal/contracts"
)

// What an installed entry gives the rest of the app: its info for the
// registry, the merge and review, its load_model params for the worker,
// and the key its licences are accepted by.

// Producer is the evidence's producer of the entry's model, by its first
// role: embedder for an embedding role, captioner for a describing one,
// the face models' markers for theirs, tagger otherwise.
func (e CatalogueEntry) Producer() string {
	for _, r := range e.Roles {
		if p := producerOf(r); p != "" {
			return p
		}
	}
	return c.ProducerTagger
}

// Info is the model's info as installed, with its labels in output order.
func (e CatalogueEntry) Info(dir string, labels []c.Label) c.ModelInfo {
	info := c.ModelInfo{
		ID: e.ID, Name: e.Name, Producer: e.Producer(), FileKinds: e.FileKinds, Inputs: e.Inputs,
		Dim: e.Dim, Trust: e.Trust,
		Vocabulary: c.Vocabulary{
			Labels: labels, Namespaces: e.Vocabulary.Namespaces, Ignored: e.Vocabulary.Ignored,
			Thresholds: e.Vocabulary.Thresholds, Floor: e.Vocabulary.Floor,
		},
	}
	if e.Server != nil {
		info.PromptVersion = e.Server.PromptVersion
	}
	if e.Faces != nil {
		info.Steps = e.Faces.Steps()
	}
	if len(e.Licences) > 0 {
		l := e.Licences[0]
		info.Licence = c.Licence{
			SPDX: l.SPDX, Summary: l.Summary, CardURL: l.CardURL,
			Text: filepath.Join(dir, filepath.FromSlash(l.Text)), SHA256: e.LicenceKey(),
		}
	}
	return info
}

// LoadParams is the model's load_model, with its files in dir.
func (e CatalogueEntry) LoadParams(dir string) c.LoadModelParams {
	p := c.LoadModelParams{
		Model: e.ID, Family: e.Family, Dir: dir, ImageFile: e.Load.ImageFile, TextFile: e.Load.TextFile,
		LabelsFile: e.Load.LabelsFile, ImageOutput: e.Load.ImageOutput, TextOutput: e.Load.TextOutput,
		Activation: e.Load.Activation, Dim: e.Dim, Preprocess: e.Preprocess, MaxBatch: e.Load.MaxBatch,
	}
	if e.Faces != nil {
		p.Outputs = e.Faces.outputs()
	}
	for _, in := range e.Inputs {
		switch in {
		case c.ViewImage:
			p.Inputs = append(p.Inputs, c.InputImage)
		case c.ViewText:
			p.Inputs = append(p.Inputs, c.InputTokens)
		}
	}
	return p
}

// Runner is what a worker runner needs of the model installed in dir.
func (e CatalogueEntry) Runner(dir string, labels []c.Label) Entry {
	out := Entry{Info: e.Info(dir, labels), Load: e.LoadParams(dir)}
	if e.Faces != nil {
		out.Faces = *e.Faces
	}
	return out
}

// LicenceKey is what the owner's acceptance holds for: the SHA-256 of the
// licence's text, or, for an entry of several parts (the runtime pack),
// the SHA-256 of their texts' SHA-256 in order, one a line. Another text
// asks again (ADR 0047 §11).
func (e CatalogueEntry) LicenceKey() string {
	if len(e.Licences) == 1 {
		return e.Licences[0].SHA256
	}
	h := sha256.New()
	for _, l := range e.Licences {
		h.Write([]byte(l.SHA256 + "\n"))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Scale is an embedder's calibration of an image's cosine to a text, for
// the classifier's phrase rules, through the registry: SigLIP's
// logit_scale as the catalogue keeps it, already exponentiated (109.855,
// not 4.699), and logit_bias; zero for a model that has none.
//
// A face recogniser's is its calibration of a face's cosine to a person's
// example faces (FaceMatch), in the same form: the slope, the bias that
// puts a half at its cosine, and how many examples it was measured with.
func (e CatalogueEntry) Scale() Scale {
	if e.Faces != nil && e.Faces.Match.whole() {
		m := e.Faces.Match
		return Scale{Logit: m.Slope, Bias: -m.Slope * m.Half, Examples: m.Examples}
	}
	return Scale{Logit: e.LogitScale, Bias: e.LogitBias}
}
