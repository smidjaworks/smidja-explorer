package app

import (
	"context"

	"reflib/internal/app/feature/lookalikes"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The look-alike groups and find similar as the assembly puts them
// together (ADR 0069 step 13): what the feature is handed of the
// duplicates, the roles and the match by face, and when it runs.

// UseLookalikes hands the core the job, held by the core's governor as
// heavy work besides its own hold, and has it run after the embedder
// wrote vectors (beside the classifier) and when the models in their
// roles change, whichever is made first. It hands the job the
// duplicates groups, the models' names and the match by face.
func (k *Core) UseLookalikes(l *lookalikes.Lookalikes) {
	k.Lookalikes = l
	l.DuplicateGroups = k.Duplicates.Groups
	l.DuplicateCopies = k.Duplicates.Copies
	l.ModelName = k.modelName
	l.SimilarFace = k.findSimilarFace
	k.Runner.Add(l)
	k.Embedded.Add(func([]c.FileID) { l.Kick() })
	k.RolesChanged.Add(func(*models.Registry) { l.Kick() })
}

// modelName is a model's name in the catalogue, "" when it has none.
func (k *Core) modelName(model string) string {
	if k.Models == nil {
		return ""
	}
	info, _ := k.Models.Registry().Info(model)
	return info.Name
}

// lookalikeAnswersTurned makes the groups again after an undo or a redo
// changed the owner's answers, in the background.
func (k *Core) lookalikeAnswersTurned() {
	if k.Lookalikes == nil {
		return
	}
	k.Life.Go(func(ctx context.Context) {
		logError("undo: the look-alike groups", k.Lookalikes.Regroup(ctx))
	})
}
