package app

import (
	"context"
	"sync"

	"reflib/internal/app/setting"
	c "reflib/internal/contracts"
	"reflib/internal/models"
)

// What a face model made is made again when its steps change (ADR 0074
// §4): the steps each model's stored work was made with are kept in a
// setting, and a model whose steps in its role differ has its data
// dropped, as a model that leaves its role does, and its markers with it,
// so the scheduler looks at the photos again. A detector's change makes
// the recognisers' work again too, since their vectors are of its faces.

// settingFaceSteps is the prefix of a face model's setting: the steps its
// stored work was made with.
const settingFaceSteps = "faces.steps."

// faceStepsPage is how many files' markers one step drops.
const faceStepsPage = 1000

// faceStepsStores are what the check reads and drops in library.db.
type faceStepsStores interface {
	c.SettingsStore
	EvidenceFiles(ctx context.Context, producer, model string, limit int) ([]c.FileID, error)
	DeleteEvidenceOf(ctx context.Context, files []c.FileID, producer, model string) error
}

// FaceSteps checks the face models' steps. The zero value is not usable;
// call NewFaceSteps.
type FaceSteps struct {
	lib  faceStepsStores
	vecs c.VectorStore
	mu   sync.Mutex // one check at a time
	// Dropped is told once a check dropped work, for the jobs that make it
	// again; nil tells no one.
	Dropped func()
}

// NewFaceSteps checks the steps of the face models against lib and vecs.
func NewFaceSteps(lib faceStepsStores, vecs c.VectorStore) *FaceSteps {
	return &FaceSteps{lib: lib, vecs: vecs}
}

// faceModel is a face model in a role: its ID, its producer and its steps.
type faceModel struct {
	id, producer, steps string
}

// faceModelsOf are the face models in the registry's roles, the
// detectors first.
func faceModelsOf(reg *models.Registry) (detectors, recognisers []faceModel) {
	for _, role := range reg.FaceRoles() {
		info := role.Info()
		if role.Detector != nil {
			detectors = append(detectors, faceModel{info.ID, c.ProducerFaceDetector, info.Steps})
		} else if role.Recogniser != nil {
			recognisers = append(recognisers, faceModel{info.ID, c.ProducerFaceRecogniser, info.Steps})
		}
	}
	return detectors, recognisers
}

// DropOutdated drops what the face models in the registry's roles made with
// other steps than theirs, and notes their steps.
func (s *FaceSteps) DropOutdated(ctx context.Context, reg *models.Registry) error {
	detectors, recognisers := faceModelsOf(reg)
	return s.dropOutdated(ctx, detectors, recognisers)
}

// dropOutdated is DropOutdated of the models given.
func (s *FaceSteps) dropOutdated(ctx context.Context, detectors, recognisers []faceModel) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	again := false
	for _, d := range detectors {
		changed, err := s.changed(ctx, d)
		if err != nil {
			return err
		}
		again = again || changed
	}
	dropped := again
	for _, r := range recognisers {
		changed, err := s.changed(ctx, r)
		if err != nil {
			return err
		}
		if again || changed {
			if err := s.drop(ctx, r); err != nil {
				return err
			}
			dropped = true
		}
	}
	for _, d := range detectors {
		if err := s.dropIfChanged(ctx, d); err != nil {
			return err
		}
	}
	if dropped && s.Dropped != nil {
		s.Dropped()
	}
	return nil
}

// changed says whether the model has work made with other steps: its
// setting names others, or names none while it has work, which was made
// before the steps were named.
func (s *FaceSteps) changed(ctx context.Context, m faceModel) (bool, error) {
	stored, err := setting.Read[string](ctx, s.lib, settingFaceSteps+m.id)
	if err != nil || stored == m.steps {
		return false, err
	}
	if stored != "" {
		return true, nil
	}
	have, err := s.lib.EvidenceFiles(ctx, m.producer, m.id, 1)
	if err != nil {
		return false, err
	}
	if len(have) == 0 { // nothing made yet: the steps are noted
		return false, setting.Write(ctx, s.lib, settingFaceSteps+m.id, m.steps)
	}
	return true, nil
}

// dropIfChanged drops a detector's work if its steps changed.
func (s *FaceSteps) dropIfChanged(ctx context.Context, m faceModel) error {
	changed, err := s.changed(ctx, m)
	if err != nil || !changed {
		return err
	}
	return s.drop(ctx, m)
}

// drop deletes what the model made, its data in vectors.db before its
// markers, so a crash between leaves markers without data, which the
// repair at start takes away, and notes its steps.
func (s *FaceSteps) drop(ctx context.Context, m faceModel) error {
	facesLog.Info("a model's steps changed; what it made is made again", "model", m.id, "steps", m.steps)
	if err := s.vecs.DeleteModelData(ctx, m.id); err != nil {
		return err
	}
	for {
		files, err := s.lib.EvidenceFiles(ctx, m.producer, m.id, faceStepsPage)
		if err != nil {
			return err
		}
		if len(files) == 0 {
			break
		}
		if err := s.lib.DeleteEvidenceOf(ctx, files, m.producer, m.id); err != nil {
			return err
		}
	}
	return setting.Write(ctx, s.lib, settingFaceSteps+m.id, m.steps)
}

// useFaceSteps checks the face models' steps now and whenever the roles
// change, in the background, and has the scheduler, the match and the groups
// follow what it dropped.
func (k *Core) useFaceSteps() {
	if k.Vectors == nil {
		return
	}
	steps := NewFaceSteps(k.Lib, k.Vectors)
	steps.Dropped = func() {
		if k.Describe != nil {
			k.Describe.Kick()
		}
		if k.Classifier != nil {
			k.Classifier.Kick()
		}
		if k.FaceGroups != nil {
			k.FaceGroups.Kick()
		}
	}
	check := func(reg *models.Registry) {
		k.Life.Go(func(ctx context.Context) {
			if err := steps.DropOutdated(ctx, reg); err != nil && ctx.Err() == nil {
				facesLog.Error("checking the face models' steps", "err", err)
			}
		})
	}
	k.RolesChanged.Add(check)
	if k.Models != nil { // the roles at start were built before this
		check(k.Models.Registry())
	}
}
