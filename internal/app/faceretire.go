package app

import (
	"context"
	"slices"
	"strings"

	"reflib/internal/classify"

	c "reflib/internal/contracts"
)

// A recogniser that left its role (ADR 0065 §5): replaced by the pending
// one, or removed on Settings › Models. Its rules and its face_match
// evidence are deleted, in steps in the classifier's pass, each file
// marked for the merge, so Review never shows a match by a model that no
// longer holds the role. Its vectors go with the clean-up of vectors.db.

// faceRetireBatch is how many files lose a retired recogniser's evidence
// in one step.
const faceRetireBatch = 500

// holder is the recogniser that holds the role, "" for none: the model in
// the role's slot, whether it runs now or not, so a model disabled for a
// while keeps what it made.
func (f *FaceMatch) holder(ctx context.Context) (string, error) {
	slots, err := f.lib.Roles(ctx)
	if err != nil {
		return "", err
	}
	for _, s := range slots {
		if s.Role == c.RoleRecogniserFace {
			return s.Active, nil
		}
	}
	return "", nil
}

// noteLeft puts the recogniser the rules were fitted for among the
// retired when it no longer holds the role, and forgets the fitting, so a
// recogniser that comes into the role has every tag fitted.
func (f *FaceMatch) noteLeft(ctx context.Context) error {
	fitted, err := readSetting[string](ctx, f.lib, settingFacesFitted)
	if err != nil || fitted == "" {
		return err
	}
	was, _, _ := strings.Cut(fitted, "|")
	now, err := f.holder(ctx)
	if err != nil || was == now {
		return err
	}
	retired, err := readSetting[[]string](ctx, f.lib, settingFacesRetired)
	if err != nil {
		return err
	}
	if !slices.Contains(retired, was) {
		if err := writeSetting(ctx, f.lib, settingFacesRetired, append(retired, was)); err != nil {
			return err
		}
	}
	return writeSetting(ctx, f.lib, settingFacesFitted, "")
}

// retire deletes a step of the first retired recogniser's data: the
// face_match evidence of up to faceRetireBatch files, then its rules,
// after which it is retired no more. It returns how much it did, 0 when
// nothing is left. A recogniser back in the role is left alone.
func (f *FaceMatch) retire(ctx context.Context) (int, error) {
	if f == nil {
		return 0, nil
	}
	retired, err := readSetting[[]string](ctx, f.lib, settingFacesRetired)
	if err != nil || len(retired) == 0 {
		return 0, err
	}
	model := retired[0]
	now, err := f.holder(ctx)
	if err != nil {
		return 0, err
	}
	if model != now {
		if n, err := f.retireEvidence(ctx, model); err != nil || n > 0 {
			return n, err
		}
		if err := f.retireRules(ctx, model); err != nil {
			return 0, err
		}
	}
	return 1, writeSetting(ctx, f.lib, settingFacesRetired, retired[1:])
}

// retireEvidence deletes the recogniser's face_match evidence of the next
// files, and says of how many.
func (f *FaceMatch) retireEvidence(ctx context.Context, recogniser string) (int, error) {
	for _, kind := range classify.FaceKinds {
		model := classify.EvidenceModel(kind, recogniser)
		files, err := f.lib.EvidenceFiles(ctx, c.ProducerFaceMatch, model, faceRetireBatch)
		if err != nil || len(files) == 0 {
			if err != nil {
				return 0, err
			}
			continue
		}
		return len(files), f.lib.DeleteEvidenceOf(ctx, files, c.ProducerFaceMatch, model)
	}
	return 0, nil
}

// retireRules deletes the rules fitted on the recogniser's vectors.
func (f *FaceMatch) retireRules(ctx context.Context, recogniser string) error {
	rules, err := f.lib.ClassifierRules(ctx, recogniser)
	if err != nil {
		return err
	}
	for _, r := range rules {
		if err := f.lib.DeleteClassifierRule(ctx, r.Tag, recogniser); err != nil {
			return err
		}
	}
	return nil
}
