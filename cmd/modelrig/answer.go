package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"reflib/internal/library/sqlitelib"

	c "reflib/internal/contracts"
)

// answer stands in for the owner's review, for the comparison of the
// taggers (board 47): on up to -n files it confirms the most confident
// suggestion and rejects the least confident of the others, as the owner
// would in review; a file without suggestions (generated images rarely
// reach 60 %) gets the same from the active tagger's own scores, its
// labels made tags. It may run while the app runs on the same data folder.
func runAnswer(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("answer", flag.ContinueOnError)
	data := fs.String("data", "", "the scratch data folder (required)")
	n := fs.Int("n", 250, "how many files to answer")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *data == "" {
		return errors.New("-data is required")
	}
	lib, err := sqlitelib.Open(ctx, filepath.Join(*data, sqlitelib.FileName))
	if err != nil {
		return err
	}
	defer lib.Close()
	labels, err := taggerLabels(ctx, lib)
	if err != nil {
		return err
	}
	answers, files, err := pickAnswers(ctx, lib, labels, *n)
	if err != nil {
		return err
	}
	for key, ids := range answers {
		if err := lib.SetState(ctx, 0, ids, key.tag, key.state); err != nil {
			return err
		}
	}
	fmt.Printf("modelrig: answered %d files\n", files)
	return nil
}

// answerKey is a tag and the answer given it.
type answerKey struct {
	tag   c.TagID
	state c.TagState
}

// pickAnswers chooses the answers: per file with suggestions, the most
// confident confirmed and, with two or more, the least confident rejected.
func pickAnswers(ctx context.Context, lib *sqlitelib.Library, labels []c.Label, n int) (map[answerKey][]c.FileID, int, error) {
	ids, err := lib.QueryIDs(ctx, c.Query{WholeLibrary: true})
	if err != nil {
		return nil, 0, err
	}
	out := map[answerKey][]c.FileID{}
	files := 0
	for _, f := range ids {
		if files >= n {
			break
		}
		as, err := ranked(ctx, lib, labels, f)
		if err != nil {
			return nil, 0, err
		}
		if len(as) == 0 {
			continue
		}
		files++
		first := answerKey{as[0].Tag, c.TagConfirmed}
		out[first] = append(out[first], f)
		if len(as) > 1 {
			last := answerKey{as[len(as)-1].Tag, c.TagRejected}
			out[last] = append(out[last], f)
		}
	}
	return out, files, nil
}

// ranked are a file's suggestions, the most confident first, or, without
// any and with nothing answered, the active tagger's scores as tags.
func ranked(ctx context.Context, lib *sqlitelib.Library, labels []c.Label, f c.FileID) ([]c.TagAssignment, error) {
	as, err := lib.Assignments(ctx, f)
	if err != nil {
		return nil, err
	}
	answered := slices.ContainsFunc(as, func(a c.TagAssignment) bool { return a.State != c.TagSuggested })
	as = slices.DeleteFunc(as, func(a c.TagAssignment) bool { return a.State != c.TagSuggested })
	if len(as) == 0 && !answered {
		if as, err = scored(ctx, lib, labels, f); err != nil {
			return nil, err
		}
	}
	slices.SortFunc(as, func(a, b c.TagAssignment) int { return cmp.Compare(b.Confidence, a.Confidence) })
	return as, nil
}

// taggerLabels are the labels of the model in the tagger's role.
func taggerLabels(ctx context.Context, lib *sqlitelib.Library) ([]c.Label, error) {
	slots, err := lib.Roles(ctx)
	if err != nil {
		return nil, err
	}
	for _, s := range slots {
		if s.Role == c.RoleTaggerImage && s.Active != "" {
			m, err := lib.Model(ctx, s.Active)
			return m.Labels, err
		}
	}
	return nil, errors.New("no tagger is active")
}

// scored are the tagger's general and character labels on a file, each a
// tag (made when new), at their scores.
func scored(ctx context.Context, lib *sqlitelib.Library, labels []c.Label, f c.FileID) ([]c.TagAssignment, error) {
	ev, err := lib.EvidenceFor(ctx, f)
	if err != nil {
		return nil, err
	}
	var out []c.TagAssignment
	for _, e := range ev {
		var ls c.LabelScores
		if e.Producer != c.ProducerTagger || e.Kind != c.EvidenceLabelScores || json.Unmarshal(e.Payload, &ls) != nil {
			continue
		}
		for i, idx := range ls.Labels {
			if int(idx) >= len(labels) || i >= len(ls.Scores) {
				continue
			}
			l := labels[idx]
			kind := map[string]c.TagType{"general": c.TagGeneral, "character": c.TagCharacter}[l.NS]
			if kind == "" {
				continue
			}
			id, err := lib.PutTag(ctx, 0, c.Tag{Type: kind, Name: strings.ReplaceAll(l.Name, "_", " ")})
			if err != nil {
				return nil, err
			}
			out = append(out, c.TagAssignment{File: f, Tag: id, State: c.TagSuggested, Confidence: float32(ls.Scores[i]) / 1000})
		}
	}
	return out, nil
}
