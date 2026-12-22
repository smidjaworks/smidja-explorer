package app

import (
	"context"
	"encoding/json"
	"hash/fnv"
	"iter"
	"slices"
	"strconv"
	"strings"
	"sync"

	"reflib/internal/classify"
	"reflib/internal/models"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// The words a tag is scored by before it has examples (ADR 0085): the ready
// rule its embedding model comes with, else its description, a phrase a
// line.

// tagWords are a tag's words: its phrases and, of a ready-made rule, the
// words it is told apart from and its calibration.
type tagWords struct {
	phrases, against []string
	ready            *classify.Scale // nil: the description's phrases
}

// none says the tag has no words to be scored by.
func (w tagWords) none() bool { return len(w.phrases) == 0 }

// wordsOf are the tag's words with the model. A ready-made rule stands for
// the description the tag came with, or for none; the owner's own words are
// used before it.
func (m ClassifierModel) wordsOf(tag c.Tag) tagWords {
	i := slices.IndexFunc(m.Ready, func(r models.ReadyRule) bool {
		return r.Kind == tag.Type && tagkey.Fold(r.Name) == tagkey.Fold(tag.Name) &&
			(tag.Description == "" || tag.Description == r.Description)
	})
	if i < 0 {
		return tagWords{phrases: phraseLines(tag.Description)}
	}
	r := m.Ready[i]
	return tagWords{phrases: r.Phrases, against: r.Against, ready: &classify.Scale{Logit: r.Slope, Bias: r.Bias}}
}

// fitted names what the model's rules are fitted by, so that a change of
// any of it fits them again: the model, the fitting's version, the
// media's trained rule while it is used, and the ready-made rules.
func (m ClassifierModel) fitted() string {
	out := m.Embedder.Info().ID + "|" + strconv.Itoa(classify.Version)
	if m.Trained != nil {
		out += "|trained " + m.Trained.Mark()
	}
	if len(m.Ready) == 0 {
		return out
	}
	text, _ := json.Marshal(m.Ready) // a struct of strings and numbers always marshals
	h := fnv.New64a()
	_, _ = h.Write(text)
	return out + "|" + strconv.FormatUint(h.Sum64(), 36)
}

// trainedOf holds the trained rules read, by embedding model.
var trainedOf sync.Map

// trainedRule is the embedding model's trained rule of the media, read once.
func trainedRule(model string) *classify.Trained {
	if t, ok := trainedOf.Load(model); ok {
		return t.(*classify.Trained)
	}
	t, _ := trainedOf.LoadOrStore(model, classify.TrainedFor(model))
	return t.(*classify.Trained)
}

// among is the model as it scores the media there are: the trained rule
// stands for the descriptions the media came with, so it is left out when
// the owner described one in other words or added one of their own with
// words. Its scores and those of words cannot be weighed against each other.
func (m ClassifierModel) among(tags iter.Seq[c.Tag]) ClassifierModel {
	if m.Trained == nil {
		return m
	}
	for t := range tags {
		if t.Type != c.TagMedium || strings.TrimSpace(t.Description) == "" {
			continue
		}
		if i := m.trainedMedium(t); i < 0 || m.Trained.Media[i].Description != t.Description {
			m.Trained = nil
			break
		}
	}
	return m
}

// trainedMedium is the tag's place in the trained rule's media, or -1.
func (m ClassifierModel) trainedMedium(tag c.Tag) int {
	return slices.IndexFunc(m.Trained.Media, func(t classify.TrainedMedium) bool {
		return tagkey.Fold(t.Name) == tagkey.Fold(tag.Name)
	})
}

// trainedClass is a medium's part of the trained rule; nil when it is not
// used, and for any other tag.
func (m ClassifierModel) trainedClass(tag c.Tag) *classify.TrainedClass {
	if m.Trained == nil || tag.Type != c.TagMedium {
		return nil
	}
	return &classify.TrainedClass{Rule: m.Trained, Class: m.Trained.Class(m.trainedMedium(tag))}
}

// phraseLines are the phrases of a description: each line with a word.
func phraseLines(description string) []string {
	var out []string
	for line := range strings.Lines(description) {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return out
}

// wordExamples are the vectors of each tag's words, as what its rule is
// fitted on, in the tags' order, every text embedded in one call.
func (m ClassifierModel) wordExamples(ctx context.Context, tags []c.Tag) ([]classify.Examples, error) {
	words := make([]tagWords, len(tags))
	var texts []string
	for i, t := range tags {
		words[i] = m.wordsOf(t)
		texts = append(append(texts, words[i].phrases...), words[i].against...)
	}
	if len(texts) == 0 {
		return make([]classify.Examples, len(tags)), nil
	}
	vecs, err := embedTexts(ctx, m.Embedder, texts)
	if err != nil {
		return nil, err
	}
	out := make([]classify.Examples, len(tags))
	for i, w := range words {
		phrases, against := vecs[:len(w.phrases)], vecs[len(w.phrases):len(w.phrases)+len(w.against)]
		vecs = vecs[len(w.phrases)+len(w.against):]
		if w.ready == nil {
			out[i].Phrases = phrases
		} else {
			out[i].Ready = &classify.Ready{Phrases: phrases, Against: against, Scale: *w.ready}
		}
	}
	return out, nil
}
